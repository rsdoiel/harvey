//go:build linux || darwin

package harvey

import (
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/term"
)

// These tests run the REPL on a real pseudo-terminal, so termlib's raw-mode
// LineEditor.Prompt is what reads the keys, as it is for a person. They check
// what harvey adds around the editor: the prompt, the history file loaded at
// the start and written at the end, Tab completion of slash commands, and what
// ends a session. The editor's own keys are tested in termlib. The other REPL
// tests script stdin from a file, which takes the plain-line path.

const (
	ctrlC = "\x03"
	ctrlD = "\x04"
	up    = "\x1b[A"
	// helpMarker is a line only /help prints.
	helpMarker = "! COMMAND"
)

// ttyFixture is the scripted fixture with stdin and the output on a pty, and
// the real isTerminal, so Run takes the interactive path.
func ttyFixture(t *testing.T) (*Agent, *ttyPair) {
	t.Helper()
	a := scriptedFixture(t, true, "")
	tty := newTTY(t)
	a.stdin = tty.slave
	isTerminal = func(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }
	return a, tty
}

// startRun runs the REPL and returns a channel for what Run returns, and the
// length of the output once the first prompt is showing.
func startRun(t *testing.T, a *Agent, tty *ttyPair) (<-chan error, int) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- a.Run(tty.slave) }()
	// The ready line comes just before the first prompt; the prompt itself is
	// written only after the terminal is in raw mode, so keys typed once it
	// shows are the editor's and not the terminal driver's.
	at := tty.waitFor(t, "/exit to quit", 1, 0)
	return done, tty.waitFor(t, " > ", 1, at)
}

// finished waits for Run to return.
func finished(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
		return nil
	}
}

func readHistory(t *testing.T, a *Agent) []string {
	t.Helper()
	data, err := a.Workspace.ReadFile(cmdHistoryFile)
	if err != nil {
		t.Fatalf("no history file: %v", err)
	}
	return strings.Fields(strings.ReplaceAll(string(data), "\n", " "))
}

// A command typed at the prompt runs, and Ctrl+D or Ctrl+C at the next prompt
// ends the session cleanly: "Goodbye.", exit status nil, and the history kept.
func TestRun_AtATerminal_ACommandThenCtrlDOrCtrlCEndsTheSession(t *testing.T) {
	for name, key := range map[string]string{"ctrl-d": ctrlD, "ctrl-c": ctrlC} {
		t.Run(name, func(t *testing.T) {
			a, tty := ttyFixture(t)
			done, at := startRun(t, a, tty)
			tty.typeKeys(t, "/help\r")
			at = tty.waitFor(t, helpMarker, 1, at)
			tty.waitFor(t, " > ", 1, at) // the prompt again
			tty.typeKeys(t, key)
			if err := finished(t, done); err != nil {
				t.Fatalf("Run() = %v, want nil", err)
			}
			if out := tty.output(); !strings.Contains(out, "Goodbye.") {
				t.Errorf("no Goodbye in the output:\n%s", out)
			}
			if got := readHistory(t, a); len(got) != 1 || got[0] != "/help" {
				t.Errorf("history %q, want [/help]", got)
			}
		})
	}
}

// The history file of an earlier session is what Up recalls, newest first, and
// a recalled line runs when Enter is pressed. (A line equal to the one before
// it is not added again, so the older line is the one recalled here.)
func TestRun_AtATerminal_UpRecallsTheHistoryOfAnEarlierSession(t *testing.T) {
	a, tty := ttyFixture(t)
	if err := a.Workspace.WriteFile(cmdHistoryFile, []byte("/help\n/status\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	done, at := startRun(t, a, tty)
	tty.typeKeys(t, up+up+"\r")
	at = tty.waitFor(t, helpMarker, 1, at) // /help, two back, not /status
	tty.waitFor(t, " > ", 1, at)
	tty.typeKeys(t, ctrlD)
	if err := finished(t, done); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	// The earlier lines are still there, and the recalled one was added.
	if got := strings.Join(readHistory(t, a), " "); got != "/help /status /help" {
		t.Errorf("history %q, want the two earlier lines and the one run now", got)
	}
}

// Tab completes a slash command name from the registered commands, so the
// completer is attached to the editor the REPL uses.
func TestRun_AtATerminal_TabCompletesASlashCommand(t *testing.T) {
	a, tty := ttyFixture(t)
	done, at := startRun(t, a, tty)
	tty.typeKeys(t, "/hel\t\r")
	at = tty.waitFor(t, helpMarker, 1, at)
	tty.waitFor(t, " > ", 1, at)
	tty.typeKeys(t, ctrlD)
	if err := finished(t, done); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if got := readHistory(t, a); len(got) != 1 || got[0] != "/help" {
		t.Errorf("history %q, want [/help]: Tab did not complete /hel", got)
	}
}

// /exit ends the session by itself, and what was typed is kept.
func TestRun_AtATerminal_ExitEndsTheSessionAndKeepsTheHistory(t *testing.T) {
	a, tty := ttyFixture(t)
	done, _ := startRun(t, a, tty)
	tty.typeKeys(t, "/exit\r")
	if err := finished(t, done); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if got := readHistory(t, a); len(got) != 1 || got[0] != "/exit" {
		t.Errorf("history %q, want [/exit]", got)
	}
}
