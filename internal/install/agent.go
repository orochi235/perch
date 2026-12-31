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

// lockDir is files.LockDir, for a test to take away.
var lockDir = files.LockDir

// LockAgents keeps other installs and uninstalls of this user out until unlock
// is called. An app, its plist and what launchd has loaded are one thing, which
// two checkouts of a project can share, so whatever changes them holds this from
// its first look to its last change. It locks the directory plist is in,
// ~/Library/LaunchAgents, made if it is not there. A project's own lock is always
// taken before it. A widget locks the directory too, around each agent: action,
// in Launchd.locked of the emitted runtime.
//
// With the lock, it also puts right what killed installs of the app id left there
// and in apps, and calls left with whatever of that could not be. Without one,
// what it finds may be another install's, still under way.
func LockAgents(ctx context.Context, plist, apps, id string, waiting func(), left func(error)) (unlock func(), err error) {
	dir := filepath.Dir(plist)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	unlock, locked, err := lockDir(ctx, dir, waiting)
	if err != nil {
		return nil, err
	}
	if locked {
		sweepApps(apps, id, left)
		sweepAgents(plist, id, left)
	}
	return unlock, nil
}

// CheckAgent refuses an agent path holding what perch never puts there, a
// directory above all: a plist could not be renamed over one, and removing it
// would take whatever it holds. A link is fine, since both act on the link.
//
// It refuses another agent's plist too. The path is named by the label, and a
// volume that ignores case has one file for two labels that launchd tells apart.
// A damaged plist, which has no label to read, is taken for label's own, which
// installing again repairs, and so is a link to nothing. One that may not be
// opened, or leads to something other than a file, could be anyone's, so it is
// refused.
func CheckAgent(path, label string) error { return checkAgentAt(path, path, label) }

// checkAgentAt is CheckAgent for a plist that has been moved to at, and is still
// called path in what it reports.
func checkAgentAt(at, path, label string) error {
	info, err := os.Lstat(at)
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
	p, err := readPlist(at)
	if isAbsent(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cannot tell whose LaunchAgent %s is: %w", path, err)
	}
	if is, err := p.value("Label"); err == nil && is != label {
		return fmt.Errorf("%s is the LaunchAgent of %s, not %s; give this app an app.id that differs in more than case, or uninstall that one first", path, is, label)
	}
	return nil
}

// exchange is files.Exchange, for a test to take away.
var exchange = files.Exchange

// StagedAgent is a LaunchAgent plist written but not yet in place.
type StagedAgent struct {
	path, label string
	unused      string   // the plist to delete: the new one, or once published the one it replaced
	held        *os.File // the new one, locked for as long as it is staged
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
	staged, held, err := hold(func() (string, error) { return files.Stage(dir, agentPrefix, []byte(body)) })
	if err != nil {
		return nil, err
	}
	return &StagedAgent{path: path, label: label, unused: staged, held: held}, nil
}

// Publish puts the plist in place, or leaves the one that is there.
// Whether a plist can be replaced depends on its flags, its ACL and its
// directory, and nothing but replacing it asks all of them, so whatever must
// not happen without it has to be undone when this fails.
func (a *StagedAgent) Publish() error {
	// Again, since another install may have put its own there meanwhile.
	if err := CheckAgent(a.path, a.label); err != nil {
		return err
	}
	spare, _, err := replaceOurs(a.unused, a.path, func(at string) error { return checkAgentAt(at, a.path, a.label) }, keepAside)
	a.unused = spare
	if err != nil {
		return fmt.Errorf("cannot replace %s: %w", a.path, err)
	}
	return nil
}

// Discard deletes the plist that is not in use: the replaced one, or the new
// one when it was not published.
func (a *StagedAgent) Discard() {
	if a.unused != "" {
		_ = os.Remove(a.unused)
	}
	_ = a.held.Close()
}

// AgentBundle is the app the plist at path starts, or "" when there is no
// plist. The path is the user's to edit and the app is about to be removed, so
// anything but the program perch puts in an .app directly inside apps, which has
// the app's own name, is an error. One that may pass, a file that cannot be
// opened or looked at, is an *fs.PathError. The answer is spelled as perch
// spells it, in apps.
func AgentBundle(path, apps string) (string, error) {
	p, err := readPlist(path)
	if isAbsent(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	// launchd runs Program where there is one, whatever the arguments call it.
	// plutil prints a value of any type, so failing here is there being none, or
	// a damaged file, which the arguments then fail on too.
	program, err := p.value("Program")
	if err != nil {
		program, err = p.value("ProgramArguments.0")
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(program)))
	base := filepath.Base(bundle)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	ours := filepath.Join(filepath.Dir(bundle), name+".app", "Contents", "MacOS", name)
	inApps := name != "" && filepath.IsAbs(program) && strings.EqualFold(program, ours)
	if inApps {
		inApps, err = sameDir(filepath.Dir(bundle), apps)
	}
	if inApps && program != ours {
		// Another spelling is the same program only where the volume ignores case.
		inApps, err = sameDir(filepath.Join(apps, name+".app"), filepath.Join(apps, name+".APP"))
	}
	if err != nil {
		return "", fmt.Errorf("%s starts %s: %w", path, program, err)
	}
	if !inApps {
		return "", fmt.Errorf("%s starts %s, which is not in an app in %s", path, program, apps)
	}
	return filepath.Join(apps, name+".app"), nil
}

// sameDir reports whether two paths lead to one directory, which a home reached
// through a link, or spelled in another case, has several of. One that is not
// there is not the same as any.
func sameDir(a, b string) (bool, error) {
	if a == b {
		return true, nil
	}
	first, err := os.Stat(a)
	if err == nil {
		var second fs.FileInfo
		if second, err = os.Stat(b); err == nil {
			return os.SameFile(first, second), nil
		}
	}
	if isAbsent(err) {
		return false, nil
	}
	return false, err
}
