//go:build !darwin

package files

import "errors"

// Exchange is for macOS only.
func Exchange(_, _ string) error { return errors.ErrUnsupported }
