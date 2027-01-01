package harvey

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"unicode"

	"github.com/rsdoiel/passage"
	"github.com/rsdoiel/repl"
)

// instructions is the system message of a question that has passages.
const instructions = "Answer the question from the numbered passages. " +
	"After each statement give the number of the passage it came from, like [2]. " +
	"If the passages do not answer the question, say: The passages do not say. " +
	"Do not use anything else you know."

// ask is the command form of a question.
func (a *app) ask(ctx context.Context, s *repl.Session, args []string) error {
	if len(args) == 0 {
		return usage("ask QUESTION...")
	}
	return a.answer(ctx, s, strings.Join(args, " "))
}

// answer is given the lines that are not commands. Each is sent to the model
// with the passages chosen for it, and nothing of what came before.
func (a *app) answer(ctx context.Context, s *repl.Session, line string) error {
	if strings.TrimSpace(line) == "" {
		return nil
	}
	cfg, err := a.settings()
	if err != nil {
		return err
	}
	name := a.chosen(cfg)
	if name == "" {
		return repl.WithExitCode(exitConfig,
			fmt.Errorf("no model is chosen: use %smodel NAME or set model in %s", prefix, configPath))
	}
	// The question is in the log before anything is done with it, and the
	// prompt before the server has it.
	id, err := a.log.question(line)
	if err != nil {
		return err
	}
	messages := []message{{Role: "user", Content: line}}
	var chosen []excerpt
	material := hasMaterial(cfg)
	if material {
		if messages, chosen, err = a.prompt(ctx, cfg, id, line); err != nil {
			return err
		}
	}
	body, err := json.Marshal(chatRequest{
		Model:    name,
		Messages: messages,
		Options:  map[string]any{"num_ctx": cfg.contextTokens()},
		Stream:   true,
	})
	if err != nil {
		return err
	}
	if err := a.log.add(id, kindPrompt, promptData{Request: body}); err != nil {
		return err
	}
	// Ctrl+C ends the request. The screen reads the key itself.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	out := &answerWriter{w: s}
	var said strings.Builder
	last, err := chat(ctx, body, io.MultiWriter(&said, out))
	logged := a.log.add(id, kindAnswer, answered(said.String(), last, err))
	if err != nil {
		if out.open {
			fmt.Fprintln(s) // the error starts its own line
		}
		return err
	}
	tail := counts(name, cfg.contextTokens(), last)
	if material {
		tail = sourceList(chosen) + tail
	}
	if err := out.finish(tail); err != nil {
		return err
	}
	return logged
}

// prompt searches for a question, chooses passages and logs each step, and
// gives the messages to send.
func (a *app) prompt(ctx context.Context, cfg config, id, question string) ([]message, []excerpt, error) {
	list := passage.Keywords(passage.Words(question), nil)
	var f found
	if len(list) > 0 {
		var err error
		if f, err = search(ctx, cfg, list); err != nil {
			return nil, nil, err
		}
	}
	for _, s := range f.searches {
		if err := a.log.add(id, kindSearch, s); err != nil {
			return nil, nil, err
		}
	}
	ranked := rank(list, f.passages)
	for _, p := range ranked {
		if err := a.log.add(id, kindCandidate, candidateData{Ref: p.Ref, Source: p.Source, Text: p.Text}); err != nil {
			return nil, nil, err
		}
	}
	// A small window keeps half of itself for the rest of the prompt and the answer.
	budget := min(passageBudget, cfg.contextTokens()/2)
	chosen, left := choose(ranked, budget)
	selection := selectionData{Budget: budget, Left: left}
	var user strings.Builder
	user.WriteString("Passages:\n\n")
	for i, p := range chosen {
		selection.Chosen = append(selection.Chosen, p.Ref)
		user.WriteString(p.block(i + 1))
	}
	if len(chosen) == 0 {
		user.WriteString("(none)\n\n")
	}
	fmt.Fprintf(&user, "Question: %s", question)
	if err := a.log.add(id, kindSelection, selection); err != nil {
		return nil, nil, err
	}
	return []message{{Role: "system", Content: instructions}, {Role: "user", Content: user.String()}}, chosen, nil
}

// sourceList names the passages by the numbers the answer cites them with.
func sourceList(chosen []excerpt) string {
	if len(chosen) == 0 {
		return "[no passages were found]\n"
	}
	var b strings.Builder
	for i, p := range chosen {
		fmt.Fprintf(&b, "[%d] %s\n", i+1, p.Ref)
	}
	return b.String()
}

// answered is the record of a reply, whole or not.
func answered(text string, last chatChunk, err error) answerData {
	d := answerData{Text: text, Status: repl.ExitCode(err), DoneReason: last.DoneReason}
	if err != nil {
		d.Error = err.Error()
	}
	if last.Done {
		d.Usage = &last.tokenUse
	}
	return d
}

// counts is the line that follows an answer.
func counts(name string, window int, last chatChunk) string {
	u := last.tokenUse
	text := fmt.Sprintf("[%s: %d prompt + %d answer tokens of %d; load %.1fs, prompt %.1fs, answer %.1fs",
		name, u.PromptTokens, u.AnswerTokens, window,
		u.LoadDuration.Seconds(), u.PromptDuration.Seconds(), u.AnswerDuration.Seconds())
	if u.AnswerDuration > 0 {
		text += fmt.Sprintf(", %.1f tok/s", float64(u.AnswerTokens)/u.AnswerDuration.Seconds())
	}
	if last.DoneReason == "length" {
		text += "; cut off: the context window is full"
	}
	return text + "]\n"
}

// answerWriter writes what a model says without its control characters, which
// could drive the terminal.
type answerWriter struct {
	w    io.Writer
	open bool // the last line is not ended
}

func (a *answerWriter) Write(p []byte) (int, error) {
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, string(p))
	if text != "" {
		a.open = !strings.HasSuffix(text, "\n")
	}
	if _, err := io.WriteString(a.w, text); err != nil {
		return 0, err
	}
	return len(p), nil
}

// finish writes last on a line of its own.
func (a *answerWriter) finish(last string) error {
	if a.open {
		last = "\n" + last
	}
	return emit(a.w, last)
}
