package harvey

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/knowledge"
	"github.com/rsdoiel/markdownweb/toc"
	"github.com/rsdoiel/passage"
)

func TestSelectionKeepsToTheBudget(t *testing.T) {
	long := strings.Repeat("filler words here.\n\n", 600) + "the otter eats fish."
	note := func(ref, doc, title, text string) excerpt {
		return excerpt{passage.Section{Ref: ref, Doc: doc, Title: title, Text: text}, "notes"}
	}
	pool := []excerpt{
		note("a#1", "a", "", long),
		note("a#2", "a", "", "otter fish"),
		note("a#3", "a", "", "otter fish again"),
		note("b", "b", "", "an otter, briefly"),
		note("c", "c", "", "nothing of the kind"),
		note("d", "d", "Otter fish", "By R. S. Doiel"),
	}
	ranked := rank([]string{"otter", "fish"}, pool)
	if slices.ContainsFunc(ranked, func(p excerpt) bool { return p.Ref == "c" || p.Ref == "d" }) {
		t.Error("a passage with none of the words was ranked")
	}
	for _, p := range ranked {
		if tokens(p.Text) > passageTokens {
			t.Errorf("%s: %d tokens", p.Ref, tokens(p.Text))
		}
		if p.Ref == "a#1" && !strings.Contains(p.Text, "otter eats fish") {
			t.Error("a long passage was not cut around the words")
		}
	}
	chosen, left := choose(ranked, 1000000)
	if len(chosen) != 3 || len(left) != 1 || left[0].Reason != reasonDocument {
		t.Errorf("chosen %d, left %+v", len(chosen), left)
	}
	chosen, left = choose(ranked, tokens(ranked[0].block(1)))
	if len(chosen) != 1 || len(left) != 3 || left[0].Reason != reasonBudget {
		t.Errorf("chosen %d, left %+v", len(chosen), left)
	}
}

// material makes a collection of notes and a knowledge base, and settings that
// name them. It gives the collection's folder.
func material(t *testing.T) string {
	t.Helper()
	workspace(t, "model: llama3.2:1b\nsets: [notes]\n")
	root := t.TempDir()
	note := "---\ntitle: Signing\ndate: 2026-03-01\n---\n\n## Why\n\nI do not sign binaries because of the annual fee.\n\n## Garden\n\nbeans\n"
	if err := os.WriteFile(filepath.Join(root, "signing.md"), []byte(note), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("CMARKFIND_DIR", dir)
	if _, _, err := corpus.WriteConfig(dir); err != nil {
		t.Fatal(err)
	}
	cfg, err := corpus.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	db, err := corpus.OpenConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.FillCollection(context.Background(), "notes", root, toc.Limits{}); err != nil {
		t.Fatal(err)
	}
	kb, err := knowledge.Open(kbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer kb.Close()
	pid, err := kb.AddProject("antenna", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kb.AddObservation(pid, "note", "Unsigned binaries draw a warning on macOS."); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestQuestionWithPassages(t *testing.T) {
	f := ollama(t)
	material(t)
	r := shell("/ask Why are my binaries unsigned?\n")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	blog := "collection://notes/signing.md#why"
	for _, want := range []string{"A spirit.", blog, "kb observation 1", "[llama3.2:1b:"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in %q", want, r.out)
		}
	}
	sent := f.asked[0]["messages"].([]any)
	system := sent[0].(map[string]any)["content"].(string)
	user := sent[1].(map[string]any)["content"].(string)
	if system != instructions {
		t.Errorf("system %q", system)
	}
	for _, want := range []string{"annual fee", "warning on macOS", "Question: Why are my binaries unsigned?"} {
		if !strings.Contains(user, want) {
			t.Errorf("no %q in %q", want, user)
		}
	}
	if strings.Contains(user, "beans") {
		t.Error("a section with none of the words was sent")
	}
	var kinds []string
	var chosen selectionData
	for _, e := range events(t) {
		kinds = append(kinds, e.Kind)
		if e.Kind == kindSelection {
			e.decode(&chosen)
		}
	}
	want := []string{"question", "search", "search", "candidate", "candidate", "selection", "prompt", "answer"}
	if !slices.Equal(kinds, want) || len(chosen.Chosen) != 2 || chosen.Budget != passageBudget {
		t.Errorf("%q %+v", kinds, chosen)
	}
}

// A design is cited as kb writes it, and what is dated is shown with its day.
func TestPassagesHaveTheirReferenceAndDate(t *testing.T) {
	f := ollama(t)
	material(t)
	kb, err := knowledge.Open(kbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer kb.Close()
	projects, err := kb.Projects()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kb.AddRecord(knowledge.Record{RecordID: "DS-0001", ProjectID: projects[0].ID, Scope: "project",
		Path: "DS-0001.md", Title: "Releases", Date: "2026-04-02", Status: "accepted",
		Body: "**Decision.** The binaries stay unsigned."}); err != nil {
		t.Fatal(err)
	}
	r := shell("/ask Why are my binaries unsigned?\n")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	user := f.asked[0]["messages"].([]any)[1].(map[string]any)["content"].(string)
	for _, want := range []string{"collection://notes/signing.md#why (2026-03-01)", "antenna/DS-0001 (2026-04-02)"} {
		if !strings.Contains(user, "] "+want+"\n") {
			t.Errorf("no %q in %q", want, user)
		}
		if !strings.Contains(r.out, "] "+want+"\n") {
			t.Errorf("no %q in %q", want, r.out)
		}
	}
}

func TestUnreadablePageIsIO(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("the file cannot be made unreadable")
	}
	f := ollama(t)
	root := material(t)
	if err := os.Chmod(filepath.Join(root, "signing.md"), 0); err != nil {
		t.Fatal(err)
	}
	if r := shell("Signed binaries?\n"); r.code != exitIO || len(f.asked) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestNothingFoundIsSaidToTheModel(t *testing.T) {
	f := ollama(t)
	material(t)
	r := shell("Quokkas?\n")
	user := f.asked[0]["messages"].([]any)[1].(map[string]any)["content"].(string)
	if r.code != 0 || !strings.Contains(r.out, "[no passages were found]") || !strings.Contains(user, "(none)") {
		t.Errorf("%+v %q", r, user)
	}
}

func TestUnknownSetIsNoInput(t *testing.T) {
	f := ollama(t)
	material(t)
	if err := os.WriteFile(configPath, []byte("model: llama3.2:1b\nsets: [absent]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := shell("Signed?\n"); r.code != exitNoInput || len(f.asked) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestAskNeedsAQuestion(t *testing.T) {
	workspace(t, "")
	if r := shell("/ask\n"); r.code != exitUsage {
		t.Errorf("%+v", r)
	}
}
