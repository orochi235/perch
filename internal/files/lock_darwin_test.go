package files

import (
	"context"
	"errors"
	"testing"
)

// A stop and the lock coming free can land together. The stop wins, and the lock
// is not kept from whoever is next.
func TestACanceledLockIsNotTaken(t *testing.T) {
	dir := t.TempDir()
	why := errors.New("stopped")
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(why)
	if _, _, err := LockDir(ctx, dir, func() {}); !errors.Is(err, why) {
		t.Errorf("LockDir = %v, want the cause of the stop", err)
	}
	unlock, _, err := LockDir(t.Context(), dir, func() { t.Error("the canceled lock is still held") })
	if err != nil {
		t.Fatal(err)
	}
	unlock()
}
