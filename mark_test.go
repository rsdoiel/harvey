package harvey

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// verdicts are the marks in one log, by question.
func verdicts(t *testing.T, path string) map[string]verdictData {
	t.Helper()
	list, err := readLog(path)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]verdictData{}
	for _, e := range list {
		if e.Kind == kindVerdict {
			var v verdictData
			if err := e.decode(&v); err != nil {
				t.Fatal(err)
			}
			got[e.Question] = v
		}
	}
	return got
}

// idOf is the id of question n of a log.
func idOf(path string, n string) string {
	return strings.TrimSuffix(filepath.Base(path), ".jsonl") + "#" + n
}

func answering(t *testing.T) {
	t.Helper()
	ollama(t)
	workspace(t, "model: llama3.2:1b\n")
}

func TestMarkMarksTheLastAnswer(t *testing.T) {
	answering(t)
	r := shell("Who?\nWhat?\n/mark 2 it's only half\n")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	path := logs(t)[0]
	id := idOf(path, "2")
	got := verdicts(t, path)
	if len(got) != 1 || got[id] != (verdictData{Mark: "partly", Note: "it's only half"}) {
		t.Errorf("%+v", got)
	}
	if !strings.HasSuffix(r.out, "marked "+id+": partly\n") {
		t.Errorf("%q", r.out)
	}
}

func TestMarkFromTheShellMarksTheLogWrittenLast(t *testing.T) {
	answering(t)
	shell("Who?\n")
	first := logs(t)[0]
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(first, old, old); err != nil {
		t.Fatal(err)
	}
	shell("What?\n")
	if r := shell("", "mark", "1"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	for _, path := range logs(t) {
		want := 1
		if path == first {
			want = 0
		}
		if got := verdicts(t, path); len(got) != want {
			t.Errorf("%s: %+v", path, got)
		}
	}
}

func TestMarkNeedsAMarkAndAnAnswer(t *testing.T) {
	answering(t)
	if r := shell("", "mark", "1"); r.code != exitNoInput {
		t.Errorf("no log: %+v", r)
	}
	for _, line := range []string{"/mark", "/mark 4", "/mark good"} {
		if r := shell("Who?\n" + line + "\n"); r.code != exitUsage {
			t.Errorf("%s: %+v", line, r)
		}
	}
}

func TestMarkLeavesAnUnfinishedLogAlone(t *testing.T) {
	answering(t)
	shell("Who?\n")
	path := logs(t)[0]
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"v":1,`)
	f.Close()
	before, _ := os.ReadFile(path)
	r := shell("", "mark", "1")
	after, _ := os.ReadFile(path)
	if r.code != exitData || string(before) != string(after) {
		t.Errorf("%+v", r)
	}
}

func TestAnswerOffersAMark(t *testing.T) {
	answering(t)
	if r := shell("Who?\n"); !strings.HasSuffix(r.out, markOffer) {
		t.Errorf("%q", r.out)
	}
}
