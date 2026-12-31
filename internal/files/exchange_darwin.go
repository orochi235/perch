package files

import (
	"os"

	"golang.org/x/sys/unix"
)

// Exchange swaps what two paths name, in one step; a link is swapped itself. On a volume that cannot, the
// error is errors.ErrUnsupported.
func Exchange(a, b string) error {
	if err := unix.RenamexNp(a, b, unix.RENAME_SWAP); err != nil {
		return &os.LinkError{Op: "exchange", Old: a, New: b, Err: err}
	}
	return nil
}

// MoveNew renames old to new in one step that fails, as errors.Is
// os.ErrExist, when anything is at new, a link included. On a volume that cannot,
// the error is errors.ErrUnsupported.
func MoveNew(old, new string) error {
	if err := unix.RenamexNp(old, new, unix.RENAME_EXCL); err != nil {
		return &os.LinkError{Op: "rename", Old: old, New: new, Err: err}
	}
	return nil
}
