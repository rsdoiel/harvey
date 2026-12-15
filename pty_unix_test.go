//go:build linux || darwin

package harvey

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// ttyPair is a pseudo-terminal pair. The slave is what harvey sees as its
// terminal, for input and output; the master is what a person would see and
// type on. Tests that need the REPL's raw-mode path, as at a real terminal,
// use it; the rest of the suite scripts stdin from a file.
type ttyPair struct {
	master, slave *os.File
	mu            sync.Mutex
	seen          strings.Builder
}

// newTTY opens a pty 80 columns wide and collects everything written to it.
func newTTY(t *testing.T) *ttyPair {
	t.Helper()
	mfd, sfd, err := openPtyPair(t)
	if err != nil {
		t.Skipf("cannot open a pty: %v", err)
	}
	if err := unix.IoctlSetWinsize(sfd, unix.TIOCSWINSZ, &unix.Winsize{Row: 24, Col: 80}); err != nil {
		t.Fatal(err)
	}
	p := &ttyPair{master: os.NewFile(uintptr(mfd), "ptmx"), slave: os.NewFile(uintptr(sfd), "pts")}
	t.Cleanup(func() { p.slave.Close(); p.master.Close() })
	go func() {
		b := make([]byte, 4096)
		for {
			n, err := p.master.Read(b)
			p.mu.Lock()
			p.seen.Write(b[:n])
			p.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return p
}

// output is what has been written to the terminal so far.
func (p *ttyPair) output() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.seen.String()
}

// waitFor blocks until the output has at least n copies of s after the first
// from bytes, or fails the test. It returns the position just after the nth
// copy, so the next wait can start there and not see the same text again.
func (p *ttyPair) waitFor(t *testing.T, s string, n int, from int) int {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		out, at := p.output(), from
		for i := 0; i < n; i++ {
			j := strings.Index(out[at:], s)
			if j < 0 {
				at = -1
				break
			}
			at += j + len(s)
		}
		if at >= 0 {
			return at
		}
	}
	t.Fatalf("timed out waiting for %d x %q after byte %d in output %q", n, s, from, p.output())
	return 0
}

// typeKeys sends keys as if typed.
func (p *ttyPair) typeKeys(t *testing.T, keys string) {
	t.Helper()
	if _, err := p.master.WriteString(keys); err != nil {
		t.Fatal(err)
	}
}
