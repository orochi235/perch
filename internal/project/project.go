// Package project is the layout of a consuming repo: an authored menubar.yaml,
// an emitted menubar/Generated/, and a hand-written menubar/Sources/ that perch
// never reads or writes.
package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/spec"
)

const SpecFile = "menubar.yaml"

type Project struct {
	Root string
	Spec *spec.Spec
	// Icons is the artwork in IconsDir, as Load checked it. An edit made after
	// that goes into the next build.
	Icons []files.File
}

// Load reads and validates root/menubar.yaml.
func Load(root string) (*Project, error) {
	p := &Project{Root: root}
	src, err := os.ReadFile(p.SpecPath())
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.SpecPath(), err)
	}
	s, err := spec.ParseWith(src, spec.TemplatesIn(root, p.TemplatesDir()))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.SpecPath(), err)
	}
	p.Spec = s
	if p.Icons, err = ReadIcons(p.IconsDir()); err == nil {
		err = CheckIcons(p.Spec, p.IconsDir(), p.Icons)
	} else {
		err = whereNamed(p.Spec, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.SpecPath(), err)
	}
	return p, nil
}

// LoadIdentity reads only the app's name and id from root/menubar.yaml: enough
// to find an install, and nothing a build needs.
func LoadIdentity(root string) (*Project, error) {
	p := &Project{Root: root}
	src, err := os.ReadFile(p.SpecPath())
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.SpecPath(), err)
	}
	s, err := spec.ParseIdentity(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.SpecPath(), err)
	}
	p.Spec = s
	return p, nil
}

// SpecPath is the file every build error is reported against.
func (p *Project) SpecPath() string { return filepath.Join(p.Root, SpecFile) }

func (p *Project) GeneratedDir() string { return filepath.Join(p.Root, "menubar", "Generated") }
func (p *Project) SourcesDir() string   { return filepath.Join(p.Root, "menubar", "Sources") }

func (p *Project) TemplatesDir() string { return filepath.Join(p.Root, "menubar", "templates") }

// IconsDir holds artwork an icon: {asset: name} refers to. Every
// .png in it goes into the bundle's Resources, so one nothing references costs
// only its bytes.
func (p *Project) IconsDir() string { return filepath.Join(p.Root, "menubar", "Icons") }

// AppIconPath is artwork for the Dock tile, rendered into the bundle as .icns.
// Only an app that takes a tile needs one, so its absence is ordinary.
func (p *Project) AppIconPath() string {
	return filepath.Join(p.Root, "menubar", "AppIcon.png")
}

// ReadIcons is every .png in dir, each read once, so that what CheckIcons judges
// is what gets bundled or published. It refuses artwork a bundle could not hold.
func ReadIcons(dir string) ([]files.File, error) {
	listed, err := files.WithExt(dir, ".png")
	if err != nil {
		return nil, err
	}
	if err := checkDistinct(listed); err != nil {
		return nil, err
	}
	var icons []files.File
	for _, file := range listed {
		body, err := ReadRegular(file)
		if err != nil {
			return nil, &unreadIcon{filepath.Base(file), err}
		}
		icons = append(icons, files.File{Name: filepath.Base(file), Body: body})
	}
	return icons, nil
}

// unreadIcon is the failure to read one of the files ReadIcons lists.
type unreadIcon struct {
	name string
	err  error
}

func (u *unreadIcon) Error() string { return u.err.Error() }
func (u *unreadIcon) Unwrap() error { return u.err }

