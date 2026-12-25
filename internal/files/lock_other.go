//go:build !darwin

package files

import (
	"errors"
	"os"
)

// Lock is for macOS only.
func Lock(*os.File, func()) error { return errors.ErrUnsupported }
