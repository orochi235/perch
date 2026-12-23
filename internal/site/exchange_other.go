//go:build !darwin

package site

import "errors"

func exchangeAtomically(_, _ string) error { return errors.ErrUnsupported }
