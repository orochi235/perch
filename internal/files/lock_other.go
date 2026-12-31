//go:build !darwin

package files

import (
	"context"
	"errors"
	"os"
)

// Lock is for macOS only.
func Lock(context.Context, *os.File, func()) error { return errors.ErrUnsupported }
