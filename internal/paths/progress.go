// See LICENSE file in this repo for license details.

package paths

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/atc0005/elbow/internal/config"
	"github.com/atc0005/elbow/internal/logging"
	"github.com/sirupsen/logrus"
)

type removalProgress struct {
	out    io.Writer
	total  int
	filled int
}

const progressWidth = 20

// Only draw on the selected text console. Debug and trace already log every
// removal and would interleave those messages with an in-place progress bar.
func newRemovalProgress(c *config.Config, total int) *removalProgress {
	if !c.GetProgress() || total == 0 || c.GetLogFormat() != logging.LogFormatText ||
		c.GetLogFilePath() != "" || c.GetLogger().IsLevelEnabled(logrus.DebugLevel) {
		return nil
	}

	out, ok := c.GetLogger().Out.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return nil
	}

	columns, ok := terminalColumns(out)
	if !ok {
		return nil
	}

	p := &removalProgress{out: out, total: total}
	// Leave room for the longest count so the bar won't wrap. Some
	// terminals report zero columns when their size is unknown.
	if columns > 0 && len(p.line(total, progressWidth)) >= columns {
		return nil
	}
	p.update(0, false)
	return p
}

func (p *removalProgress) line(attempted, filled int) string {
	return fmt.Sprintf("Removal attempts [%s%s] %d/%d",
		strings.Repeat("#", filled), strings.Repeat("-", progressWidth-filled), attempted, p.total)
}

func (p *removalProgress) update(attempted int, failed bool) {
	if p == nil || p.out == nil {
		return
	}

	// Redraw only when the bar advances, but always finish the line before
	// an error message, including when the first failure stops removal.
	filled := attempted * progressWidth / p.total
	if attempted > 0 && !failed && filled == p.filled {
		return
	}
	p.filled = filled
	line := "\r" + p.line(attempted, filled)
	if failed || attempted == p.total {
		line += "\n"
	}

	if _, err := io.WriteString(p.out, line); err != nil {
		// A display error must not interrupt file processing.
		p.out = nil
	}
}
