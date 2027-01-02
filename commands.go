package harvey

import (
	"context"
	"fmt"
	"io"

	"github.com/rsdoiel/repl"
)

const prefix = "/"

// app is one run of harvey: what it has read and what has been chosen.
type app struct {
	cfg *config // nil until the settings file is read
	use string  // the model chosen with /model
	log sessionLog
}

func newApp() *app { return &app{} }

// settings reads the settings file, once.
func (a *app) settings() (config, error) {
	if a.cfg == nil {
		cfg, err := loadConfig(configPath)
		if err != nil {
			return cfg, err
		}
		a.cfg = &cfg
	}
	return *a.cfg, nil
}

// commands is the one table of harvey's commands, for the shell, the screen and
// scripts.
func (a *app) commands() []repl.Verb {
	return []repl.Verb{
		{Name: "ask", Args: "QUESTION...", Help: "ask a question, as a line without a command does", Raw: true, Run: a.ask},
		{Name: "export", Args: "[SESSION...]", Help: "write marked questions, or those of the named sessions, without their marks", Run: a.export},
		{Name: "help", Args: "[NAME]", Help: "show the help, or tell about one command", Run: help},
		{Name: "mark", Args: "1|2|3 [NOTE]", Help: "mark the last answer good, partly or wrong", Raw: true, Run: a.mark},
		{Name: "model", Args: "[NAME]", Help: "list the installed models, or choose one", Run: a.model},
		{Name: "version", Help: "show the version", Run: fixed("version", versionText)},
		{Name: "license", Help: "show the license", Run: fixed("license", LicenseText)},
	}
}

// registry makes the registry of the command table. Its help replaces the
// registry's own.
func (a *app) registry() *repl.Registry {
	reg := repl.NewRegistry(prefix)
	for _, v := range a.commands() {
		reg.Add(v)
	}
	return reg
}

var versionText = fmt.Sprintf("%s %s %s\n", appName, Version, ReleaseHash)

// fixed is a verb that takes no arguments and writes text.
func fixed(name, text string) repl.VerbHandler {
	return func(_ context.Context, s *repl.Session, args []string) error {
		if len(args) != 0 {
			return usage(name)
		}
		return emit(s, text)
	}
}

// usage is the error for a command given the wrong arguments.
func usage(form string) error {
	return repl.WithExitCode(exitUsage, fmt.Errorf("usage: %s%s", prefix, form))
}

// emit writes a command's result.
func emit(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	return repl.WithExitCode(exitIO, err)
}
