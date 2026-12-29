//go:build !unix && !windows

// See LICENSE file in this repo for license details.

package paths

import "os"

func terminalColumns(_ *os.File) (int, bool) {
	return 0, false
}
