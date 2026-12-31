package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Outside reports whether links lead path out of root, and to where. A path that
// is not there yet is where the closest directory above it is, since it will be
// made there. A link to nothing is an error, on the way to path or at it.
func Outside(root, path string) (target string, outside bool, err error) {
	at, rest, err := nearest(path)
	if err != nil {
		return "", false, err
	}
	if root, err = realPath(root); err != nil {
		if rest != "" && errors.Is(err, fs.ErrNotExist) {
			return "", false, nil // at is above a root yet to be made
		}
		return "", false, err
	}
	if at, err = realPath(at); err != nil {
		return "", false, err
	}
	in, err := within(root, at)
	return filepath.Join(at, rest), err == nil && !in, err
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

// Resolve is the path of what an absolute path leads to, with no links in it.
// Links are followed before each "..", as the system does. What is not there yet
// is where it would be made; a link to nothing is an error, and so is a step
// past anything but a directory.
func Resolve(path string) (string, error) {
	at := "/"
	for _, name := range strings.Split(path, "/") {
		// By name these lead on from anything; the system takes them only in a
		// directory, and looks up every other name in one itself.
		if name == "" || name == "." || name == ".." {
			if info, err := os.Stat(at); err == nil && !info.IsDir() {
				return "", &fs.PathError{Op: "resolve", Path: at, Err: syscall.ENOTDIR}
			}
		}
		next := filepath.Join(at, name) // at has no links, so its parent by name is its parent
		real, err := filepath.EvalSymlinks(next)
		switch {
		case err == nil:
			at = real
		case !errors.Is(err, fs.ErrNotExist):
			return "", err
		default:
			if err := checkAbsent(next); err != nil {
				return "", err
			}
			at = next
		}
	}
	return at, nil
}
