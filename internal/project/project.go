// Package project is the layout of a consuming repo: an authored menubar.yaml,
// an emitted menubar/Generated/, and a hand-written menubar/Sources/ that perch
// never reads or writes.
package project

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/spec"
)

const SpecFile = "menubar.yaml"

type Project struct {
	Root string
	Spec *spec.Spec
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
	if err := CheckIcons(p.Spec, p.IconsDir()); err != nil {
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

// IconsDir holds artwork an icon: {asset: name} refers to. Copied into the
// bundle's Resources whole, so a file nothing references costs only its bytes.
func (p *Project) IconsDir() string { return filepath.Join(p.Root, "menubar", "Icons") }

// AppIconPath is artwork for the Dock tile, rendered into the bundle as .icns.
// Only an app that takes a tile needs one, so its absence is ordinary.
func (p *Project) AppIconPath() string {
	return filepath.Join(p.Root, "menubar", "AppIcon.png")
}

// CheckIcons refuses artwork in dir that bundling could not copy, and a spec
// naming artwork that bundling would not copy from there, or that is not a PNG.
// The app would otherwise fail to install once compiled, or run with no status
// item image at all, which looks like the poller failing rather than a missing
// file.
func CheckIcons(s *spec.Spec, dir string) error {
	bundled, err := files.WithExt(dir, ".png")
	if err != nil {
		return err
	}
	checked := map[string]bool{}
	for path, icon := range s.Icons() {
		if icon.Asset == "" || checked[icon.Asset] {
			continue
		}
		checked[icon.Asset] = true
		file := filepath.Join(dir, icon.Asset+".png")
		if !slices.Contains(bundled, file) {
			// A volume that ignores case opens logo.PNG as logo.png.
			if _, err := os.Stat(file); err == nil {
				return fmt.Errorf("%s: no such file: %s (one differs only in case; rename it to match)", path, file)
			}
			return fmt.Errorf("%s: no such file: %s", path, file)
		}
		if err := checkPNG(file); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		dark := filepath.Join(dir, icon.Asset+"~dark.png")
		if !slices.Contains(bundled, dark) {
			continue
		}
		if err := checkPNG(dark); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	// Bundling copies the rest too, for a templated name to find.
	for _, file := range bundled {
		if err := checkReadable(file); err != nil {
			return err
		}
	}
	return nil
}

// checkReadable reads a byte, since a directory opens and only then fails.
func checkReadable(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Read(make([]byte, 1)); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// checkPNG decodes the whole file, so an export cut short is refused too.
func checkPNG(file string) error {
	body, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if _, err := png.Decode(bytes.NewReader(body)); err != nil {
		return fmt.Errorf("%s is not a usable PNG: %w", file, err)
	}
	return nil
}

// Lock keeps other builds of this project out until unlock is called, so that
// what this one generates is what it compiles. It calls waiting first if one is
// under way. It locks menubar/ itself, which leaves no lock file to be
// committed, and goes without on a volume that has no locks. unlock may be
// called twice.
func (p *Project) Lock(waiting func()) (unlock func(), err error) {
	menubar, err := p.makeMenubar()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(menubar)
	if err != nil {
		return nil, err
	}
	if err := files.Lock(f, waiting); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = f.Close()
		return nil, fmt.Errorf("locking %s: %w", menubar, err)
	}
	return func() { _ = f.Close() }, nil
}

// makeMenubar is menubar/, made if it is not there, and refused if it is a link.
func (p *Project) makeMenubar() (string, error) {
	menubar := filepath.Dir(p.GeneratedDir())
	if err := checkNotLinked(menubar); err != nil {
		return "", err
	}
	return menubar, os.MkdirAll(menubar, 0o755)
}

// WriteGenerated replaces the generated directory outright, so a file the spec
// no longer produces cannot linger. The new files are all written before they
// take the old ones' place, so a write that fails leaves the last build's there. It touches
// nothing else, and refuses a menubar/ that is a link.
func (p *Project) WriteGenerated(generated []backend.File) (err error) {
	dir := p.GeneratedDir()
	menubar, err := p.makeMenubar()
	if err != nil {
		return err
	}
	// Beside dir, so that moving between the two is a rename on one volume.
	tmp, err := os.MkdirTemp(menubar, ".perch-build-")
	if err != nil {
		return err
	}
	defer func() {
		if stranded := (*strandedError)(nil); !errors.As(err, &stranded) {
			err = errors.Join(err, os.RemoveAll(tmp))
		}
	}()

	// MkdirTemp's own directory is private to this user; the one kept is not.
	next := filepath.Join(tmp, "next")
	if err := os.Mkdir(next, 0o755); err != nil {
		return err
	}
	for _, f := range generated {
		if err := os.WriteFile(filepath.Join(next, f.Name), f.Body, 0o644); err != nil {
			return err
		}
	}
	return publish(next, dir)
}

// publish puts next at dir in one step, so that dir is never missing, whenever
// this is killed and whoever else is publishing. What was at dir is left beside
// next, for the caller to delete.
func publish(next, dir string) error {
	err := exchange(next, dir)
	if errors.Is(err, fs.ErrNotExist) {
		if err = os.Rename(next, dir); errors.Is(err, fs.ErrExist) {
			err = exchange(next, dir) // another build made it meanwhile
		}
	}
	if errors.Is(err, errors.ErrUnsupported) {
		return publishInTwo(next, dir)
	}
	return err
}

// exchange is files.Exchange, for a test to take away.
var exchange = files.Exchange

// publishInTwo is publish for a volume that cannot exchange two directories:
// dir is missing for the moment between two renames.
func publishInTwo(next, dir string) error {
	last := next + ".last"
	moved := os.Rename(dir, last)
	if moved != nil && !errors.Is(moved, fs.ErrNotExist) {
		return moved
	}
	if err := os.Rename(next, dir); err != nil {
		if moved != nil {
			return err
		}
		if back := os.Rename(last, dir); back != nil {
			return &strandedError{fmt.Errorf("%w; the previous %s is in %s, and could not be put back: %w", err, dir, last, back)}
		}
		return err
	}
	return nil
}

// strandedError is a publish that left the last build's files where they are
// the only copy.
type strandedError struct{ error }

func (e *strandedError) Unwrap() error { return e.error }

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
