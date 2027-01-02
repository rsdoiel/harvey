package harvey

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/rsdoiel/repl"
)

const (
	goodChunk = `{"message":{"role":"assistant","content":"A sp"},"done":false}
{"message":{"role":"assistant","content":"irit."},"done":false}
`
	goodDone = `{"message":{"role":"assistant","content":""},"done":true,"done_reason":"stop","load_duration":6150000000,"prompt_eval_count":27,"prompt_eval_duration":660000000,"eval_count":3,"eval_duration":300000000}
`
)

type fake struct {
	status int    // of /api/chat
	reply  string // of /api/chat

	mu    sync.Mutex
	asked []map[string]any
}

// ollama serves the parts of Ollama's API that harvey uses and points harvey
// at it.
func ollama(t *testing.T) *fake {
	t.Helper()
	f := &fake{status: 200, reply: goodChunk + goodDone}
	f.serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			io.WriteString(w, `{"models":[{"name":"tiny:latest","size":637000000},{"name":"llama3.2:1b","size":1300000000}]}`)
		case "/api/chat":
			var req map[string]any
			json.NewDecoder(r.Body).Decode(&req)
			f.mu.Lock()
			f.asked = append(f.asked, req)
			f.mu.Unlock()
			w.WriteHeader(f.status)
			io.WriteString(w, f.reply)
		default:
			http.NotFound(w, r)
		}
	}))
	return f
}

func (f *fake) serve(t *testing.T, h http.Handler) {
	t.Helper()
	server := httptest.NewServer(h)
	old := ollamaURL
	ollamaURL = server.URL
	t.Cleanup(func() { ollamaURL = old; server.Close() })
}

func TestQuestionIsAnswered(t *testing.T) {
	want := "A spirit.\n[llama3.2:1b: 27 prompt + 3 answer tokens of 8192; load 6.2s, prompt 0.7s, answer 0.3s, 10.0 tok/s]\n" + markOffer
	for line, sent := range map[string]string{"what is a Púca?": "what is a Púca?", "//version": "/version"} {
		f := ollama(t)
		workspace(t, "model: llama3.2:1b\n")
		for way, r := range map[string]result{"screen": onScreen(line), "script": shell(line + "\n")} {
			if r.code != 0 || r.out != want {
				t.Errorf("%s %q: %+v", way, line, r)
			}
		}
		if len(f.asked) != 2 {
			t.Fatalf("%q: %d requests", line, len(f.asked))
		}
		got, _ := json.Marshal(f.asked[0])
		expect, _ := json.Marshal(map[string]any{
			"model":    "llama3.2:1b",
			"messages": []any{map[string]any{"role": "user", "content": sent}},
			"options":  map[string]any{"num_ctx": 8192},
			"stream":   true, "think": false, "truncate": false, "shift": false,
		})
		if string(got) != string(expect) {
			t.Errorf("request\n%s\nwant\n%s", got, expect)
		}
	}
}

func TestContextTokensSetting(t *testing.T) {
	f := ollama(t)
	workspace(t, "model: tiny\ncontext_tokens: 2048\n")
	r := shell("hello\n")
	if r.code != 0 || !strings.Contains(r.out, "of 2048;") {
		t.Fatalf("%+v", r)
	}
	if n := f.asked[0]["options"].(map[string]any)["num_ctx"]; n != 2048.0 {
		t.Errorf("num_ctx %v", n)
	}
}

func TestNoModelChosen(t *testing.T) {
	f := ollama(t)
	t.Chdir(t.TempDir())
	r := shell("hello\n")
	if r.code != 78 || r.out != "" || !strings.Contains(r.errw, "/model") {
		t.Errorf("%+v", r)
	}
	if len(f.asked) != 0 {
		t.Errorf("asked %v", f.asked)
	}
}

func TestModelCommand(t *testing.T) {
	ollama(t)
	workspace(t, "model: tiny\n")
	list := "  llama3.2:1b  1.3 GB\n* tiny:latest  0.6 GB\n"
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"model"}, 0, list},
		{[]string{"model", "llama3.2:1b"}, 0, "model: llama3.2:1b\n"},
		{[]string{"model", "tiny"}, 0, "model: tiny:latest\n"},
		{[]string{"model", "nosuch"}, 66, "not installed"},
		{[]string{"model", "a", "b"}, 2, "usage: /model [NAME]"},
	} {
		line := "/" + strings.Join(c.args, " ")
		for way, r := range map[string]result{"shell": shell("", c.args...), "screen": onScreen(line), "script": shell(line + "\n")} {
			text := r.out
			if c.code != 0 {
				text = r.errw
			}
			if r.code != c.code || !strings.Contains(text, c.want) {
				t.Errorf("%s %s: %+v", way, line, r)
			}
		}
	}
}

