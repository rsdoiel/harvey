package harvey

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/toc"
	"github.com/rsdoiel/passage"
)

func TestBlockNamesTheSection(t *testing.T) {
	p := excerpt{passage.Section{Ref: "x#why", Title: "Doc", Heading: "Why", Text: "text"}, "kb"}
	want := "[1] x#why\nDoc — Why\ntext\n\n"
	if got := p.block(1); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestChineseQuestionFindsAPassage(t *testing.T) {
	workspace(t, "")
	root := t.TempDir()
	for name, text := range map[string]string{"library.md": "## 町\n\n町の図書館へ行く。\n", "drawing.md": "## 図\n\n図を書く。\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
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
	if _, err := db.FillCollection(context.Background(), "notes", root, toc.Limits{}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	f, err := search(context.Background(), config{Sets: []string{"notes"}}, "図書館はどこですか")
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, p := range rank(f.keywords, f.passages) {
		refs = append(refs, p.Ref)
	}
	if want := []string{"collection://notes/library.md#町"}; !slices.Equal(refs, want) {
		t.Errorf("%q, want %q", refs, want)
	}
}
