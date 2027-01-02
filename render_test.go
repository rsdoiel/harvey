package harvey

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// page reads the Markdown of question n of the only log.
func page(t *testing.T, n string) string {
	t.Helper()
	path := strings.TrimSuffix(logs(t)[0], ".jsonl") + "-" + n + ".md"
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("%s: mode %o", path, mode)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func holds(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in:\n%s", w, text)
		}
	}
}

func TestEachQuestionIsRendered(t *testing.T) {
	answering(t)
	if r := shell("Who?\nWhat?\n/mark 3 not so\n"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	first, second := page(t, "1"), page(t, "2")
	holds(t, first, "title: Who?", "# Who?", "A spirit.", "llama3.2:1b")
	holds(t, second, "# What?", "## Mark\n\nwrong\n", "not so")
	if strings.Contains(first, "## Mark") {
		t.Error("an unmarked question has a mark")
	}
}

func TestRenderedWithWhatWasSent(t *testing.T) {
	ollama(t)
	material(t)
	if r := shell("Why are my binaries unsigned?\n"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	holds(t, page(t, "1"), "## Sent to the model", instructions, "annual fee", "warning on macOS")
}

func TestFailedAnswerIsRendered(t *testing.T) {
	f := ollama(t)
	f.status, f.reply = 500, `{"error":"out of memory"}`
	workspace(t, "model: llama3.2:1b\n")
	r := shell("Who?\n")
	if r.code == 0 {
		t.Fatalf("%+v", r)
	}
	holds(t, page(t, "1"), "# Who?", "## Failed")
}

func TestExportHidesTheMarks(t *testing.T) {
	answering(t)
	shell("Who?\nWhat?\n/mark 2 ZEBRA\n")
	path := logs(t)[0]
	marked, unmarked := idOf(path, "2"), idOf(path, "1")
	r := shell("", "export")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	holds(t, r.out, marked, "# What?", "A spirit.")
	for _, not := range []string{"ZEBRA", "## Mark", "# Who?"} {
		if strings.Contains(r.out, not) {
			t.Errorf("%q is in:\n%s", not, r.out)
		}
	}
	session := strings.TrimSuffix(idOf(path, ""), "#")
	holds(t, shell("", "export", session).out, marked, unmarked)
}

func TestExportNeedsSomethingToExport(t *testing.T) {
	answering(t)
	if r := shell("", "export"); r.code != exitNoInput {
		t.Errorf("no log: %+v", r)
	}
	shell("Who?\n")
	if r := shell("", "export"); r.code != exitNoInput {
		t.Errorf("nothing marked: %+v", r)
	}
	if r := shell("", "export", "nosuch"); r.code != exitNoInput {
		t.Errorf("no such session: %+v", r)
	}
	if r := shell("", "export", "../x"); r.code != exitUsage {
		t.Errorf("a path: %+v", r)
	}
}

// A workspace may hold the logs of an earlier harvey beside these.
func TestExportPassesOverAnOlderLog(t *testing.T) {
	answering(t)
	shell("Who?\n/mark 1\n")
	old := filepath.Join(logDir, "harvey-session-old.jsonl")
	if err := os.WriteFile(old, []byte(`{"kind":"session_start"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := shell("", "export")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	holds(t, r.out, "# Who?")
	if r := shell("", "export", "harvey-session-old"); r.code != exitData {
		t.Errorf("named: %+v", r)
	}
}
