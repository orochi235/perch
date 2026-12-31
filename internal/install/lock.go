package install

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/orochi235/perch/v2/internal/files"
)

// Lock keeps the user's other installs and uninstalls out until unlock is
// called: they share ~/Applications, and one label's reloads must not overlap.
// It calls waiting first if one is under way, and gives up with ctx's cause when
// ctx is canceled. It locks agents, the LaunchAgents directory every install
// writes to, which leaves no lock file, and goes without on a volume that has no
// locks.
func Lock(ctx context.Context, agents string, waiting func()) (unlock func(), err error) {
	if err := os.MkdirAll(agents, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Open(agents)
	if err != nil {
		return nil, err
	}
	// Nothing interrupts a lock being waited for, so a goroutine waits, and one
	// that is given up on closes f once it has it.
	held, locked := make(chan struct{}, 1), make(chan error)
	go func() {
		err := files.Lock(f, func() { held <- struct{}{} })
		select {
		case locked <- err:
		case <-ctx.Done():
			_ = f.Close()
		}
	}()
	for {
		select {
		case <-held:
			waiting()
		case err := <-locked:
			if err != nil && !errors.Is(err, errors.ErrUnsupported) {
				_ = f.Close()
				return nil, fmt.Errorf("locking %s: %w", agents, err)
			}
			return func() { _ = f.Close() }, nil
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
	}
}
