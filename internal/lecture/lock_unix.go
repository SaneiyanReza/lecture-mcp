//go:build unix

package lecture

import (
	"os"
	"syscall"
)

func tryFileLock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
