//go:build !windows

package escritorio

import (
	"os"

	"golang.org/x/sys/unix"
)

func bloquear(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}
