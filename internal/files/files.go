// Package files lists the directories a project is read from.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// WithExt is every entry of dir whose name ends in ext, sorted. A directory
// that is not there has none; one that cannot be read, a broken link included,
// is an error. It is not filepath.Glob, which reads brackets in dir itself as a
// pattern and reports an unreadable directory as an empty one.
func WithExt(dir, ext string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, checkAbsent(dir)
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ext) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out, nil
}

// checkAbsent says whether a path reported as not there is really absent, or
// only behind a broken link: its own, or one to a directory above it. A broken
// link is an error naming it.
func checkAbsent(path string) error {
	for {
		_, err := os.Lstat(path)
		if err == nil {
			break
		}
		parent := filepath.Dir(path)
		if !errors.Is(err, fs.ErrNotExist) || parent == path {
			return err
		}
		path = parent
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("broken link: %w", err)
	}
	return nil
}
