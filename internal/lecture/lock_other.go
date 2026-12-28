//go:build !unix && !windows

package lecture

import (
	"fmt"
	"os"
)

func tryFileLock(_ *os.File) error {
	return fmt.Errorf("file lock unsupported on this operating system")
}
