//go:build unix

// See LICENSE file in this repo for license details.

package paths

import (
	"os"

	"golang.org/x/sys/unix"
)

func terminalColumns(out *os.File) (int, bool) {
	size, err := unix.IoctlGetWinsize(int(out.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0, false
	}
	return int(size.Col), true
}
