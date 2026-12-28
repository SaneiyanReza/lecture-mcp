package lecture

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

var procLockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func tryFileLock(f *os.File) error {
	var offset syscall.Overlapped
	// LOCKFILE_EXCLUSIVE_LOCK | LOCKFILE_FAIL_IMMEDIATELY; lock one byte from offset zero.
	// Closing the handle releases the OS lock, including process termination.
	result, _, err := procLockFileEx.Call(f.Fd(), 0x2|0x1, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	runtime.KeepAlive(&offset)
	runtime.KeepAlive(f)
	if result == 0 {
		return err
	}
	return nil
}
