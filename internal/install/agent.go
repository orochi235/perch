package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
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

// exchange is files.Exchange, for a test to take away.
var exchange = files.Exchange

// StagedAgent is a LaunchAgent plist written but not yet in place.
type StagedAgent struct {
	path, label string
	staged      string // the new plist, or "" once it is published
	old         string // the plist it replaced, or "" where there is none to keep
	published   bool
}

// StageAgent writes label's plist beside path, for Publish to put there. The
// caller ends with Discard.
func StageAgent(path, label, body string) (*StagedAgent, error) {
	if err := CheckAgent(path, label); err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// No .plist on the name: launchd loads every one in the directory at login.
	f, err := os.CreateTemp(dir, ".perch-agent-")
	if err != nil {
		return nil, err
	}
	_, err = f.WriteString(body)
	if err := errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		return nil, errors.Join(err, os.Remove(f.Name()))
	}
	return &StagedAgent{path: path, label: label, staged: f.Name()}, nil
}

// Publish puts the plist in place, keeping the one it replaces for PutBack.
// Whether a plist can be replaced depends on its flags, its ACL and its
// directory, and nothing but replacing it asks all of them, so this comes before
// whatever must not happen without it.
func (a *StagedAgent) Publish() error {
	// Again, since another install may have put its own there meanwhile.
	if err := CheckAgent(a.path, a.label); err != nil {
		return err
	}
	old, err := files.Replace(a.staged, a.path, exchange)
	if err != nil {
		err = fmt.Errorf("cannot replace %s: %w", a.path, err)
		if old != "" {
			err = fmt.Errorf("%w; the previous one is at %s", err, old)
		}
		return err
	}
	a.staged, a.old, a.published = "", old, true
	return nil
}

// PutBack undoes Publish, if it was reached.
func (a *StagedAgent) PutBack() error {
	if !a.published {
		return nil
	}
	a.published = false
	if a.old == "" {
		return os.Remove(a.path)
	}
	old := a.old
	a.old = "" // put back, or the only copy: not Discard's to delete either way
	if err := os.Rename(old, a.path); err != nil {
		return fmt.Errorf("the previous %s is at %s, and could not be put back: %w", a.path, old, err)
	}
	return nil
}

// Discard deletes the plist that is not in use: the replaced one, or the new
// one when it was not published.
func (a *StagedAgent) Discard() {
	for _, path := range []string{a.staged, a.old} {
		if path != "" {
			_ = os.Remove(path)
		}
	}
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
