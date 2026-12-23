package look

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// StatusRule decides the status item's appearance. The first rule whose when:
// holds wins; a rule with no when: always matches.
type StatusRule struct {
	When string
	Icon Icon
	// Tint replaces app.tint while the rule holds.
	Tint  Tint
	Dim   bool
	Badge string
	// Scope is the use this rule came from, or "" for the file's own.
	Scope string

	outlet   string
	isOutlet bool
	path     string // where the author wrote it, for errors after placement
}

// Path is where the author wrote the rule, as Item.Path is for an item.
func (r StatusRule) Path() string { return r.path }

// Outlet is menu.Item.Outlet for a status rule.
func (r StatusRule) Outlet() (name string, ok bool) { return r.outlet, r.isOutlet }

type rawStatusRule struct {
	When  yaml.Node `yaml:"when"`
	Icon  yaml.Node `yaml:"icon"`
	Tint  yaml.Node `yaml:"tint"`
	Dim   yaml.Node `yaml:"dim"`
	Badge string    `yaml:"badge"`
}

func ParseStatus(n *yaml.Node, path string) ([]StatusRule, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s: want a list of rules", path)
	}
	out := make([]StatusRule, 0, len(n.Content))
	for i, c := range n.Content {
		at := fmt.Sprintf("%s[%d]", path, i)
		if name, ok, err := node.OutletMark(c, at); err != nil {
			return nil, err
		} else if ok {
			out = append(out, StatusRule{outlet: name, isOutlet: true, path: at})
			continue
		}
		if c.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%s: want a rule mapping, {when: <condition>, icon:, tint:, dim:, badge:}", at)
		}
		var raw rawStatusRule
		if err := node.Strict(c, &raw, at); err != nil {
			return nil, err
		}
		if node.IsBlank(node.ValueAt(c, "when")) {
			return nil, fmt.Errorf("%s.when: empty; write a condition, or leave the key out to match always", at)
		}
		if node.IsBlank(node.ValueAt(c, "badge")) {
			return nil, fmt.Errorf("%s.badge: blank; want a CEL expression, or leave badge: out to show none", at)
		}
		when, err := node.Condition(&raw.When, at+".when")
		if err != nil {
			return nil, err
		}
		icon, err := ParseIcon(&raw.Icon, at+".icon", HolesRefused)
		if err != nil {
			return nil, err
		}
		tint, err := ParseTint(&raw.Tint, at+".tint")
		if err != nil {
			return nil, err
		}
		dim, err := node.Bool(&raw.Dim, at+".dim")
		if err != nil {
			return nil, err
		}
		out = append(out, StatusRule{When: when, Icon: icon, Tint: tint, Dim: dim, Badge: raw.Badge, path: at})
	}
	return out, nil
}
