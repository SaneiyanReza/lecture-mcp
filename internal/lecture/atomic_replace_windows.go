package lecture

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows readers or indexed file handles can temporarily prevent replacement,
// and replacement can temporarily prevent a reader from opening the file.
// Retry bounded sharing/lock failures without unlinking or truncating evidence.
func retryPrivateIO(operation func() error) error {
	deadline := time.Now().Add(2 * time.Second)
	delay := 2 * time.Millisecond
	for {
		err := operation()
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

func replacePrivateFile(source, target string) error {
	return retryPrivateIO(func() error { return os.Rename(source, target) })
}

func readPrivateFile(path string) ([]byte, error) {
	var data []byte
	err := retryPrivateIO(func() error {
		var err error
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}
