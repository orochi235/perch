package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Outside reports whether links lead path out of root, and to where. A path that
// is not there yet is inside: it will be made where it says. A link to nothing
// is an error, on the way to path or at it.
func Outside(root, path string) (target string, outside bool, err error) {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return "", false, checkAbsent(path)
	}
	if root, err = realPath(root); err != nil {
		return "", false, err
	}
	if target, err = realPath(path); err != nil {
		return "", false, err
	}
	rel, err := filepath.Rel(root, target)
	return target, err != nil || !filepath.IsLocal(rel), nil
}

func realPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
