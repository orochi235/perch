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

// File is a file held in memory: its name, without a directory, and all of it.
type File struct {
	Name string
	Body []byte
}

// WithExt is every file in dir whose name ends in ext, sorted. A link counts as
// what it is to; one to nothing is listed, so that reading it says so. One that is
// neither a file nor a directory is an error, since whoever reads the list would
// open it. A dir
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
		if !strings.HasSuffix(e.Name(), ext) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() {
			if info.IsDir() {
				continue
			}
			return nil, fmt.Errorf("%s is not a regular file, and reading a pipe or a device could wait forever", path)
		}
		out = append(out, path)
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
