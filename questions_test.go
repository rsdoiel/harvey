package harvey

import (
	"context"
	"github.com/rsdoiel/passage"
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestQuestionSet reports, without a model, whether the known source of each
// question was found and selected. It runs in the current workspace named by
// HARVEY_WORKSPACE, with the questions in the file HARVEY_QUESTIONS. It fails
// only when a search does.
func TestQuestionSet(t *testing.T) {
	file, dir := os.Getenv("HARVEY_QUESTIONS"), os.Getenv("HARVEY_WORKSPACE")
	if file == "" || dir == "" {
		t.Skip("HARVEY_QUESTIONS and HARVEY_WORKSPACE are not set")
	}
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var questions []struct {
		ID       int    `yaml:"id"`
		Question string `yaml:"question"`
		// Each source is a passage that should be chosen: its reference
		// starts with Ref and its text has Has. None: nothing answers it.
		Sources []struct {
			Ref string `yaml:"ref"`
			Has string `yaml:"has"`
		} `yaml:"sources"`
	}
	if err := yaml.Unmarshal(src, &questions); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cfg, err := loadConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	wanted, ranked, selected := 0, 0, 0
	for _, q := range questions {
		list := passage.Keywords(passage.Words(q.Question), nil)
		f, err := search(context.Background(), cfg, list)
		if err != nil {
			t.Fatal(err)
		}
		candidates := rank(list, f.passages)
		chosen, _ := choose(candidates, passageBudget)
		size := 0
		for i, p := range chosen {
			size += tokens(p.block(i + 1))
		}
		t.Logf("Q%d %q: %d passages of sections %d, ~%d tokens chosen %d", q.ID, q.Question, len(candidates), len(f.passages), size, len(chosen))
		for _, s := range q.Sources {
			match := func(p excerpt) bool { return strings.HasPrefix(p.Ref, s.Ref) && strings.Contains(p.Text, s.Has) }
			r, c := slices.IndexFunc(candidates, match)+1, slices.IndexFunc(chosen, match)+1
			wanted++
			if r > 0 {
				ranked++
			}
			if c > 0 {
				selected++
			}
			t.Logf("    %s: candidate %d, chosen %d (0 is not)", s.Ref, r, c)
		}
		if len(q.Sources) == 0 {
			t.Logf("    nothing should answer it")
		}
		for i, p := range chosen {
			t.Logf("      [%d] %s", i+1, p.Ref)
		}
	}
	t.Logf("sources wanted %d, candidates %d, chosen %d", wanted, ranked, selected)
}