func TestModelChoiceLasts(t *testing.T) {
	f := ollama(t)
	t.Chdir(t.TempDir())
	r := shell("/model tiny\nhello\n/model\n")
	if r.code != 0 || !strings.Contains(r.out, "* tiny:latest") {
		t.Fatalf("%+v", r)
	}
	if f.asked[0]["model"] != "tiny:latest" {
		t.Errorf("asked %v", f.asked[0]["model"])
	}
}

func TestShellModelReadsTheSettings(t *testing.T) {
	ollama(t)
	workspace(t, "nosuch: 1\n")
	if r := shell("", "model"); r.code != 78 {
		t.Errorf("%+v", r)
	}
}

func TestServerNotReachable(t *testing.T) {
	old := ollamaURL
	ollamaURL = "http://127.0.0.1:1"
	t.Cleanup(func() { ollamaURL = old })
	workspace(t, "model: tiny\n")
	for _, line := range []string{"/model", "/model tiny", "hello"} {
		if r := shell(line + "\n"); r.code != 69 || r.out != "" || !strings.Contains(r.errw, "ollama") {
			t.Errorf("%s: %+v", line, r)
		}
	}
}

func TestServerFailures(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		reply  string
		code   int
		want   string
	}{
		"not installed": {404, `{"error":"model 'tiny' not found"}`, 66, "not found"},
		"too long":      {400, `{"error":"the prompt is longer than the context length"}`, 65, "longer than"},
		"server error":  {500, `{"error":"out of memory"}`, 69, "out of memory"},
		"error line":    {200, goodChunk + `{"error":"runner stopped"}` + "\n", 69, "runner stopped"},
		"cut stream":    {200, goodChunk, 74, "before the answer was complete"},
		"bad line":      {200, "not JSON\n", 65, "ollama"},
	} {
		f := ollama(t)
		f.status, f.reply = c.status, c.reply
		workspace(t, "model: tiny\n")
		if r := shell("hello\n"); r.code != c.code || !strings.Contains(r.errw, c.want) {
			t.Errorf("%s: %+v", name, r)
		} else if strings.Contains(r.out, "tokens") {
			t.Errorf("%s: counts for a failed answer: %q", name, r.out)
		}
	}
}

func TestAnswerCutOffIsSaid(t *testing.T) {
	f := ollama(t)
	f.reply = goodChunk + strings.Replace(goodDone, `"stop"`, `"length"`, 1)
	workspace(t, "model: tiny\n")
	if r := shell("hello\n"); r.code != 0 || !strings.Contains(r.out, "; cut off: the context window is full]\n") {
		t.Errorf("%+v", r)
	}
}

func TestAnswerHasNoControlCharacters(t *testing.T) {
	f := ollama(t)
	f.reply = `{"message":{"content":"a\u001b[2Jb\r\u009bc\n\td\n"},"done":false}` + "\n" + goodDone
	workspace(t, "model: tiny\n")
	if r := shell("hello\n"); !strings.HasPrefix(r.out, "a[2Jbc\n\td\n[tiny:") {
		t.Errorf("%q", r.out)
	}
}

func TestAnswerWriteFailureIsIO(t *testing.T) {
	ollama(t)
	workspace(t, "model: tiny\n")
	var errw bytes.Buffer
	if code := Run(context.Background(), nil, strings.NewReader("hello\n"), broken{}, &errw); code != 74 {
		t.Errorf("exit %d (%s)", code, errw.String())
	}
}

// hang never answers a chat request, and says on asked that one has arrived.
func hang(t *testing.T) (asked chan struct{}) {
	t.Helper()
	asked = make(chan struct{}, 1)
	release := make(chan struct{})
	new(fake).serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- struct{}{}
		<-release
	}))
	t.Cleanup(func() { close(release) }) // runs before the server is closed
	return asked
}

func TestCancelledQuestion(t *testing.T) {
	asked := hang(t)
	workspace(t, "model: tiny\n")
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-asked; cancel() }()
	var out bytes.Buffer
	err := newApp().registry().Handler(newApp().answer)(ctx, repl.NewSession(ctx, &out), "hello")
	// the screen knows a cancel by context.Canceled
	if repl.ExitCode(err) != 75 || !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
}

// A question is not a command line: its apostrophes and quotes are its own.
func TestAskSendsTheWordsAsTyped(t *testing.T) {
	question := `Why don't I  say "AI"?`
	for way, ask := range map[string]func() result{
		"script": func() result { return shell("/ask " + question + "\n") },
		"screen": func() result { return onScreen("/ask " + question) },
		"shell":  func() result { return shell("", "ask", question) },
	} {
		f := ollama(t)
		workspace(t, "model: llama3.2:1b\n")
		if r := ask(); r.code != 0 {
			t.Errorf("%s: %+v", way, r)
			continue
		}
		got := f.asked[0]["messages"].([]any)[0].(map[string]any)["content"]
		if got != question {
			t.Errorf("%s: sent %q", way, got)
		}
	}
}
