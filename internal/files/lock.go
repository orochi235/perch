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
// file behind, and goes without on a volume that has no locks. unlock may be
// called twice.
func LockDir(ctx context.Context, dir string, waiting func()) (unlock func(), err error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := Lock(ctx, f, waiting); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = f.Close()
		return nil, fmt.Errorf("locking %s: %w", dir, err)
	}
	return func() { _ = f.Close() }, nil
}
