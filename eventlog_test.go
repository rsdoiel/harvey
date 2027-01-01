package harvey

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rsdoiel/repl"
)

// logs returns the session logs of the current workspace.
func logs(t *testing.T) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join("agents", "sessions", "*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// events reads the one session log of the current workspace.
func events(t *testing.T) []event {
	t.Helper()
	names := logs(t)
	if len(names) != 1 {
		t.Fatalf("logs %v", names)
	}
	f, err := os.Open(names[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	list, err := readEvents(f)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func kinds(list []event) string {
	var s []string
	for _, e := range list {
		s = append(s, e.Kind)
	}
	return strings.Join(s, " ")
}

// bodies serves a reply to every question and keeps each request as it arrived.
func bodies(t *testing.T, reply string) *[]string {
	t.Helper()
	var got []string
	new(fake).serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, string(b))
		io.WriteString(w, reply)
	}))
	return &got
}

func TestPromptIsRebuiltFromTheLog(t *testing.T) {
	sent := bodies(t, goodChunk+goodDone)
	workspace(t, "model: tiny\n")
	if r := shell("what is a <Púca> & why\u2028?\n//two\n"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	list := events(t)
	if got := kinds(list); got != "question prompt answer question prompt answer" {
		t.Fatalf("kinds %q", got)
	}
	first, second := list[0].Question, list[3].Question
	if first == "" || first == second {
		t.Fatalf("question ids %q %q", first, second)
	}
	for i, id := range []string{first, second} {
		body, err := sentFor(list, id)
		if err != nil || string(body) != (*sent)[i] {
			t.Errorf("%s: rebuilt %q (%v)\nsent %q", id, body, err, (*sent)[i])
		}
	}
	if _, err := sentFor(list, "nosuch"); err == nil {
		t.Error("no error for an unknown question")
	}
}

func TestQuestionAndAnswerAreLogged(t *testing.T) {
	bodies(t, `{"message":{"content":"a\u001b[2Jb"},"done":false}`+"\n"+goodDone)
	workspace(t, "model: tiny\n")
	if r := shell("hello\n"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	list := events(t)
	var q questionData
	var a answerData
	if err := list[0].decode(&q); err != nil || q.Text != "hello" {
		t.Errorf("question %+v %v", q, err)
	}
	if err := list[2].decode(&a); err != nil {
		t.Fatal(err)
	}
	// the log keeps what the model said, control characters and all
	if a.Text != "a\x1b[2Jb" || a.Status != 0 || a.Error != "" || a.DoneReason != "stop" ||
		a.Usage == nil || a.Usage.PromptTokens != 27 || a.Usage.AnswerTokens != 3 {
		t.Errorf("answer %+v", a)
	}
	for _, e := range list {
		if e.Version != 1 || e.Time.IsZero() {
			t.Errorf("envelope %+v", e)
		}
	}
}

func TestFailedAnswerIsLogged(t *testing.T) {
	bodies(t, goodChunk) // ends early
	workspace(t, "model: tiny\n")
	if r := shell("hello\n"); r.code != 74 {
		t.Fatalf("%+v", r)
	}
	list := events(t)
	var a answerData
	if got := kinds(list); got != "question prompt answer" {
		t.Fatalf("kinds %q", got)
	}
	if err := list[2].decode(&a); err != nil || a.Status != 74 || a.Text != "A spirit." ||
		!strings.Contains(a.Error, "before the answer was complete") || a.Usage != nil {
		t.Errorf("answer %+v %v", a, err)
	}
}

// The prompt is in the log before the server has it, so a crash keeps it.
func TestPromptIsLoggedBeforeItIsSent(t *testing.T) {
	var atArrival string
	new(fake).serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range logs(t) {
			b, _ := os.ReadFile(name)
			atArrival = string(b)
		}
		io.WriteString(w, goodDone)
	}))
	workspace(t, "model: tiny\n")
	shell("hello\n")
	if strings.Count(atArrival, "\n") != 2 || !strings.Contains(atArrival, `"kind":"prompt"`) {
		t.Errorf("log at arrival %q", atArrival)
	}
}

