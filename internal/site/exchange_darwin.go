package site

import (
	"os"

	"golang.org/x/sys/unix"
)

// exchangeAtomically swaps what two paths name. On a volume that cannot, the
// error is errors.ErrUnsupported.
func exchangeAtomically(a, b string) error {
	if err := unix.RenamexNp(a, b, unix.RENAME_SWAP); err != nil {
		return &os.LinkError{Op: "exchange", Old: a, New: b, Err: err}
	}
	return nil
}
