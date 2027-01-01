// Package harvey answers questions with a small language model, choosing what
// the model sees for each one.
package harvey

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/charmbracelet/x/term"
	"github.com/rsdoiel/repl"
)

const appName = "harvey"

/** Run is the harvey program. With a verb it runs the verb. Without one it
 * opens the screen when input and output are both terminals, and otherwise
 * runs the input as a script.
 *
 * Parameters:
 *   ctx (context.Context) — ends what is running
 *   args ([]string) — the command line, without the program's name
 *   in (io.Reader) — the script, or the terminal
 *   out (io.Writer) — where results go
 *   errw (io.Writer) — where errors go, one line each
 *
 * Returns:
 *   int — the exit code
 *
 * Example:
 *   os.Exit(harvey.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
 */
func Run(ctx context.Context, args []string, in io.Reader, out, errw io.Writer) int {
	err := run(ctx, args, in, out)
	if err != nil {
		fmt.Fprintf(errw, "%s: %v\n", appName, err)
	}
	return repl.ExitCode(err)
}

func run(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	words, err := commandLine(args)
	if err != nil {
		return repl.WithExitCode(exitUsage, err)
	}
	a := newApp()
	if len(words) > 0 {
		return a.registry().Do(ctx, repl.NewSession(ctx, out), words[0], words[1:])
	}
	if _, err := a.settings(); err != nil {
		return err
	}
	if isTerminal(in) && isTerminal(out) {
		return a.screen(ctx)
	}
	return a.registry().Script(ctx, repl.NewSession(ctx, out), in, a.answer, nil)
}

// commandLine reads the options. An option that has a verb of the same name
// becomes that verb, so that both do one thing.
func commandLine(args []string) ([]string, error) {
	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	options := []struct {
		short, verb string
		set         bool
	}{{short: "h", verb: "help"}, {short: "v", verb: "version"}, {short: "l", verb: "license"}}
	for i := range options {
		fs.BoolVar(&options[i].set, options[i].short, false, "")
		fs.BoolVar(&options[i].set, options[i].verb, false, "")
	}
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	for _, o := range options {
		if o.set {
			return append([]string{o.verb}, fs.Args()...), nil
		}
	}
	return fs.Args(), nil
}

// isTerminal reports whether stream is a terminal.
func isTerminal(stream any) bool {
	f, ok := stream.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(f.Fd())
}
