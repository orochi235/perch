package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
)

// LockAgents keeps other installs and uninstalls of this user out until unlock
// is called. An app, its plist and what launchd has loaded are one thing, which
// two checkouts of a project can share, so whatever changes them holds this from
// its first look to its last change. dir is ~/Library/LaunchAgents, made if it is
// not there. A project's own lock is always taken before it.
func LockAgents(ctx context.Context, dir string, waiting func()) (unlock func(), err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return files.LockDir(ctx, dir, waiting)
}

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
	return files.Stage(dir, ".perch-agent-", []byte(body))
}

// AgentBundle is the app the plist at path starts, or "" when there is no
// plist. The path is the user's to edit and the app is about to be removed, so
// anything but an .app directly inside apps, holding the program where perch
// puts it, is an error. One that may pass, a plist that cannot be opened, is an
// *fs.PathError.
func AgentBundle(path, apps string) (string, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	_ = f.Close()
	program, err := plistValue(path, "ProgramArguments.0")
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	macos := filepath.Dir(program)
	bundle := filepath.Dir(filepath.Dir(macos))
	name, isApp := strings.CutSuffix(filepath.Base(bundle), ".app")
	if !isApp || name == "" || filepath.Dir(bundle) != apps ||
		program != filepath.Join(bundle, "Contents", "MacOS", filepath.Base(program)) {
		return "", fmt.Errorf("%s starts %s, which is not in an app in %s", path, program, apps)
	}
	return bundle, nil
}
