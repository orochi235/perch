package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
)

// What an install makes beside what it replaces, each with a number after it. A
// kill leaves one behind, for the next install or uninstall to sweep up.
const (
	buildPrefix = ".perch-build-" // a directory an app is staged in, locked while it is
	oldPrefix   = ".perch-old-"   // a directory of apps to delete, once the lock on LaunchAgents is free
	agentPrefix = ".perch-agent-" // a staged plist, locked while it is
	keptPrefix  = ".perch-kept-"  // the only copy of something, which the user was told of and no sweep touches
)

// tryLock is files.TryLock, for a test to take away.
var tryLock = files.TryLock

// hold is what create makes, locked until held is closed, so that a sweep can
// tell it from what a killed install left. A sweep can come between the two, and
// then it is made again. On a volume without locks nothing is swept.
func hold(create func() (string, error)) (path string, held *os.File, err error) {
	for {
		path, err := create()
		if err != nil {
			return "", nil, err
		}
		f, err := os.Open(path)
		if err == nil {
			var locked bool
			locked, err = tryLock(f)
			if errors.Is(err, errors.ErrUnsupported) || locked && isAt(path, f) {
				return path, f, nil
			}
			_ = f.Close()
		}
		_ = os.RemoveAll(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", nil, err
		}
	}
}

// isAt reports whether path still names the file f has open.
func isAt(path string, f *os.File) bool {
	there, err := os.Lstat(path)
	if err != nil {
		return false
	}
	opened, err := f.Stat()
	return err == nil && os.SameFile(there, opened)
}

// keepAside renames what is staged at path to a name that no sweep deletes, and
// returns where it is now: path, if that fails.
func keepAside(path string) string {
	name := filepath.Base(path)
	for _, prefix := range []string{buildPrefix, agentPrefix} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			kept := filepath.Join(filepath.Dir(path), keptPrefix+rest)
			if moveNew(path, kept) == nil {
				return kept
			}
		}
	}
	return path
}

// sweepApps deletes what killed installs of the app id left in apps, and calls
// left with what it could not. On a volume that cannot exchange, a kill can leave
// the only copy of an app there, which is put back first.
func sweepApps(apps, id string, left func(error)) {
	report := func(err error) {
		if err != nil {
			left(err)
		}
	}
	found, err := newestFirst(apps)
	report(err)
	for _, dir := range found {
		if files.IsTemp(filepath.Base(dir), oldPrefix) {
			report(discardOurs(dir, id))
		}
	}
	for _, dir := range found {
		if files.IsTemp(filepath.Base(dir), buildPrefix) {
			report(ifDead(dir, func() error {
				if err := putBackApps(dir, apps); err != nil {
					return err
				}
				return discardOurs(dir, id)
			}))
		}
	}
}

// newestFirst is every hidden item perch may have made in dir, the last changed
// first. A dir that is not there has none.
func newestFirst(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []fs.FileInfo
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".perch-") {
			continue
		}
		if info, err := e.Info(); err == nil { // or it has gone since
			found = append(found, info)
		}
	}
	slices.SortStableFunc(found, func(a, b fs.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
	paths := make([]string, len(found))
	for i, info := range found {
		paths[i] = filepath.Join(dir, info.Name())
	}
	return paths, nil
}

// ifDead calls sweep with the item at path locked, unless whoever staged it is
// still at work, or it is on a volume that could not say so.
func ifDead(path string, sweep func() error) error {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if dead, err := tryLock(f); !dead {
		if errors.Is(err, errors.ErrUnsupported) {
			return nil
		}
		return err
	}
	return sweep()
}

// putBackApps moves each app that files.Replace set aside in dir to its place in
// apps, where nothing has taken that since.
func putBackApps(dir, apps string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	latest := map[string]int{} // the last round of each app, the one that was in place
	for _, e := range entries {
		if app, round := files.AsideOf(e.Name()); round > latest[app] {
			latest[app] = round
		}
	}
	for _, e := range entries {
		if app, round := files.AsideOf(e.Name()); round > 0 && round == latest[app] {
			if err := putBack(filepath.Join(dir, e.Name()), filepath.Join(apps, app)); err != nil {
				return err
			}
		}
	}
	return nil
}

// putBack moves what a killed install set aside back to path, unless something is
// there. The lock on LaunchAgents keeps other installs from putting it there.
func putBack(aside, path string) error {
	err := moveNew(aside, path)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("an install was killed, and the only copy of %s is at %s, which could not be put back: %w", path, aside, err)
	}
	return nil
}

// moveNew is files.MoveNew, or on a volume without it a look before the rename.
func moveNew(old, new string) error {
	err := files.MoveNew(old, new)
	if !errors.Is(err, errors.ErrUnsupported) {
		return err
	}
	if _, err := os.Lstat(new); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(err, fs.ErrExist)
	}
	return os.Rename(old, new)
}

// discardOurs is discard for a directory that a killed install left, if it holds
// only what installs of the app id put there. Another app's is for that app's own
// next install to sweep up.
func discardOurs(dir, id string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return &Leftover{Path: dir, Err: err}
	}
	for _, e := range entries {
		app, round := files.AsideOf(e.Name())
		if round == 0 {
			app = e.Name()
		}
		if app == ".DS_Store" { // Finder's, once someone has looked in there
			continue
		}
		if filepath.Ext(app) != ".app" {
			return nil
		}
		claim, err := CheckOwner(filepath.Join(dir, e.Name()), id)
		if claim == Unknown {
			return &Leftover{Path: dir, Err: err}
		}
		if claim == Foreign && !errors.Is(err, ErrUnidentified) {
			return nil
		}
	}
	return discard(dir)
}

// sweepAgents is sweepApps for the plists beside plist, the LaunchAgent of id.
// One that names another label is another app's.
func sweepAgents(plist, id string, left func(error)) {
	found, err := newestFirst(filepath.Dir(plist))
	if err != nil {
		left(err)
	}
	for _, path := range found {
		staged, round := files.AsideOf(filepath.Base(path))
		if round == 0 {
			staged = filepath.Base(path)
		}
		if !files.IsTemp(staged, agentPrefix) || checkAgentAt(path, path, id) != nil {
			continue
		}
		err := ifDead(path, func() error {
			if round > 0 && isAgentOf(path, id) {
				if err := putBack(path, plist); err != nil {
					return err
				}
			}
			if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		})
		if err != nil {
			left(err)
		}
	}
}

// isAgentOf reports whether the plist at path says it is label's.
func isAgentOf(path, label string) bool {
	p, err := readPlist(path)
	if err != nil {
		return false
	}
	is, err := p.value("Label")
	return err == nil && is == label
}
