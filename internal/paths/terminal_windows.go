// See LICENSE file in this repo for license details.

package paths

import (
	"os"

	"golang.org/x/sys/windows"
)

func terminalColumns(out *os.File) (int, bool) {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(out.Fd()), &info); err != nil {
		return 0, false
	}
	return int(info.Window.Right) - int(info.Window.Left) + 1, true
}
