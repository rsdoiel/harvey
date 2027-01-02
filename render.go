package harvey

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// asked is what a log holds about one question.
type asked struct {
	id      string
	text    string
	model   string
	sent    []message
	answer  *answerData  // nil: no answer was logged
	verdict *verdictData // nil: not marked; the last mark counts
}

// questions gathers a log's events by question, in the order asked.
func questions(list []event) ([]asked, error) {
	var out []asked
	at := map[string]int{}
	for _, e := range list {
		i, known := at[e.Question]
		if !known {
			i, at[e.Question] = len(out), len(out)
			out = append(out, asked{id: e.Question})
		}
		if err := out[i].take(e); err != nil {
			return nil, fmt.Errorf("question %s: %w", e.Question, err)
		}
	}
	return out, nil
}

// take adds one event.
func (q *asked) take(e event) error {
	switch e.Kind {
	case kindQuestion:
		var d questionData
		err := e.decode(&d)
		q.text = d.Text
		return err
	case kindPrompt:
		var d promptData
		var request chatRequest
		if err := e.decode(&d); err != nil {
			return err
		}
		err := json.Unmarshal(d.Request, &request)
		q.model, q.sent = request.Model, request.Messages
		return err
	case kindAnswer:
		q.answer = &answerData{}
		return e.decode(q.answer)
	case kindVerdict:
		q.verdict = &verdictData{}
		return e.decode(q.verdict)
	}
	return nil
}

// body is a question as Markdown, without its mark.
func (q asked) body() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nQuestion %s, asked of %s.\n", onOneLine(q.text), q.id, q.model)
	b.WriteString("\n## Sent to the model\n")
	for _, m := range q.sent {
		fmt.Fprintf(&b, "\n### %s\n\n%s", m.Role, fenced(m.Content))
	}
	switch {
	case q.answer == nil:
		b.WriteString("\n## Failed\n\nNo answer was logged.\n")
	case q.answer.Status != 0:
		fmt.Fprintf(&b, "\n## Failed\n\n%s%s", fenced(q.answer.Error), fenced(q.answer.Text))
	default:
		fmt.Fprintf(&b, "\n## Answer\n\n%s", fenced(q.answer.Text))
	}
	return b.String()
}

// page is a question's own file: its body and its mark.
func (q asked) page() (string, error) {
	head, err := yaml.Marshal(map[string]string{"title": onOneLine(q.text)})
	if err != nil {
		return "", err
	}
	text := "---\n" + string(head) + "---\n\n" + q.body()
	if v := q.verdict; v != nil {
		text += "\n## Mark\n\n" + v.Mark + "\n"
		if v.Note != "" {
			text += "\n" + fenced(v.Note)
		}
	}
	return text, nil
}

// render writes the Markdown file of one question of a log, beside it.
func render(log, id string) error {
	list, err := readLog(log)
	if err != nil {
		return err
	}
	all, err := questions(list)
	if err != nil {
		return err
	}
	for _, q := range all {
		if q.id != id {
			continue
		}
		text, err := q.page()
		if err != nil {
			return err
		}
		_, n, _ := strings.Cut(id, "#")
		path := strings.TrimSuffix(log, filepath.Ext(log)) + "-" + n + ".md"
		return logError(replace(path, []byte(text)))
	}
	return noInput("no question %s in %s", id, log)
}

// replace writes a file that only its owner may read, whole or not at all.
func replace(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails once the file is renamed
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// fenced puts text in a code block that nothing in it can close, without its
// control characters.
func fenced(text string) string {
	text = strings.TrimRight(clean(text), "\n")
	fence := "~~~"
	for strings.Contains(text, fence) {
		fence += "~"
	}
	return fence + "text\n" + text + "\n" + fence + "\n"
}

// clean takes out the control characters that could drive a terminal.
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

func onOneLine(text string) string { return strings.Join(strings.Fields(clean(text)), " ") }