func TestNoLogWithoutAQuestion(t *testing.T) {
	ollama(t)
	workspace(t, "model: tiny\n")
	if r := shell("/version\n/model\n\n"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if names := logs(t); len(names) != 0 {
		t.Errorf("logs %v", names)
	}
}

func TestEachRunHasItsOwnPrivateLog(t *testing.T) {
	ollama(t)
	workspace(t, "model: tiny\n")
	shell("one\n")
	shell("two\n")
	names := logs(t)
	if len(names) != 2 {
		t.Fatalf("logs %v", names)
	}
	if runtime.GOOS == "windows" {
		return
	}
	for path, want := range map[string]fs.FileMode{names[0]: 0o600, filepath.Dir(names[0]): 0o700} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v %v", path, info.Mode(), err)
		}
	}
}

func TestLogThatCannotBeWritten(t *testing.T) {
	sent := bodies(t, goodDone)
	workspace(t, "model: tiny\n")
	if err := os.WriteFile(filepath.Join("agents", "sessions"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r := shell("hello\n")
	if r.code != 74 || r.out != "" || !strings.Contains(r.errw, "sessions") {
		t.Errorf("%+v", r)
	}
	if len(*sent) != 0 {
		t.Errorf("sent %v", *sent)
	}
}

// A log that stops taking events part way through fails the question.
func TestLogLostDuringAnAnswer(t *testing.T) {
	new(fake).serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range logs(t) {
			os.Remove(name)
			os.Mkdir(name, 0o700)
		}
		io.WriteString(w, goodChunk+goodDone)
	}))
	workspace(t, "model: tiny\n")
	if r := shell("hello\n"); r.code != 74 || !strings.HasPrefix(r.out, "A spirit.") {
		t.Errorf("%+v", r)
	}
}

func TestEveryKindIsReadBack(t *testing.T) {
	t.Chdir(t.TempDir())
	var log sessionLog
	passage := "## Púca\n\nA spirit.\n" + strings.Repeat("x", 100_000)
	id, err := log.question("q")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind string
		data any
	}{
		{kindSearch, searchData{Source: "kb", Query: "puca"}},
		{kindCandidate, candidateData{Ref: "a.md#puca", Source: "kb", Text: passage}},
		{kindSelection, selectionData{Budget: 4000, Chosen: []string{"a.md#puca"},
			Left: []leftOut{{Ref: "b.md", Reason: "over budget"}}}},
		{kindVerdict, verdictData{Mark: "partly", Note: "short"}},
	} {
		if err := log.add(id, c.kind, c.data); err != nil {
			t.Fatal(err)
		}
	}
	list := events(t)
	if got := kinds(list); got != "question search candidate selection verdict" {
		t.Fatalf("kinds %q", got)
	}
	var c candidateData
	var s selectionData
	var v verdictData
	if err := list[2].decode(&c); err != nil || c.Text != passage {
		t.Errorf("candidate %d bytes %v", len(c.Text), err)
	}
	if err := list[3].decode(&s); err != nil || s.Left[0].Reason != "over budget" {
		t.Errorf("selection %+v %v", s, err)
	}
	if err := list[4].decode(&v); err != nil || v.Mark != "partly" || list[4].Question != id {
		t.Errorf("verdict %+v %v", v, err)
	}
}

func TestReadingADamagedLog(t *testing.T) {
	line := `{"v":1,"t":"2027-01-01T00:00:00Z","kind":"question","question":"s#1","data":{"text":"a"}}` + "\n"
	for name, c := range map[string]struct {
		log  string
		n    int
		fail bool
	}{
		"empty":             {"", 0, false},
		"last line cut off": {line + `{"v":1,"t":"20`, 1, false},
		"bad line":          {line + "nonsense\n" + line, 0, true},
		"another version":   {strings.Replace(line, `"v":1`, `"v":2`, 1), 0, true},
	} {
		list, err := readEvents(bytes.NewBufferString(c.log))
		if (err != nil) != c.fail || (!c.fail && len(list) != c.n) {
			t.Errorf("%s: %d events, %v", name, len(list), err)
		}
	}
}

// A line that failed may be half written, so nothing is added after it.
func TestFailedWriteStartsANewLog(t *testing.T) {
	t.Chdir(t.TempDir())
	var log sessionLog
	id, err := log.question("one")
	if err != nil {
		t.Fatal(err)
	}
	first := logs(t)[0]
	os.Remove(first)
	os.Mkdir(first, 0o700)
	if err := log.add(id, kindAnswer, answerData{}); repl.ExitCode(err) != 74 {
		t.Fatalf("%v", err)
	}
	os.Remove(first)
	next, err := log.question("two")
	if err != nil || next == id {
		t.Fatalf("%q %v", next, err)
	}
	if names := logs(t); len(names) != 1 || names[0] == first {
		t.Errorf("logs %v", names)
	}
}
