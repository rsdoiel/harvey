//go:build unix

package harvey

import (
	"strings"
	"syscall"
	"testing"
)

func TestCtrlCEndsAQuestion(t *testing.T) {
	asked := hang(t)
	workspace(t, "model: tiny\n")
	go func() { <-asked; syscall.Kill(syscall.Getpid(), syscall.SIGINT) }()
	if r := shell("hello\n"); r.code != 75 || !strings.Contains(r.errw, "interrupted") {
		t.Errorf("%+v", r)
	}
}
