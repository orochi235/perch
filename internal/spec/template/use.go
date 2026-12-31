// Package template expands use: blocks, filling in a template's parameters and
// placing its items and rules at the outlets a file declares.
package template

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/node"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// Use is one use of a template: its own watches and its own ordered states,
// reached in expressions by Name, and as self from inside the template.
type Use struct {
	Name     string
	Template string
	File     string // where the template came from, for errors
	Watches  []watch.Watch
	States   []State

	status []fragment[look.StatusRule]
	menu   []fragment[menu.Item]
}

// Where names the use and its template file, to prefix an error.
func (u Use) Where() string { return fmt.Sprintf("use.%s (%s)", u.Name, u.File) }

type rawTemplate struct {
	Params yaml.Node `yaml:"params"`
	Watch  yaml.Node `yaml:"watch"`
	State  yaml.Node `yaml:"state"`
	Status yaml.Node `yaml:"status"`
	Menu   yaml.Node `yaml:"menu"`
}

// fileOnlyKeys are the top-level keys a menubar.yaml takes and a template does not.
var fileOnlyKeys = []string{"app", "window", "use"}

func ParseUses(n *yaml.Node, src Source) ([]Use, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("use: want a mapping of names to templates, e.g. daemon: {service: {label: dev.example.daemon}}")
	}
	// Read once each, so that uses of one template cannot get two revisions of a
	// file saved in between.
	src = &readOnce{Source: src, read: map[string]templateFile{}}
	var out []Use
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, body := n.Content[i].Value, n.Content[i+1]
		path := "use." + name
		if err := node.CheckName("use", path, name); err != nil {
			return nil, err
		}
		if err := node.CheckBound(path, name, "use"); err != nil {
			return nil, err
		}
		if body.Kind != yaml.MappingNode || len(body.Content) != 2 {
			return nil, fmt.Errorf("%s: want exactly one template and its arguments, e.g. service: {label: dev.example.daemon}", path)
		}
		u, err := expandUse(name, body.Content[0].Value, body.Content[1], src)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

type templateFile struct {
	body []byte
	file string
}

// readOnce is a Source that keeps the templates it finds, for one ParseUses. It
// keeps their text: filling in a use's arguments changes the parsed nodes.
type readOnce struct {
	Source
	read map[string]templateFile
}

func (r *readOnce) Template(name string) ([]byte, string, bool, error) {
	if t, ok := r.read[name]; ok {
		return t.body, t.file, true, nil
	}
	body, file, ok, err := r.Source.Template(name)
	if ok && err == nil {
		r.read[name] = templateFile{body, file}
	}
	return body, file, ok, err
}

func expandUse(name, tmpl string, args *yaml.Node, src Source) (Use, error) {
	path := "use." + name
	if err := node.CheckTemplateName(path, tmpl); err != nil {
		return Use{}, err
	}
	body, file, ok, err := src.Template(tmpl)
	if err != nil {
		return Use{}, fmt.Errorf("%s: %w", path, err)
	}
	if !ok {
		names := src.Names()
		if len(names) == 0 {
			return Use{}, fmt.Errorf("%s: no template named %q, and no other that can be used", path, tmpl)
		}
		return Use{}, fmt.Errorf("%s: no template named %q; the templates are %s", path, tmpl, strings.Join(names, ", "))
	}
	u := Use{Name: name, Template: tmpl, File: file}
	where := u.Where()

	root, err := node.Document(body)
	if err != nil {
		return Use{}, fmt.Errorf("%s: %w", where, err)
	}
	if root == nil {
		return Use{}, fmt.Errorf("%s: the template is empty", where)
	}
	if err := refuseNesting(root, where); err != nil {
		return Use{}, err
	}
	var raw rawTemplate
	if err := node.Strict(root, &raw, where); err != nil {
		return Use{}, err
	}
	values, err := bindParams(&raw.Params, args, where)
	if err != nil {
		return Use{}, err
	}
	for _, n := range []*yaml.Node{&raw.Watch, &raw.State, &raw.Status, &raw.Menu} {
		if err := substitute(n, values, where); err != nil {
			return Use{}, err
		}
	}
	if err := fillBodyKeys(&raw.Menu, values, where); err != nil {
		return Use{}, err
	}

	if u.Watches, err = watch.Parse(&raw.Watch); err != nil {
		return Use{}, fmt.Errorf("%s: %w", where, err)
	}
	for i := range u.Watches {
		u.Watches[i].Scope = name
	}
	if u.States, err = ParseStates(&raw.State); err != nil {
		return Use{}, fmt.Errorf("%s: %w", where, err)
	}
	if u.status, err = parseStatusFragments(&raw.Status, where); err != nil {
		return Use{}, err
	}
	if u.menu, err = parseMenuFragments(&raw.Menu, where); err != nil {
		return Use{}, err
	}
	return u, nil
}

func refuseNesting(root *yaml.Node, where string) error {
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: want a mapping of params, watch, state, status and menu", where)
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if key := root.Content[i].Value; slices.Contains(fileOnlyKeys, key) {
			return fmt.Errorf("%s: %s: belongs to a menubar.yaml; a template takes params, watch, state, status and menu, and templates do not nest", where, key)
		}
	}
	return nil
}
