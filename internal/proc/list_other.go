//go:build !darwin

package proc

// list finds nothing, so only a command's group is stopped.
func list() []process { return nil }
