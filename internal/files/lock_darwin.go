package files

import (
	"errors"
	"os"
	"syscall"
)

// Lock takes the exclusive advisory lock on f, held until f is closed or the
// process ends. When another holds it, Lock calls waiting and then waits. On a
// volume without locks, the error is errors.ErrUnsupported.
func Lock(f *os.File, waiting func()) error {
	err := flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		waiting()
		err = flock(f, syscall.LOCK_EX)
	}
	if errors.Is(err, syscall.ENOLCK) { // a network volume with no lock service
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
