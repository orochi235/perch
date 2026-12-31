package files

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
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

// AsideSuffix is added to next's name for what Replace sets aside beside it on a
// volume that cannot exchange, with a number after it from the second round on.
const AsideSuffix = ".last"

// AsideOf is the name next had for a name that Replace set something aside
// under, and the round it was. round is 0 for any other name.
func AsideOf(name string) (next string, round int) {
	i := strings.LastIndex(name, AsideSuffix)
	if i < 0 {
		return "", 0
	}
	next, number := name[:i], name[i+len(AsideSuffix):]
	if number == "" {
		return next, 1
	}
	if round, err := strconv.Atoi(number); err == nil && round > 1 && strconv.Itoa(round) == number {
		return next, round
	}
	return "", 0
}

// replaceInTwo is Replace for a volume that cannot exchange: path is missing
// for the moment between two renames. Someone else may put a directory there in
// that moment, and then what was set aside is spent and this goes round again.
// Each round is another replacement done, so they end. What the earlier rounds
// set aside stays beside next.
func replaceInTwo(next, path string) (old string, err error) {
	for round := 1; ; round++ {
		last := next + AsideSuffix
		if round > 1 {
			last += strconv.Itoa(round)
		}
		moved := os.Rename(path, last)
		if moved != nil && !errors.Is(moved, fs.ErrNotExist) {
			return "", moved
		}
		err := os.Rename(next, path)
		if err == nil {
			if moved != nil {
				return "", nil
			}
			return last, nil
		}
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if moved != nil {
			return "", err
		}
		if back := os.Rename(last, path); back != nil {
			// With something at path, someone else got there first.
			if _, gone := os.Lstat(path); gone != nil {
				return last, errors.Join(err, back)
			}
		}
		return "", err
	}
}
