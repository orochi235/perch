package template

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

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

// In is what a repo can use: its own templates in dir, and the ones
// perch ships. dir is "" for the shipped ones alone. Nothing outside the repo
// is read, so a build answers the same on a laptop and on CI.
func In(dir string) Source { return repoTemplates{dir: dir} }

type repoTemplates struct{ dir string }

func (r repoTemplates) Template(name string) ([]byte, string, bool, error) {
	if err := node.CheckTemplateName("use", name); err != nil {
		return nil, "", false, err
	}
	files, err := r.files()
	if err != nil {
		return nil, r.dir, false, err
	}
	body, isShipped := shipped.Source(name)
	for _, f := range files {
		// Compared ignoring case: on macOS use: service would read Service.yaml.
		if f.shadows != "" && strings.EqualFold(f.name, name) {
			return nil, f.path, false, fmt.Errorf("%s has the name of a template perch ships (perch's %s.yaml); a reader could not tell which one runs, so give it another name", f.path, f.shadows)
		}
		if f.name != name || isShipped {
			continue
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
// repo's own, less any that Template would refuse.
func (r repoTemplates) Names() []string {
	names := shipped.Names()
	files, err := r.files()
	if err != nil {
		return names
	}
	for _, f := range files {
		switch {
		case f.shadows != "":
			names = slices.DeleteFunc(names, func(n string) bool { return n == f.shadows })
		case !f.isDir && node.CheckTemplateName("", f.name) == nil:
			names = append(names, f.name)
		}
	}
	sort.Strings(names)
	return names
}

// repoFile is an entry of the templates directory named like a template.
type repoFile struct {
	name, path string
	isDir      bool
	// shadows is the shipped template the name matches ignoring case, or "". A
	// directory is no template, so it shadows none.
	shadows string
}

// files is every <name>.yaml in the templates directory, or none without one.
func (r repoTemplates) files() ([]repoFile, error) {
	if r.dir == "" {
		return nil, nil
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
		// Stat, not the entry's own type, so that a link counts as what it is to.
		if info, err := os.Stat(f.path); err == nil {
			f.isDir = info.IsDir()
		}
		if !f.isDir {
			f.shadows = shippedName(name)
		}
		out = append(out, f)
	}
	return out, nil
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
