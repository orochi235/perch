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
	in, err := within(root, target)
	return target, err == nil && !in, err
}

// within reports whether path is root or below it. It asks the volume which
// directories are the same, since one that ignores case has many spellings of
// each. Both paths are absolute, with no links in them.
func within(root, path string) (bool, error) {
	top, err := os.Stat(root)
	if err != nil {
		return false, err
	}
	for {
		info, err := os.Stat(path)
		if err != nil {
			return false, err
		}
		if os.SameFile(top, info) {
			return true, nil
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false, nil
		}
		path = parent
	}
}

func realPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
