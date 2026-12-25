package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// CheckAgent refuses an agent path holding what perch never puts there, a
// directory above all: a plist could not be renamed over one, and removing it
// would take whatever it holds. A link is fine, since both act on the link.
func CheckAgent(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if t := info.Mode().Type(); t != 0 && t != fs.ModeSymlink {
		kind := "a special file"
		if info.IsDir() {
			kind = "a directory"
		}
		return fmt.Errorf("%s is %s, not a LaunchAgent plist; move it out of the way first", path, kind)
	}
	return nil
}

// StageAgent writes a LaunchAgent plist beside path and returns where, for the
// caller to rename into place or remove. It fails when path could not be
// replaced, so whatever depends on the plist can wait until it is known to land.
func StageAgent(path, body string) (staged string, err error) {
	if err := CheckAgent(path); err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// A locked file refuses the rename as it refuses every change, and setting
	// the mode it already has asks without making one.
	if old, err := os.Lstat(path); err == nil && old.Mode().IsRegular() {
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
