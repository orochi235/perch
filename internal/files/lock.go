package files

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// LockDir keeps others who lock dir out until unlock is called. When another
// has it, LockDir calls waiting and then waits, until ctx is canceled, and the
// cause is then the error. It locks the directory itself, which leaves no lock
// file behind, and goes without on a volume that has no locks: locked is then
// false, and others may be at work in dir. unlock may be called twice.
func LockDir(ctx context.Context, dir string, waiting func()) (unlock func(), locked bool, err error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, false, err
	}
	err = Lock(ctx, f, waiting)
	if err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = f.Close()
		return nil, false, fmt.Errorf("locking %s: %w", dir, err)
	}
	return func() { _ = f.Close() }, err == nil, nil
}