// whereNamed is err, from ReadIcons, with the place in s that names the file it
// could not read, if any does.
func whereNamed(s *spec.Spec, err error) error {
	var unread *unreadIcon
	if !errors.As(err, &unread) {
		return err
	}
	for path, icon := range s.Icons() {
		if icon.Asset != "" && (unread.name == icon.Asset+".png" || unread.name == icon.Asset+"~dark.png") {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return err
}

// CheckIcons refuses a spec naming artwork that is not in icons, as ReadIcons
// read them from dir, or that is not a PNG. The app would otherwise run with no
// status item image at all, which looks like the poller failing rather than a
// missing file.
func CheckIcons(s *spec.Spec, dir string, icons []files.File) error {
	bodies := map[string][]byte{}
	for _, icon := range icons {
		bodies[icon.Name] = icon.Body
	}
	checked := map[string]bool{}
	for path, icon := range s.Icons() {
		if icon.Asset == "" || checked[icon.Asset] {
			continue
		}
		checked[icon.Asset] = true
		file := filepath.Join(dir, icon.Asset+".png")
		if _, ok := bodies[icon.Asset+".png"]; !ok {
			if info, err := os.Stat(file); err == nil {
				if info.IsDir() {
					return fmt.Errorf("%s: %s is a directory, not a PNG", path, file)
				}
				// A volume that ignores case opens logo.PNG as logo.png.
				return fmt.Errorf("%s: no such file: %s (one differs only in case; rename it to match)", path, file)
			}
			return fmt.Errorf("%s: no such file: %s", path, file)
		}
		for _, name := range []string{icon.Asset + ".png", icon.Asset + "~dark.png"} {
			body, ok := bodies[name]
			if !ok {
				continue // only the dark one, which is optional
			}
			if _, err := DecodePNG(body); err != nil {
				return fmt.Errorf("%s: %s is not a usable PNG: %w", path, filepath.Join(dir, name), err)
			}
		}
	}
	return nil
}

// checkDistinct refuses paths that differ only in case. Most Mac volumes hold
// one file for both, so the installed app would lose one of them. Names that a
// volume takes for one in some other way are for the install to refuse, which can
// ask the volume.
func checkDistinct(paths []string) error {
	seen := map[string]string{}
	for _, path := range paths {
		key := foldCase(filepath.Base(path))
		if other, ok := seen[key]; ok {
			return fmt.Errorf("%s and %s differ only in case, and the installed app may hold only one of them; rename one", other, path)
		}
		seen[key] = path
	}
	return nil
}

// foldCase is the same for two names that differ only in case, and only for
// those. Lower case is not: Σ has two lower case forms.
func foldCase(name string) string {
	return strings.Map(func(r rune) rune {
		least := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			least = min(least, next)
		}
		return least
	}, name)
}

// CheckArtwork refuses a file that is there but is neither a regular file nor a
// link to one, before anything opens it: a pipe would block until something wrote
// to it.
func CheckArtwork(file string) error {
	err := files.CheckRegular(file)
	if errors.Is(err, files.ErrNotRegular) {
		return fmt.Errorf("%s is not a regular file, so it cannot be bundled", file)
	}
	return err
}

// ReadRegular is files.ReadRegular, with an error that says which file is to blame.
func ReadRegular(file string) ([]byte, error) {
	body, err := files.ReadRegular(file)
	if errors.Is(err, files.ErrNotRegular) {
		return nil, fmt.Errorf("%s is not a regular file", file)
	}
	return body, err
}

// DecodePNG decodes the whole file, so an export cut short is refused too.
func DecodePNG(body []byte) (image.Image, error) {
	return png.Decode(bytes.NewReader(body))
}

// Lock keeps other builds of this project out until unlock is called, so that
// what this one generates is what it compiles. It locks menubar/, as
// files.LockDir does.
//
// With the lock, it also puts right what a killed build left, and calls leftover
// with whatever of that could not be deleted. Without one, what it finds may be
// another build's, still under way, so what a kill leaves there stays.
func (p *Project) Lock(ctx context.Context, waiting func(), leftover func(*Leftover)) (unlock func(), err error) {
	menubar, err := p.makeMenubar()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(menubar)
	if err != nil {
		return nil, err
	}
	unlock = func() { _ = f.Close() }
	err = lock(ctx, f, waiting)
	if errors.Is(err, errors.ErrUnsupported) {
		return unlock, nil
	}
	if err != nil {
		err = fmt.Errorf("locking %s: %w", menubar, err)
	} else {
		err = p.recoverKilled(menubar, leftover)
	}
	if err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}

// Recover puts back a Generated that a killed build left only in a staging
// directory, as Lock does. It needs no spec, so it can come before anything in
// one fails the build. It is for when there is such a directory and no
// Generated, and does nothing otherwise, so that nothing waits for it.
func Recover(ctx context.Context, root string, waiting func(), leftover func(*Leftover)) error {
	p := &Project{Root: root}
	if _, err := os.Lstat(p.GeneratedDir()); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	menubar := filepath.Dir(p.GeneratedDir())
	if info, err := os.Lstat(menubar); err != nil || !info.IsDir() {
		return nil
	}
	found, unread, err := findStaged(menubar)
	if err != nil || len(found)+len(unread) == 0 {
		return nil // Lock reports a menubar/ that cannot be read
	}
	unlock, err := p.Lock(ctx, waiting, leftover)
	if err != nil {
		return err
	}
	unlock()
	return nil
}

// lock is files.Lock, for a test to take away.
var lock = files.Lock

// recoverKilled deletes the staging directories killed builds left in menubar/.
// A kill on a volume that cannot exchange leaves the only copy of Generated in
// one, which is put back first. Nothing is deleted if that fails, or if the copy
// may be in a directory that cannot be read.
func (p *Project) recoverKilled(menubar string, leftover func(*Leftover)) error {
	found, unread, err := findStaged(menubar)
	if err != nil {
		return err
	}
	dir := p.GeneratedDir()
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		if len(unread) > 0 {
			return fmt.Errorf("a build was killed, and the only copy of %s may be in %s, which cannot be read: %w", dir, unread[0].Path, unread[0].Err)
		}
		if last := newestLast(found); last != "" {
			if err := os.Rename(last, dir); err != nil {
				return fmt.Errorf("a build was killed, and the only copy of %s is in %s, which could not be put back: %w", dir, last, err)
			}
		}
	} else if err != nil {
		return err
	}
	for _, left := range unread {
		leftover(left)
	}
	for _, s := range found {
		if err := s.discard(); err != nil {
			leftover(&Leftover{Path: s.path, Err: err})
		}
	}
	return nil
}

