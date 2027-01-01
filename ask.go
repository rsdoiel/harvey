package harvey

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"unicode"

	"github.com/rsdoiel/repl"
)

// answer is given the lines that are not commands. Each is sent to the model by
// itself, with nothing of what came before.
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
	// Ctrl+C ends the request. The screen reads the key itself.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	out := &answerWriter{w: s}
	last, err := chat(ctx, chatRequest{
		Model:    name,
		Messages: []message{{Role: "user", Content: line}},
		Options:  map[string]any{"num_ctx": cfg.contextTokens()},
		Stream:   true,
	}, out)
	if err != nil {
		if out.open {
			fmt.Fprintln(s) // the error starts its own line
		}
		return err
	}
	return out.finish(counts(name, cfg.contextTokens(), last))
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
