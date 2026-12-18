// Package files lists the directories a project is read from.
package files

import (
	"errors"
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
		if _, linkErr := os.Lstat(dir); linkErr == nil {
			return nil, err
		}
		return nil, nil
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