// staging is a directory a build is staged in, as it was found.
type staging struct {
	path string
	at   time.Time // when something was last put in it or taken out
	last []string  // what files.Replace set aside in it, each whole, by round
}

// findStaged is every staging directory in menubar/, and unread the ones that
// may be and cannot be looked into. One that is not a build's, by its name or by
// anything in it, is someone's own and is in neither.
func findStaged(menubar string) (found []staging, unread []*Leftover, err error) {
	entries, err := os.ReadDir(menubar)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if !e.IsDir() || !files.IsTemp(e.Name(), stagingPrefix) {
			continue
		}
		path := filepath.Join(menubar, e.Name())
		s, ours, err := lookInto(path)
		if err != nil {
			unread = append(unread, &Leftover{Path: path, Err: err})
		} else if ours {
			found = append(found, s)
		}
	}
	return found, unread, nil
}

// lookInto reads a staging directory, and reports whether it holds only what a
// build puts in one.
func lookInto(path string) (s staging, ours bool, err error) {
	info, err := os.Lstat(path)
	if err != nil {
		return staging{}, false, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return staging{}, false, err
	}
	s, ours = staging{path: path, at: info.ModTime()}, true
	rounds := map[string]int{}
	for _, e := range entries {
		of, round := files.AsideOf(e.Name())
		switch {
		case of == nextName:
			s.last = append(s.last, e.Name())
			rounds[e.Name()] = round
		case e.Name() != nextName && of != discardName:
			ours = false
		}
	}
	slices.SortFunc(s.last, func(a, b string) int { return rounds[a] - rounds[b] })
	return s, ours, nil
}

// newestLast is the tree that was set aside last in any of the staging
// directories, or "" when there is none. A tree's own time is when it was
// written, so this goes by when it was put where it is.
func newestLast(found []staging) string {
	var newest staging
	for _, s := range found {
		if len(s.last) > 0 && (newest.path == "" || s.at.After(newest.at)) {
			newest = s
		}
	}
	if newest.path == "" {
		return ""
	}
	return filepath.Join(newest.path, newest.last[len(newest.last)-1])
}

