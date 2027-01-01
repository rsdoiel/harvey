package harvey

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rsdoiel/repl"
)

type result struct {
	out, errw string
	code      int
}

// shell runs harvey as a shell does, with input that is not a terminal.
func shell(input string, args ...string) result {
	var out, errw bytes.Buffer
	code := Run(context.Background(), args, strings.NewReader(input), &out, &errw)
	return result{out.String(), errw.String(), code}
}

// screen gives line to the handler the screen is given.
func onScreen(line string) result {
	var out bytes.Buffer
	ctx := context.Background()
	err := registry().Handler(answer)(ctx, repl.NewSession(ctx, &out), line)
	errw := ""
	if err != nil {
		errw = err.Error()
	}
	return result{out.String(), errw, repl.ExitCode(err)}
}

func TestThreeWays(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		args []string
		code int
		want string // in the output, or in the error when code is not 0
	}{
		{[]string{"version"}, 0, "harvey " + Version},
		{[]string{"license"}, 0, "GNU Affero General Public License"},
		{[]string{"help"}, 0, "# EXIT STATUS"},
		{[]string{"help", "version"}, 0, "/version"},
		{[]string{"help", "nosuch"}, 2, "unknown command /nosuch"},
		{[]string{"help", "a", "b"}, 2, "usage: /help [NAME]"},
		{[]string{"version", "x"}, 2, "usage: /version"},
		{[]string{"license", "x"}, 2, "usage: /license"},
		{[]string{"nosuch"}, 2, "unknown command /nosuch"},
	} {
		line := "/" + strings.Join(c.args, " ")
		t.Run(line, func(t *testing.T) {
			got := map[string]result{
				"shell":  shell("", c.args...),
				"screen": onScreen(line),
				"script": shell(line + "\n"),
			}
			for way, r := range got {
				if r.code != c.code {
					t.Errorf("%s: exit %d, want %d (%s)", way, r.code, c.code, r.errw)
				}
				if r.out != got["shell"].out {
					t.Errorf("%s: output differs from the shell's:\n%s", way, r.out)
				}
				text := r.out
				if c.code != 0 {
					text = r.errw
				}
				if !strings.Contains(text, c.want) {
					t.Errorf("%s: no %q in %q", way, c.want, text)
				}
			}
		})
	}
}

func TestOptionsAreVerbs(t *testing.T) {
	for verb, options := range map[string][]string{
		"help":    {"-h", "-help", "--help"},
		"version": {"-v", "-version", "--version"},
		"license": {"-l", "-license", "--license"},
	} {
		want := shell("", verb)
		for _, o := range options {
			if got := shell("", o); got != want {
				t.Errorf("harvey %s: %+v, harvey %s: %+v", o, got, verb, want)
			}
		}
	}
	if got := shell("", "-h", "version"); got != shell("", "help", "version") {
		t.Errorf("harvey -h version: %+v", got)
	}
}

func TestBadCommandLine(t *testing.T) {
	for _, args := range [][]string{{"--nope"}, {"-v", "x"}, {"/version"}} {
		r := shell("", args...)
		if r.code != 2 || r.out != "" {
			t.Errorf("harvey %v: %+v", args, r)
		}
		if !strings.HasPrefix(r.errw, "harvey: ") || strings.Count(r.errw, "\n") != 1 {
			t.Errorf("harvey %v: error is not one line: %q", args, r.errw)
		}
	}
}

func TestPlainLineIsNotAnsweredYet(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, line := range []string{"what is a Púca?", "//version"} {
		for way, r := range map[string]result{"screen": onScreen(line), "script": shell(line + "\n")} {
			if r.code != 1 || r.out != "" || !strings.Contains(r.errw, "not built yet") {
				t.Errorf("%s %q: %+v", way, line, r)
			}
		}
	}
	if r := onScreen("  "); r.code != 0 {
		t.Errorf("blank line: %+v", r)
	}
}

func TestScriptStopsAtTheFirstFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	r := shell("/nosuch\n/version\n")
	if r.code != 2 || r.out != "" {
		t.Errorf("%+v", r)
	}
	if r.errw != "harvey: line 1: unknown command /nosuch\n" {
		t.Errorf("error %q", r.errw)
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, errors.New("no room") }

func TestWriteFailureIsIO(t *testing.T) {
	for _, verb := range []string{"help", "version", "license"} {
		var errw bytes.Buffer
		code := Run(context.Background(), []string{verb}, strings.NewReader(""), broken{}, &errw)
		if code != 74 {
			t.Errorf("%s: exit %d, want 74 (%s)", verb, code, errw.String())
		}
	}
}

func TestPipedRunsWithoutTheScreen(t *testing.T) {
	t.Chdir(t.TempDir())
	r := shell("/version\n")
	if r.code != 0 || strings.Contains(r.out, "\x1b") || strings.Count(r.out, "\n") != 1 {
		t.Errorf("%+v", r)
	}
	if r := shell(""); r != (result{}) {
		t.Errorf("no input: %+v", r)
	}
}
