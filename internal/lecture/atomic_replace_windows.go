package lecture

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows readers or indexed file handles can temporarily prevent replacement.
// Retrying the same same-directory rename preserves either the old complete
// contents or the new complete contents; never unlink the destination first.
func replacePrivateFile(source, target string) error {
	deadline := time.Now().Add(2 * time.Second)
	delay := 2 * time.Millisecond
	for {
		err := os.Rename(source, target)
		if err == nil {
			return nil
		}
		// ERROR_ACCESS_DENIED, ERROR_SHARING_VIOLATION, ERROR_LOCK_VIOLATION.
		if !errors.Is(err, syscall.Errno(5)) && !errors.Is(err, syscall.Errno(32)) && !errors.Is(err, syscall.Errno(33)) {
			return err
		}
		if time.Now().After(deadline) {
			return err
		}
		time.Sleep(delay)
		if delay < 32*time.Millisecond {
			delay *= 2
		}
	}
}
