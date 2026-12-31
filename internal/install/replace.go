package install

import (
	"fmt"

	"github.com/orochi235/perch/v2/internal/files"
)

// replaceOurs puts next at path as files.Replace does, and puts what was there
// back when check refuses it. A check of path beforehand is not enough: Finder
// and other tools take no lock of perch's, and what they put there last is what
// comes out.
//
// spare is what is of no more use, for the caller to delete: what was replaced,
// or next with an error. It is empty when nothing is left over. only, which
// comes with an error that names it, is what was at path and could not be put
// back, and is not to be deleted. keep has moved it where no sweep looks.
func replaceOurs(next, path string, check func(at string) error, keep func(only string) string) (spare, only string, err error) {
	old, err := files.Replace(next, path, exchange)
	if err != nil {
		if old != "" {
			old = keep(old)
			err = fmt.Errorf("%w; what was there is now at %s", err, old)
		}
		return next, old, err
	}
	if old == "" {
		return "", "", nil
	}
	if err := check(old); err != nil {
		mine, back := files.Replace(old, path, exchange)
		if back != nil {
			old = keep(old)
			return mine, old, fmt.Errorf("%w; what was there is now at %s: %w", err, old, back)
		}
		return mine, "", err
	}
	return old, "", nil
}
