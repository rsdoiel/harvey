//go:build linux

package harvey

import (
	"strconv"
	"testing"

	"golang.org/x/sys/unix"
)

// openPtyPair opens a pty and returns the master and slave descriptors. It is
// termlib's helper of the same name (termlib/pty_linux_test.go).
func openPtyPair(t *testing.T) (master, slave int, err error) {
	t.Helper()
	master, err = unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return 0, 0, err
	}
	if err = unix.IoctlSetPointerInt(master, unix.TIOCSPTLCK, 0); err != nil {
		return 0, 0, err
	}
	n, err := unix.IoctlGetInt(master, unix.TIOCGPTN)
	if err != nil {
		return 0, 0, err
	}
	slave, err = unix.Open("/dev/pts/"+strconv.Itoa(n), unix.O_RDWR|unix.O_NOCTTY, 0)
	return master, slave, err
}
