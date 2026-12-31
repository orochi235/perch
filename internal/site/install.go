package site

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/orochi235/perch/v2/internal/files"
)

// The moves an install is made of, for a test to come between.
var (
	rename   = os.Rename
	exchange = files.Exchange
)

// strandedError is an install that could not put back what it moved from out,
// which is now in work and nowhere else.
type strandedError struct {
	work string
	err  error
}

func (e *strandedError) Error() string {
	return fmt.Sprintf("%v; what was there is left in %s", e.err, e.work)
}

func (e *strandedError) Unwrap() error { return e.err }

// install moves built to out, and what was at out to built. It refuses to
// displace anything but an earlier build, and judges that by the directory it
// displaced: out may have been filled since Build looked. A strandedError means
// the directory holding built must be kept.
func install(built string, out output) error {
	err := rename(built, out.dir)
	if err == nil {
		return nil
	}
	if _, statErr := os.Lstat(out.dir); statErr != nil {
		return err // nothing is in the way, so the move itself is what fails
	}
	if err := swap(built, out.dir); err != nil {
		return err
	}
	refused := checkDisplaced(built, out.said)
	if refused == nil {
		return nil
	}
	if err := swap(built, out.dir); err != nil {
		return &strandedError{filepath.Dir(built), fmt.Errorf("%w; putting it back: %w", refused, err)}
	}
	// Another build may have replaced this one at out in the meantime.
	if err := checkDisplaced(built, out.said); err != nil {
		return &strandedError{filepath.Dir(built), err}
	}
	return refused
}

// checkDisplaced is checkReplaceable for what was at the output called said, now at dir. Deleting
// a link takes nothing it leads to, and a relative one leads elsewhere now.
func checkDisplaced(dir, said string) error {
	if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	return checkHolds(dir, said)
}

// swap exchanges built and out, in one step where the system and the volume
// can, so out always names a whole site. Where they cannot, out is absent for
// the moment between two renames.
func swap(built, out string) error {
	err := exchange(built, out)
	if !errors.Is(err, errors.ErrUnsupported) {
		return err
	}
	aside := built + ".old"
	if err := rename(out, aside); err != nil {
		return err
	}
	if err := rename(built, out); err != nil {
		if restoreErr := rename(aside, out); restoreErr != nil {
			return &strandedError{filepath.Dir(built), fmt.Errorf("%w; putting back the old one: %w", err, restoreErr)}
		}
		return err
	}
	if err := rename(aside, built); err != nil {
		return &strandedError{filepath.Dir(built), err}
	}
	return nil
}
