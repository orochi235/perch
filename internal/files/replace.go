package files

import (
	"errors"
	"io/fs"
	"os"
)

// Replace puts next at path in one step, so that path is never missing, whenever
// this is killed and whoever else is replacing it. A link at path is replaced
// itself. Both are on one volume. exchange is Exchange, or a test's stand-in.
//
// old is where what was at path is now, beside next, for the caller to delete;
// it is empty when nothing was there. With an error, path is as it was and old
// is empty, unless what was there could not be put back: then old is that, the
// only copy.
func Replace(next, path string, exchange func(a, b string) error) (old string, err error) {
	err = exchange(next, path)
	if errors.Is(err, fs.ErrNotExist) {
		if err = os.Rename(next, path); err == nil {
			return "", nil
		}
		if errors.Is(err, fs.ErrExist) {
			err = exchange(next, path) // someone else made it meanwhile
		}
	}
	if errors.Is(err, errors.ErrUnsupported) {
		return replaceInTwo(next, path)
	}
	if err != nil {
		return "", err
	}
	return next, nil
}

// replaceInTwo is Replace for a volume that cannot exchange: path is missing
// for the moment between two renames.
func replaceInTwo(next, path string) (old string, err error) {
	last := next + ".last"
	moved := os.Rename(path, last)
	if moved != nil && !errors.Is(moved, fs.ErrNotExist) {
		return "", moved
	}
	err = os.Rename(next, path)
	if moved != nil {
		return "", err
	}
	if err != nil {
		if back := os.Rename(last, path); back != nil {
			return last, errors.Join(err, back)
		}
		return "", err
	}
	return last, nil
}
