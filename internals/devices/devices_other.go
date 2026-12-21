//go:build !linux && !windows

package devices

import (
	"fmt"
	"runtime"
)

func ListDisk() error {
	return fmt.Errorf("disk listing is not supported on %s", runtime.GOOS)
}
