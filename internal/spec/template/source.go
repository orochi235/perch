package template

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/spec/node"
	"github.com/orochi235/perch/v2/internal/spec/template/shipped"
)

// Source finds a template's YAML by the name use: gives it.
type Source interface {
	// Template returns the file's contents and the name to report it by. ok is
	// false, with no error, when there is no template by that name.
	Template(name string) (src []byte, file string, ok bool, err error)
	// Names lists every template the source can find, for the error naming one
	// that is not there.
	Names() []string
}

// In is what the repo at root can use: its own templates in dir, and the ones
// perch ships. dir is "" for the shipped ones alone. Nothing outside the repo
// is read, links included, so a build answers the same on a laptop and on CI.
func In(root, dir string) Source { return repoTemplates{root: root, dir: dir} }

type repoTemplates struct{ root, dir string }

func (r repoTemplates) Template(name string) ([]byte, string, bool, error) {
	if err := node.CheckTemplateName("use", name); err != nil {
		return nil, "", false, err
	}
	found, err := r.files()
	if err != nil {
		return nil, r.dir, false, err
	}
	return lookup(found, name)
}

// lookup is Template among the repo files found. It reads no file but the one
// it returns, and that only once nothing refuses it.
func lookup(found []repoFile, name string) (src []byte, file string, ok bool, err error) {
	body, isShipped := shipped.Source(name)
	for _, f := range found {
		// Compared ignoring case: on macOS use: service would read Service.yaml.
		if f.shadows != "" && strings.EqualFold(f.name, name) {
			if f.refused != nil {
				return nil, f.path, false, f.refused
			}
			return nil, f.path, false, fmt.Errorf("%s has the name of a template perch ships (perch's %s.yaml); a reader could not tell which one runs, so give it another name", f.path, f.shadows)
		}
		if f.name != name || isShipped {
			continue
		}
		if f.refused != nil {
			return nil, f.path, false, f.refused
		}
		src, err := os.ReadFile(f.path)
		if err != nil {
			return nil, f.path, false, err
		}
		return src, f.path, true, nil
	}
	if isShipped {
		return body, "perch's " + name + ".yaml", true, nil
	}
	return nil, "", false, nil
}

// Names lists every usable template, sorted: perch's shipped ones and the
// repo's own, less any that Template would refuse. It reads them all to know, so
// it is for wording an error.
func (r repoTemplates) Names() []string {
	found, err := r.files()
	if err != nil {
		return nil
	}
	names := shipped.Names()
	for _, f := range found {
		names = append(names, f.name)
	}
	slices.Sort(names)
	return slices.DeleteFunc(slices.Compact(names), func(name string) bool {
		if node.CheckTemplateName("", name) != nil {
			return true
		}
		_, _, ok, err := lookup(found, name)
		return !ok || err != nil
	})
}

// checkInside refuses a path that links lead out of the repo; what says what to
// copy in instead.
func (r repoTemplates) checkInside(path, what string) error {
	target, outside, err := files.Outside(r.root, path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if outside {
		return fmt.Errorf("%s links to %s, outside the project, where another checkout would find something else or nothing; copy %s into the project instead", path, target, what)
	}
	return nil
}

// repoFile is an entry of the templates directory named like a template.
type repoFile struct {
	name, path string
	// refused is why the entry cannot be read as a template, or nil. Only a use:
	// that names it reports it.
	refused error
	// shadows is the shipped template the name matches ignoring case, or "". A
	// directory is no template, so it shadows none.
	shadows string
}

// files is every <name>.yaml in the templates directory, or none without one.
func (r repoTemplates) files() ([]repoFile, error) {
	if r.dir == "" {
		return nil, nil
	}
	if err := r.checkInside(r.dir, "its templates"); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []repoFile
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".yaml")
		if !ok {
			continue
		}
		f := repoFile{name: name, path: filepath.Join(r.dir, e.Name())}
		var isDir bool
		if isDir, f.refused = r.classify(f.path); !isDir {
			f.shadows = shippedName(name)
		}
		out = append(out, f)
	}
	return out, nil
}

// classify says whether the entry at path is a directory, or why it can be
// neither that nor a template. Only a target inside the repo is looked at, and a
// link counts as what it is to.
func (r repoTemplates) classify(path string) (isDir bool, refused error) {
	if err := r.checkInside(path, "the file"); err != nil {
		return false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular file, and reading a template from a pipe or a device could wait forever", path)
	}
	return info.IsDir(), nil
}

// shippedName is the shipped template that name matches ignoring case, or "".
func shippedName(name string) string {
	for _, s := range shipped.Names() {
		if strings.EqualFold(s, name) {
			return s
		}
	}
	return ""
}
