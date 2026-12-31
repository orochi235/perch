package site

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/orochi235/perch/v2/internal/files"
)

// The moves an install is made of, for a test to come between.
var (
	rename   = files.Place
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

// install moves built to out, and what was at out into the directory holding
// built. It refuses to displace anything but an earlier build, and judges that by
// the directory it displaced: out may have been filled since Build looked. A
// strandedError means the directory holding built must be kept. Another install
// beside it waits, or it could take out while this one is still judging what was
// there, and be undone with it.
func install(built string, out output) error {
	unlock, err := lockDir(filepath.Dir(out.dir))
	if err != nil {
		return err
	}
	defer unlock()
	err = rename(built, out.dir)
	if err == nil {
		return nil
	}
	if _, statErr := os.Lstat(out.dir); statErr != nil {
		return err // nothing is in the way, so the move itself is what fails
	}
	displaced, err := swap(built, out.dir)
	if err != nil {
		return err
	}
	refused := checkDisplaced(displaced, out.said)
	if refused == nil {
		return nil
	}
	back, err := swap(displaced, out.dir)
	if err != nil {
		return &strandedError{filepath.Dir(built), fmt.Errorf("%w; putting it back: %w", refused, err)}
	}
	// Something that takes no lock may have replaced this build in the meantime.
	if err := checkDisplaced(back, out.said); err != nil {
		return &strandedError{filepath.Dir(built), err}
	}
	return refused
}

// lockDir keeps other installs in dir out until unlock is called. The lock is on
// the directory itself, so it leaves no file, and a volume without locks goes
// without.
func lockDir(dir string) (unlock func(), err error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := files.Lock(context.Background(), f, func() {}); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = f.Close()
		return nil, fmt.Errorf("locking %s: %w", dir, err)
	}
	return func() { _ = f.Close() }, nil
}

// checkDisplaced is checkReplaceable for what was at the output called said, now at dir. Deleting
// a link takes nothing it leads to, and a relative one leads elsewhere now.
func checkDisplaced(dir, said string) error {
	if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	return checkHolds(dir, said)
}

// swap puts built at out, and returns where that left what was there. It is one
// step where the system and the volume can, so out always names a whole site.
// Where they cannot, out is absent for the moment between two renames, and what
// something else puts there then is kept. Nothing follows the move to out, so an
// error means built is not there.
func swap(built, out string) (displaced string, err error) {
	if err := exchange(built, out); !errors.Is(err, errors.ErrUnsupported) {
		return built, err
	}
	aside := built + ".old"
	if err := rename(out, aside); err != nil {
		return "", err
	}
	if err := rename(built, out); err != nil {
		if restoreErr := rename(aside, out); restoreErr != nil {
			return "", &strandedError{filepath.Dir(built), fmt.Errorf("%w; putting back the old one: %w", err, restoreErr)}
		}
		return "", err
	}
	return aside, nil
}
