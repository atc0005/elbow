// See LICENSE file in this repo for license details.

package paths

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atc0005/elbow/internal/config"
	"github.com/atc0005/elbow/internal/matches"
)

func TestRemovalProgress(t *testing.T) {
	for _, ignoreErrors := range []bool{false, true} {
		name := "stop on error"
		if ignoreErrors {
			name = "continue on error"
		}
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			c := config.NewDefaultConfig()
			c.GetLogger().SetOutput(&output)
			*c.Remove = true
			*c.IgnoreErrors = ignoreErrors

			// Simulate a file disappearing between matching and removal.
			dir := t.TempDir()
			path := filepath.Join(dir, "match")
			if err := os.WriteFile(path, nil, 0600); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			files := matches.FileMatches{
				{FileInfo: info, Path: filepath.Join(dir, "missing")},
				{FileInfo: info, Path: path},
			}

			bar := &removalProgress{out: &output, total: len(files)}
			bar.update(0, false)
			results := removeFiles(files, &c, bar)
			got := output.String()
			if !strings.HasPrefix(got, "\rRemoval attempts [--------------------] 0/2\rRemoval attempts [##########----------] 1/2\n") ||
				!strings.Contains(got, "Error encountered while removing file") {
				t.Errorf("expected progress on its own line before the error, got %q", got)
			}
			if len(results.FailedRemovals) != 1 {
				t.Errorf("expected one failed removal, got %d", len(results.FailedRemovals))
			}
			if ignoreErrors {
				if len(results.SuccessfulRemovals) != 1 || !strings.HasSuffix(got, "\rRemoval attempts [####################] 2/2\n") {
					t.Errorf("expected removal to resume and finish, got %q", got)
				}
			} else if len(results.SuccessfulRemovals) != 0 || strings.Contains(got, "2/2") {
				t.Errorf("expected progress to stop at the failed attempt, got %q", got)
			}
		})
	}
}

func TestRemovalProgressRedraws(t *testing.T) {
	var output bytes.Buffer
	bar := &removalProgress{out: &output, total: 1000}
	for i := 0; i <= bar.total; i++ {
		bar.update(i, false)
	}
	if got := strings.Count(output.String(), "\r"); got != progressWidth+1 {
		t.Errorf("expected one update per bar segment plus the initial display, got %d", got)
	}
	if !strings.HasSuffix(output.String(), "1000/1000\n") {
		t.Error("expected the final count and a newline")
	}
}

func TestRemovalProgressRedirected(t *testing.T) {
	t.Setenv("TERM", "xterm")
	c := config.NewDefaultConfig()
	*c.Progress = true
	out, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	c.GetLogger().SetOutput(out)
	if bar := newRemovalProgress(&c, 2); bar != nil {
		t.Error("unexpected progress bar for redirected output")
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestProgressDoesNotEnableRemoval(t *testing.T) {
	c := config.NewDefaultConfig()
	*c.Progress = true
	var output bytes.Buffer
	c.GetLogger().SetOutput(&output)

	path := filepath.Join(t.TempDir(), "match")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	files := matches.FileMatches{{FileInfo: info, Path: path}}
	if _, err := CleanPath(files, &c); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected file to be preserved during dry run: %v", err)
	}
	if strings.Contains(output.String(), "Removal attempts") {
		t.Error("unexpected progress bar during dry run")
	}
}

func TestRemovalProgressWriteError(t *testing.T) {
	out, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}

	bar := &removalProgress{out: out, total: 2}
	bar.update(1, false)
	if bar.out != nil {
		t.Error("expected a write failure to disable further updates")
	}
	bar.update(2, false)
}
