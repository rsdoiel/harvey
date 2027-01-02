package harvey

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rsdoiel/repl"
)

// logDir holds one log for each run that asks a question, in the current
// directory.
var logDir = filepath.Join("agents", "sessions")

// logVersion is the version of the event schema.
const logVersion = 1

// The kinds of event. Every event belongs to a question.
const (
	kindQuestion  = "question"
	kindSearch    = "search"
	kindCandidate = "candidate"
	kindSelection = "selection"
	kindPrompt    = "prompt"
	kindAnswer    = "answer"
	kindVerdict   = "verdict"
)

// event is one line of a log.
type event struct {
	Version  int             `json:"v"`
	Time     time.Time       `json:"t"`
	Kind     string          `json:"kind"`
	Question string          `json:"question"` // the session and a number
	Data     json.RawMessage `json:"data"`
}

// decode reads the event's data into v.
func (e event) decode(v any) error { return json.Unmarshal(e.Data, v) }

type questionData struct {
	Text string `json:"text"`
}

type searchData struct {
	Source string `json:"source"`
	Query  string `json:"query"`
}

// candidateData is a passage that was found, with its text as it was then.
type candidateData struct {
	Ref    string `json:"ref"`
	Source string `json:"source"`
	Text   string `json:"text"`
}

// selectionData is what went into the prompt and what was left out of it.
type selectionData struct {
	Budget int       `json:"budget"`
	Chosen []string  `json:"chosen"`
	Left   []leftOut `json:"left"`
}

type leftOut struct {
	Ref    string `json:"ref"`
	Reason string `json:"reason"`
}

// promptData is the request body, byte for byte.
type promptData struct {
	Request json.RawMessage `json:"request"`
}

// answerData is what came back. Status is the exit code, 0 when the answer is
// complete.
type answerData struct {
	Text       string    `json:"text"`
	Status     int       `json:"status"`
	Error      string    `json:"error,omitempty"`
	DoneReason string    `json:"done_reason,omitempty"`
	Usage      *tokenUse `json:"usage,omitempty"` // absent: the server gave none
}

type verdictData struct {
	Mark string `json:"mark"`
	Note string `json:"note"`
}

// sessionLog writes the events of one run. The file is made when the first
// question is asked, and may be read by its owner only.
type sessionLog struct {
	path      string // "" until the first question
	questions int
	answered  string // the id of the last question with an answer
}

// question starts a question and returns its id.
func (l *sessionLog) question(text string) (string, error) {
	if l.path == "" {
		if err := l.create(); err != nil {
			return "", logError(err)
		}
	}
	l.questions++
	session := strings.TrimSuffix(filepath.Base(l.path), ".jsonl")
	id := fmt.Sprintf("%s#%d", session, l.questions)
	return id, l.add(id, kindQuestion, questionData{Text: text})
}

// create makes a new log, named for the time it starts.
func (l *sessionLog) create() error {
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(logDir, time.Now().UTC().Format("20060102T150405Z")+"-*.jsonl")
	if err != nil {
		return err
	}
	l.path = f.Name()
	return f.Close()
}

// add appends one event and has it on the disk before it returns.
func (l *sessionLog) add(question, kind string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return logError(err)
	}
	line, err := json.Marshal(event{logVersion, time.Now().UTC(), kind, question, raw})
	if err != nil {
		return logError(err)
	}
	f, err := os.OpenFile(l.path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		l.path = ""
		return logError(err)
	}
	_, err = f.Write(append(line, '\n'))
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		l.path = "" // the line may be half written: the next question starts a new log
	}
	return logError(err)
}

// logError gives a failure to write the log its exit code. Nil stays nil.
func logError(err error) error {
	code := exitIO
	if errors.Is(err, fs.ErrPermission) {
		code = exitNoPermission
	}
	return repl.WithExitCode(code, err)
}

// errLogVersion is a log of another schema, as an earlier harvey wrote.
var errLogVersion = errors.New("another log version")

// readEvents reads a log. A last line without its new line was being written
// when harvey stopped, and is left out.
func readEvents(r io.Reader) ([]event, error) {
	var list []event
	lines := bufio.NewReader(r)
	for n := 1; ; n++ {
		line, err := lines.ReadBytes('\n')
		if err == io.EOF {
			return list, nil
		}
		if err != nil {
			return nil, err
		}
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if e.Version != logVersion {
			return nil, fmt.Errorf("line %d: %w: %d, not %d", n, errLogVersion, e.Version, logVersion)
		}
		list = append(list, e)
	}
}

// sentFor is the request body that was sent to the model for a question.
func sentFor(list []event, question string) ([]byte, error) {
	for _, e := range list {
		if e.Kind == kindPrompt && e.Question == question {
			var p promptData
			err := e.decode(&p)
			return p.Request, err
		}
	}
	return nil, fmt.Errorf("no prompt for question %s", question)
}
