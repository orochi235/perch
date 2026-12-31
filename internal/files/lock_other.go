//go:build !darwin

package files

import (
	"context"
	"errors"
	"os"
)

// lock is for macOS only.
func lock(context.Context, *os.File, func()) error { return errors.ErrUnsupported }
