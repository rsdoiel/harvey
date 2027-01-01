package harvey

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/knowledge"
	"github.com/rsdoiel/markdownweb/toc"
)

func TestQueryWords(t *testing.T) {
	got := queryWords(`Why don't I ship "signed" binaries, and why SQLite?`)
	want := []string{"ship", "signed", "binaries", "sqlite"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, not %q", got, want)
	}
	if q := orQuery(want[:2]); q != `"ship" OR "signed"` {
		t.Errorf("query %q", q)
	}
}

func TestSections(t *testing.T) {
	src := "---\ntitle: Otters\n---\n\nintro\n\n## Food\n\nfish\n\n```\n## not a heading\n```\n\n**Rationale.** because\n"
	title, got := sections(src)
	want := []section{{"", "intro"}, {"Food", "fish\n\n```\n## not a heading\n```"}, {"Rationale", "because"}}
	if title != "Otters" || !slices.Equal(got, want) {
		t.Errorf("%q %q", title, got)
	}
}

func TestSelectionKeepsToTheBudget(t *testing.T) {
	long := strings.Repeat("filler words here.\n\n", 600) + "the otter eats fish."
	pool := []passage{
		{Ref: "a#1", Doc: "a", Text: long},
		{Ref: "a#2", Doc: "a", Text: "otter fish"},
		{Ref: "a#3", Doc: "a", Text: "otter fish again"},
		{Ref: "b", Doc: "b", Text: "an otter, briefly"},
		{Ref: "c", Doc: "c", Text: "nothing of the kind"},
		{Ref: "d", Doc: "d", Title: "Otter fish", Text: "By R. S. Doiel"},
	}
	ranked := rank([]string{"otter", "fish"}, pool)
	if slices.ContainsFunc(ranked, func(p passage) bool { return p.Ref == "c" || p.Ref == "d" }) {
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
// name them.
func material(t *testing.T) {
	t.Helper()
	workspace(t, "model: llama3.2:1b\nsets: [notes]\n")
	root := t.TempDir()
	note := "---\ntitle: Signing\n---\n\n## Why\n\nI do not sign binaries because of the annual fee.\n\n## Garden\n\nbeans\n"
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
