package files

import (
	"errors"
	"io/fs"
	"os"
)

// Place renames old to new, and replaces nothing. With anything at new, a link
// included, it leaves both as they are, and unless old is a directory the error
// is os.ErrExist to errors.Is. On a volume with neither MoveNew nor hard links,
// something created at new between the look there and the rename is still replaced.
func Place(old, new string) error {
	info, err := os.Lstat(old)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return os.Rename(old, new) // which refuses a file, a link or a directory with anything in it
	}
	if err := moveNew(old, new); !errors.Is(err, errors.ErrUnsupported) {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		// Linking to a link can link to what it leads to, so this makes another.
		target, err := os.Readlink(old)
		if err != nil {
			return err
		}
		err = os.Symlink(target, new)
		if err == nil {
			return os.Remove(old)
		}
		return err
	}
	if err := link(old, new); err == nil {
		return os.Remove(old)
	} else if errors.Is(err, fs.ErrExist) {
		return err
	}
	if _, err := os.Lstat(new); err == nil {
		return &os.LinkError{Op: "rename", Old: old, New: new, Err: fs.ErrExist}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(old, new)
}

// What a volume may not have, for a test to take away.
var (
	moveNew = MoveNew
	link    = os.Link
)
