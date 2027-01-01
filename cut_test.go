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

// cut adds one document and gives its passages' references and what the
// model is shown of them.
func cut(text string) (refs, blocks []string) {
	var f found
	f.add("kb", "x", "Doc", text)
	for _, p := range f.passages {
		refs, blocks = append(refs, p.Ref), append(blocks, p.block(1))
	}
	return refs, blocks
}

func TestCutKeepsHeadingsAsWritten(t *testing.T) {
	refs, blocks := cut("## Learning C#\n\ntext\n")
	want := []string{"[1] x#learning-c\nDoc — Learning C#\ntext\n\n"}
	if !slices.Equal(blocks, want) || !slices.Equal(refs, []string{"x#learning-c"}) {
		t.Errorf("%q %q", refs, blocks)
	}
	// a heading with no text is no passage, and still counts for the anchor
	refs, _ = cut("## Why\n\n## Why\n\ntext\n")
	if !slices.Equal(refs, []string{"x#why-2"}) {
		t.Errorf("%q", refs)
	}
	// a fence is closed only by a bare one
	refs, _ = cut("```markdown\n```go\n## inside\n```\n")
	if !slices.Equal(refs, []string{"x"}) {
		t.Errorf("%q", refs)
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
	list := passage.Keywords(passage.Words("図書館はどこですか"), nil)
	f, err := search(context.Background(), config{Sets: []string{"notes"}}, list)
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, p := range rank(list, f.passages) {
		refs = append(refs, p.Ref)
	}
	if want := []string{"collection://notes/library.md#町"}; !slices.Equal(refs, want) {
		t.Errorf("%q, want %q", refs, want)
	}
}
