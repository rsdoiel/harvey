package harvey

import (
	"os"
	"path/filepath"
	"testing"
)

// workspace makes a directory the current one, with text as its harvey.yaml.
func workspace(t *testing.T, text string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("agents", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("agents", "harvey.yaml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConfigAccepted(t *testing.T) {
	for _, text := range []string{"", "# nothing\n", "{}\n", "---\n", "~\n",
		"model: llama3\n", "context_tokens: 2048\n", "model:\n"} {
		workspace(t, text)
		if r := shell("/version\n"); r.code != 0 {
			t.Errorf("%q: %+v", text, r)
		}
	}
}

func TestConfigWrong(t *testing.T) {
	for _, text := range []string{
		"nosuch: 1\n",
		"context_tokens: 0\n",
		"context_tokens: many\n",
		"model: [a]\n",
		"- a\n",
		"a word\n",
		"a: [\n",
		"{}\n---\n{}\n",
		"---\n---\nmodel: x\n",
	} {
		workspace(t, text)
		r := shell("/version\n")
		if r.code != 78 || r.out != "" {
			t.Errorf("%q: %+v", text, r)
		}
		// help, version and license work when the file is wrong
		if r := shell("", "version"); r.code != 0 {
			t.Errorf("%q: shell version: %+v", text, r)
		}
	}
}

func TestConfigNotReadable(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("agents", "harvey.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if r := shell("/version\n"); r.code != 74 {
		t.Errorf("a directory: %+v", r)
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	workspace(t, "")
	if err := os.Chmod(filepath.Join("agents", "harvey.yaml"), 0); err != nil {
		t.Fatal(err)
	}
	if r := shell("/version\n"); r.code != 77 {
		t.Errorf("no permission: %+v", r)
	}
}
