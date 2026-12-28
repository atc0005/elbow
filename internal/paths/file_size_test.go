// SPDX-License-Identifier: Apache-2.0

package paths_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/atc0005/elbow/internal/config"
	"github.com/atc0005/elbow/internal/paths"
)

// Exercise the merged TOML configuration and both directory traversal paths.
func TestFileSizeFilters(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]int{
		"empty.jpg": 0, "blank.jpg": 9999, "normal.jpg": 10000, "larger.jpg": 10001,
		"other.png": 9999, "nested/another.jpg": 9999,
	} {
		if err := os.WriteFile(filepath.Join(root, name), make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name, config string
		recurse      bool
		want         []string
		invalid      bool
	}{
		{"no bounds", "", false, []string{"blank.jpg", "empty.jpg", "larger.jpg", "normal.jpg"}, false},
		{"max", "max_file_size=9999", false, []string{"blank.jpg", "empty.jpg"}, false},
		{"max zero", "max_file_size=0", false, []string{"empty.jpg"}, false},
		{"min", "min_file_size=10000", true, []string{"larger.jpg", "normal.jpg"}, false},
		{"range", "min_file_size=9999\nmax_file_size=10000", true, []string{"blank.jpg", "nested/another.jpg", "normal.jpg"}, false},
		{"exact", "min_file_size=9999\nmax_file_size=9999", false, []string{"blank.jpg"}, false},
		{"none large enough", "min_file_size=4294967296", true, nil, false},
		{"fewer than keep", "max_file_size=0\nfiles_to_keep=2", false, nil, false},
		{"equal to keep", "max_file_size=0\nfiles_to_keep=1", false, nil, false},
		{"negative min", "min_file_size=-1", false, nil, true},
		{"negative max", "max_file_size=-1", false, nil, true},
		{"reversed", "min_file_size=2\nmax_file_size=1", false, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := config.NewDefaultConfig()
			c.Paths = []string{root}
			c.FileExtensions = []string{"jpg"}
			c.RecursiveSearch = &tc.recurse
			c.GetLogger()
			var fromFile config.Config
			if err := fromFile.LoadConfigFile(strings.NewReader("[filehandling]\n" + tc.config)); err != nil {
				t.Fatal(err)
			}
			if err := config.MergeConfig(&c, fromFile); err != nil {
				t.Fatal(err)
			}
			err := c.Validate()
			if tc.invalid {
				if err == nil {
					t.Fatal("expected invalid size bounds to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			files, err := paths.ProcessPath(&c, root)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, file := range files.FilesToPrune(&c) {
				path, err := filepath.Rel(root, file.Path)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, filepath.ToSlash(path))
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("files to prune = %v, want %v", got, tc.want)
			}
		})
	}
}
