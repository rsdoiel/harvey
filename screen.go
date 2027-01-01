package harvey

import (
	"context"
	"fmt"

	"github.com/rsdoiel/repl"
)

// screen runs the full screen interface until the user quits.
func screen(ctx context.Context) error {
	r := repl.New(repl.WithPrompt(appName + "> "))
	defer r.Close()
	fmt.Fprintf(r.Output(), "%s %s. Type %shelp for help, Ctrl+D on an empty line to quit.\n", appName, Version, prefix)
	reg := registry()
	r.Line(reg.Handler(answer))
	r.Complete(reg.Complete(nil))
	return repl.WithExitCode(exitIO, r.Run(ctx))
}