// discard deletes the directory. What was set aside in it is renamed first: a
// deletion cut short leaves part of a tree, which must not be taken for one to
// put back.
func (s staging) discard() error {
	for _, name := range s.last {
		err := os.Rename(filepath.Join(s.path, name), filepath.Join(s.path, discardName+strings.TrimPrefix(name, nextName)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) { // the last of them may have been put back
			return err
		}
	}
	return os.RemoveAll(s.path)
}

// makeMenubar is menubar/, made if it is not there, and refused if it is a link.
func (p *Project) makeMenubar() (string, error) {
	menubar := filepath.Dir(p.GeneratedDir())
	if err := checkNotLinked(menubar); err != nil {
		return "", err
	}
	return menubar, os.MkdirAll(menubar, 0o755)
}

// Leftover is an earlier build's files that could not be deleted. The build that
// says so is not failed by it: from WriteGenerated, it means that Generated is
// the new one.
type Leftover struct {
	Path string // the directory holding what is left
	Err  error
}

func (l *Leftover) Error() string {
	return fmt.Sprintf("the replaced files are still at %s: %v", l.Path, l.Err)
}

func (l *Leftover) Unwrap() error { return l.Err }

// WriteGenerated replaces the generated directory outright, so a file the spec
// no longer produces cannot linger. The new files are all written before they
// take the old ones' place, so a write that fails leaves the last build's there. When
// only deleting the old files fails, the error is a *Leftover. It touches nothing
// else, and refuses a menubar/ that is a link.
func (p *Project) WriteGenerated(generated []backend.File) (err error) {
	dir := p.GeneratedDir()
	menubar, err := p.makeMenubar()
	if err != nil {
		return err
	}
	// Beside dir, so that moving between the two is a rename on one volume.
	tmp, err := os.MkdirTemp(menubar, stagingPrefix)
	if err != nil {
		return err
	}
	stranded := false
	defer func() {
		if stranded {
			return
		}
		s, _, left := lookInto(tmp)
		if left == nil {
			left = s.discard()
		}
		if err == nil && left != nil {
			err = &Leftover{Path: tmp, Err: left}
			return
		}
		err = errors.Join(err, left)
	}()

	// MkdirTemp's own directory is private to this user; the one kept is not.
	next := filepath.Join(tmp, nextName)
	if err := os.Mkdir(next, 0o755); err != nil {
		return err
	}
	for _, f := range generated {
		if err := os.WriteFile(filepath.Join(next, f.Name), f.Body, 0o644); err != nil {
			return err
		}
	}
	last, err := files.Replace(next, dir, exchange)
	if err != nil && last != "" {
		stranded = true
		return fmt.Errorf("the previous %s is in %s, and could not be put back: %w", dir, last, err)
	}
	return err
}

// exchange is files.Exchange, for a test to take away.
var exchange = files.Exchange

// A build is staged in menubar/<stagingPrefix><number>/<nextName>, and what it
// replaces is set aside beside that, with files.AsideSuffix added. Before that is
// deleted, <discardName> takes the place of <nextName> in its name.
const (
	stagingPrefix = ".perch-build-"
	nextName      = "next"
	discardName   = "old"
)

// checkNotLinked refuses a menubar/ that is a link, wherever it leads: the
// Generated/ in it is another directory's.
func checkNotLinked(menubar string) error {
	info, err := os.Lstat(menubar)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		return nil
	}
	target, err := os.Readlink(menubar)
	if err != nil {
		return err
	}
	return fmt.Errorf("%s is a link to %s, and a build would replace files there; make it a directory, and link only the menubar/Sources inside it if you share that", menubar, target)
}

// SwiftSources is every file the compiler needs: emitted and hand-written.
func (p *Project) SwiftSources() ([]string, error) {
	var out []string
	for _, dir := range []string{p.GeneratedDir(), p.SourcesDir()} {
		matches, err := files.WithExt(dir, ".swift")
		if err != nil {
			return nil, err
		}
		for _, file := range matches {
			// swiftc would wait on a pipe until something wrote to it.
			if err := files.CheckRegular(file); errors.Is(err, files.ErrNotRegular) {
				return nil, fmt.Errorf("%s is not a regular file, so it cannot be compiled", file)
			} else if err != nil {
				return nil, err
			}
		}
		out = append(out, matches...)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil, fmt.Errorf("no Swift sources; run perch build first")
	}
	return out, nil
}

// BundlePath is where install puts the .app.
func (p *Project) BundlePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications", p.Spec.App.Name+".app"), nil
}

// PlistPath is the LaunchAgent that keeps it running.
func (p *Project) PlistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", p.Spec.App.ID+".plist"), nil
}
