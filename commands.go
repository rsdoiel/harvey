package harvey

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/rsdoiel/repl"
)

const prefix = "/"

// commands is the one table of harvey's commands, for the shell, the screen and
// scripts.
func commands() []repl.Verb {
	return []repl.Verb{
		{Name: "help", Args: "[NAME]", Help: "show the help, or tell about one command", Run: help},
		{Name: "version", Help: "show the version", Run: fixed("version", versionText)},
		{Name: "license", Help: "show the license", Run: fixed("license", LicenseText)},
	}
}

// registry makes the registry of the command table. Its help replaces the
// registry's own.
func registry() *repl.Registry {
	reg := repl.NewRegistry(prefix)
	for _, v := range commands() {
		reg.Add(v)
	}
	return reg
}

var versionText = fmt.Sprintf("%s %s %s\n", appName, Version, ReleaseHash)

// answer is given the lines that are not commands.
func answer(_ context.Context, _ *repl.Session, line string) error {
	if strings.TrimSpace(line) == "" {
		return nil
	}
	return repl.WithExitCode(exitNegative, errors.New("answering questions is not built yet"))
}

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
