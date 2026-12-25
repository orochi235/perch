package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// StageAgent writes a LaunchAgent plist beside path and returns where, for the
// caller to rename into place or remove. It fails when path could not be
// replaced, so whatever depends on the plist can wait until it is known to land.
func StageAgent(path, body string) (staged string, err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	old, err := os.Lstat(path)
	if err == nil && old.IsDir() {
		return "", fmt.Errorf("cannot replace %s: it is a directory", path)
	}
	// A locked file refuses the rename as it refuses every change, and setting
	// the mode it already has asks without making one.
	if err == nil && old.Mode().IsRegular() {
		if err := os.Chmod(path, old.Mode()); err != nil {
			return "", fmt.Errorf("cannot replace %s: %w", path, err)
		}
	}
	// No .plist on the name: launchd loads every one in the directory at login.
	f, err := os.CreateTemp(dir, ".perch-agent-")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(body)
	if err := errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		return "", errors.Join(err, os.Remove(f.Name()))
	}
	return f.Name(), nil
}
