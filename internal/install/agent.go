package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CheckAgent refuses an agent path holding what perch never puts there, a
// directory above all: a plist could not be renamed over one, and removing it
// would take whatever it holds. A link is fine, since both act on the link.
//
// It refuses another agent's plist too. The path is named by the label, and a
// volume that ignores case has one file for two labels that launchd tells apart.
// A plist whose label cannot be read is taken for a damaged one of label's own,
// which installing again repairs.
func CheckAgent(path, label string) error {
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
	if is, err := plistValue(path, "Label"); err == nil && is != label {
		return fmt.Errorf("%s is the LaunchAgent of %s, not %s; give this app an app.id that differs in more than case, or uninstall that one first", path, is, label)
	}
	return nil
}

// StageAgent writes a LaunchAgent plist beside path and returns where, for the
// caller to rename into place or remove. It fails when path could not be
// replaced, so whatever depends on the plist can wait until it is known to land.
func StageAgent(path, label, body string) (staged string, err error) {
	if err := CheckAgent(path, label); err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	old, err := os.Lstat(path)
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

// AgentBundle is the app the plist at path starts, or "" when there is no
// plist. The path is the user's to edit and the app is about to be removed, so
// anything but an .app directly inside apps, holding the program where perch
// puts it, is an error. The answer is spelled as apps is.
func AgentBundle(path, apps string) (string, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	// launchd runs Program where there is one, whatever the arguments call it.
	// plutil prints a value of any type, so failing here is there being none, or
	// a file it cannot read, which the arguments then fail on too.
	program, err := plistValue(path, "Program")
	if err != nil {
		program, err = plistValue(path, "ProgramArguments.0")
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	macos := filepath.Dir(program)
	bundle := filepath.Dir(filepath.Dir(macos))
	name, isApp := strings.CutSuffix(filepath.Base(bundle), ".app")
	inApps := isApp && name != "" && filepath.IsAbs(program) &&
		program == filepath.Join(bundle, "Contents", "MacOS", filepath.Base(program))
	if inApps {
		if inApps, err = sameDir(filepath.Dir(bundle), apps); err != nil {
			return "", fmt.Errorf("%s starts %s: %w", path, program, err)
		}
	}
	if !inApps {
		return "", fmt.Errorf("%s starts %s, which is not in an app in %s", path, program, apps)
	}
	return filepath.Join(apps, filepath.Base(bundle)), nil
}

// sameDir reports whether two paths lead to one directory, which a home reached
// through a link, or spelled in another case, has several of.
func sameDir(a, b string) (bool, error) {
	if a == b {
		return true, nil
	}
	first, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	second, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(first, second), nil
}
