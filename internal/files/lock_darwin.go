package files

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"
)

// lockPoll is how often a waiting lock asks again.
const lockPoll = 100 * time.Millisecond

// Lock takes the exclusive advisory lock on f, held until f is closed or the
// process ends. When another holds it, Lock calls waiting and then waits, until
// ctx is canceled, and the cause is then the error, even if the lock came free at
// the same moment: the caller closes f either way. It asks again and again
// because nothing ends a flock that blocks. On a volume without locks, the error
// is errors.ErrUnsupported.
func Lock(ctx context.Context, f *os.File, waiting func()) error {
	err := flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		waiting()
		again := time.NewTicker(lockPoll)
		defer again.Stop()
		for errors.Is(err, syscall.EWOULDBLOCK) {
			select {
			case <-ctx.Done():
				return context.Cause(ctx)
			case <-again.C:
				err = flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
			}
		}
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return unsupported(err)
}

// TryLock is Lock without the wait: held is false when another has the lock.
func TryLock(f *os.File) (held bool, err error) {
	err = flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, unsupported(err)
}

// unsupported makes the error of a network volume with no lock service say so.
func unsupported(err error) error {
	if errors.Is(err, syscall.ENOLCK) {
		return errors.ErrUnsupported
	}
	return err
}

func flock(f *os.File, how int) error {
	for {
		if err := syscall.Flock(int(f.Fd()), how); !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
