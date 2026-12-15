//go:build darwin

package harvey

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

// openPtyPair opens a pty and returns the master and slave descriptors. macOS
// grants and unlocks the slave with ioctls and returns its name in a 128 byte
// buffer. It is termlib's helper of the same name (termlib/pty_darwin_test.go).
func openPtyPair(t *testing.T) (master, slave int, err error) {
	t.Helper()
	master, err = unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return 0, 0, err
	}
	if err = unix.IoctlSetInt(master, unix.TIOCPTYGRANT, 0); err != nil {
		return 0, 0, err
	}
	if err = unix.IoctlSetInt(master, unix.TIOCPTYUNLK, 0); err != nil {
		return 0, 0, err
	}
	var name [128]byte
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(master), uintptr(unix.TIOCPTYGNAME), uintptr(unsafe.Pointer(&name[0]))); errno != 0 {
		return 0, 0, errno
	}
	n := 0
	for n < len(name) && name[n] != 0 {
		n++
	}
	slave, err = unix.Open(string(name[:n]), unix.O_RDWR|unix.O_NOCTTY, 0)
	return master, slave, err
}
