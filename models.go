package harvey

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/rsdoiel/repl"
)

// model lists the installed models, or chooses one for this run of harvey.
func (a *app) model(ctx context.Context, s *repl.Session, args []string) error {
	if len(args) > 1 {
		return usage("model [NAME]")
	}
	cfg, err := a.settings()
	if err != nil {
		return err
	}
	installed, err := models(ctx)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return emit(s, modelList(installed, a.chosen(cfg)))
	}
	i := slices.IndexFunc(installed, func(m model) bool { return m.Name == tagged(args[0]) })
	if i < 0 {
		return repl.WithExitCode(exitNoInput, fmt.Errorf("model %s is not installed", args[0]))
	}
	a.use = installed[i].Name
	return emit(s, fmt.Sprintf("model: %s\n", a.use))
}

// chosen is the model questions are sent to, or "" when there is none.
func (a *app) chosen(cfg config) string {
	if a.use != "" {
		return a.use
	}
	return cfg.Model
}

// modelList is one line for each model, with the chosen one marked.
func modelList(installed []model, chosen string) string {
	width := 0
	for _, m := range installed {
		width = max(width, len(m.Name))
	}
	var b strings.Builder
	for _, m := range installed {
		mark := " "
		if chosen != "" && m.Name == tagged(chosen) {
			mark = "*"
		}
		fmt.Fprintf(&b, "%s %-*s  %.1f GB\n", mark, width, m.Name, float64(m.Size)/1e9)
	}
	return b.String()
}

// tagged is a model's full name: a name without a tag means "latest".
func tagged(name string) string {
	if strings.Contains(name[strings.LastIndex(name, "/")+1:], ":") {
		return name
	}
	return name + ":latest"
}
