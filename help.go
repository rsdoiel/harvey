package harvey

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/rsdoiel/repl"
)

// help shows the manual page, or one command of the table.
func help(_ context.Context, s *repl.Session, args []string) error {
	switch len(args) {
	case 0:
		return emit(s, manPage())
	case 1:
		table := commands()
		i := slices.IndexFunc(table, func(v repl.Verb) bool { return v.Name == args[0] })
		if i < 0 {
			return repl.WithExitCode(exitUsage, fmt.Errorf("unknown command %s%s", prefix, args[0]))
		}
		return emit(s, fmt.Sprintf("%s\n  %s\n", form(table[i]), table[i].Help))
	}
	return usage("help [NAME]")
}

// form is a command as it is typed.
func form(v repl.Verb) string { return strings.TrimSpace(prefix + v.Name + " " + v.Args) }

// manPage is the help text, which the build also makes into the manual page.
func manPage() string {
	var list strings.Builder
	for _, v := range commands() {
		fmt.Fprintf(&list, "%s\n: %s\n\n", form(v), v.Help)
	}
	return fmt.Sprintf(manText, Version, ReleaseHash, ReleaseDate, list.String())
}

const manText = `---
title: harvey
section: 1
header: user manual
footer: version %s %s
date: %s
author: R. S. Doiel
---

# NAME

harvey — work with a small language model

# SYNOPSIS

harvey [-h|--help] [-v|--version] [-l|--license]

harvey VERB [ARGUMENTS...]

harvey

# DESCRIPTION

harvey is being rewritten. It does not answer questions yet.

With no verb and a terminal, harvey opens its screen, where Ctrl+D on an empty
line quits. When its input or output is not a terminal, harvey runs the input
as a script, without the screen.

# COMMANDS

On the screen and in a script a command is "/" and a name. In the shell the
name is a verb of harvey, without the "/". Any other line is a question. A line
that starts with "//" is a question that starts with "/".

A script stops at the first line that fails.

%s# OPTIONS

-h, --help
: the same as the help verb

-v, --version
: the same as the version verb

-l, --license
: the same as the license verb

# FILES

agents/harvey.yaml
: the settings, in the current directory. It may be missing. There are no
  settings yet, so a file that has any is wrong. help, version and license do
  not read it.

# EXIT STATUS

0
: success

1
: a question was asked, and answering is not built yet

2
: bad command line or command

74
: a read or write failed

77
: agents/harvey.yaml may not be read

78
: agents/harvey.yaml is wrong
`
