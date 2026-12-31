package template

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// fragment is what one template puts at one outlet. "" is the default outlet.
type fragment[T any] struct {
	outlet  string
	entries []T
}

func parseMenuFragments(n *yaml.Node, where string) ([]fragment[menu.Item], error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: menu: a template's menu maps outlet names to lists of items, e.g. default: [...]", where)
	}
	var out []fragment[menu.Item]
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i].Value
		path := where + ": menu." + key
		if err := node.CheckOutletName(path, key); err != nil {
			return nil, err
		}
		items, err := menu.Parse(n.Content[i+1], path)
		if err != nil {
			return nil, err
		}
		if err := refuseMenuMarks(items); err != nil {
			return nil, err
		}
		out = append(out, fragment[menu.Item]{outlet: node.OutletKey(key), entries: items})
	}
	return out, nil
}

func refuseMenuMarks(items []menu.Item) error {
	for _, it := range items {
		if _, ok := it.Outlet(); ok {
			return fmt.Errorf("%s: a template fills outlets; it cannot declare one", it.Path())
		}
		if err := refuseMenuMarks(it.Menu); err != nil {
			return err
		}
	}
	return nil
}

func parseStatusFragments(n *yaml.Node, where string) ([]fragment[look.StatusRule], error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: status: a template's status maps outlet names to lists of rules, e.g. default: [...]", where)
	}
	var out []fragment[look.StatusRule]
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i].Value
		path := where + ": status." + key
		if err := node.CheckOutletName(path, key); err != nil {
			return nil, err
		}
		rules, err := look.ParseStatus(n.Content[i+1], path)
		if err != nil {
			return nil, err
		}
		for _, r := range rules {
			_, isOutlet := r.Outlet()
			switch {
			case isOutlet:
				return nil, fmt.Errorf("%s: a template fills outlets; it cannot declare one", r.Path())
			case r.When == "":
				return nil, fmt.Errorf("%s: a rule with no when: would land ahead of the file's own rules and shadow every one of them", r.Path())
			}
		}
		out = append(out, fragment[look.StatusRule]{outlet: node.OutletKey(key), entries: rules})
	}
	return out, nil
}

// mark is an outlet a file declares, and where.
type mark struct{ name, path string }

func declare(marks []mark, m mark) ([]mark, error) {
	if slices.ContainsFunc(marks, func(p mark) bool { return p.name == m.name }) {
		return nil, fmt.Errorf("%s: %s is declared twice", m.path, node.OutletLabel(m.name))
	}
	return append(marks, m), nil
}

func declaresDefault(marks []mark) bool {
	return slices.ContainsFunc(marks, func(m mark) bool { return m.name == "" })
}

// group scopes every use's fragments and gathers them by the outlet they land
// at: their own if the file declares it, the default otherwise.
func group[T any](marks []mark, uses []Use, fragments func(Use) []fragment[T], scope func([]T, string) []T) (map[string][]T, error) {
	declared := map[string]bool{}
	for _, m := range marks {
		declared[m.name] = true
	}
	groups := map[string][]T{}
	var offered []string
	for _, u := range uses {
		for _, f := range fragments(u) {
			if name := cmp.Or(f.outlet, "default"); len(f.entries) > 0 && !slices.Contains(offered, name) {
				offered = append(offered, name)
			}
			at := f.outlet
			if !declared[at] {
				at = ""
			}
			groups[at] = append(groups[at], scope(f.entries, u.Name)...)
		}
	}
	for _, m := range marks {
		if m.name != "" && len(groups[m.name]) == 0 {
			fills := "the uses fill no outlets"
			switch {
			case len(uses) == 0:
				fills = "this file has no use: block"
			case len(offered) > 0:
				fills = "the uses fill " + strings.Join(offered, ", ")
			}
			return nil, fmt.Errorf("%s: no use fills %s; %s", m.path, node.OutletLabel(m.name), fills)
		}
	}
	return groups, nil
}

// PlaceMenu puts every use's menu fragments at the outlets the file declares.
// With no default declared, the default is the end of the menu. A submenu whose
// outlets nothing filled, with no more than separators beside them, would open
// onto nothing, so it is left out of placed and returned, without its outlets, in
// unfilled: what it says still has to be checked. Where its header: holds it is a
// label that opens nothing anyway, so placed keeps it for just then.
func PlaceMenu(items []menu.Item, uses []Use) (placed, unfilled []menu.Item, err error) {
	marks, err := menuMarks(items, nil, false)
	if err != nil {
		return nil, nil, err
	}
	groups, err := group(marks, uses, func(u Use) []fragment[menu.Item] { return u.menu }, scopeItems)
	if err != nil {
		return nil, nil, err
	}
	placed, _ = expandMenuOutlets(items, groups, &unfilled)
	if !declaresDefault(marks) {
		placed = append(placed, groups[""]...)
	}
	return placed, unfilled, nil
}

func menuMarks(items []menu.Item, marks []mark, underEach bool) ([]mark, error) {
	var err error
	for _, it := range items {
		outlet, isOutlet := it.Outlet()
		switch {
		case isOutlet && underEach:
			return nil, fmt.Errorf("%s: an outlet cannot sit under each:, which would repeat every use's items once per element", it.Path())
		case isOutlet:
			marks, err = declare(marks, mark{outlet, it.Path()})
		default:
			marks, err = menuMarks(it.Menu, marks, underEach || it.Each != "")
		}
		if err != nil {
			return nil, err
		}
	}
	return marks, nil
}

// expandMenuOutlets is items with each outlet replaced by its group. emptied
// reports an outlet with no group, or a submenu left out for want of one.
func expandMenuOutlets(items []menu.Item, groups map[string][]menu.Item, unfilled *[]menu.Item) (out []menu.Item, emptied bool) {
	if items == nil {
		return nil, false
	}
	out = make([]menu.Item, 0, len(items))
	for _, it := range items {
		if outlet, ok := it.Outlet(); ok {
			out = append(out, groups[outlet]...)
			emptied = emptied || onlySeparators(groups[outlet])
			continue
		}
		sub, subEmptied := expandMenuOutlets(it.Menu, groups, unfilled)
		it.Menu = sub
		if !subEmptied || !onlySeparators(sub) {
			out = append(out, it)
			continue
		}
		emptied = true
		*unfilled = append(*unfilled, it)
		if _, literal := node.LiteralBool(it.Look.Header); it.Look.Header != "" && !literal {
			it.Menu, it.Guard = nil, it.Look.Header
			out = append(out, it)
		}
	}
	return out, emptied
}

// onlySeparators reports items the running app would drop every one of.
func onlySeparators(items []menu.Item) bool {
	return !slices.ContainsFunc(items, func(it menu.Item) bool { return !it.Separator })
}

func scopeItems(items []menu.Item, scope string) []menu.Item {
	if items == nil {
		return nil
	}
	out := make([]menu.Item, len(items))
	for i, it := range items {
		it.Scope = scope
		it.Menu = scopeItems(it.Menu, scope)
		out[i] = it
	}
	return out
}

func scopeRules(rules []look.StatusRule, scope string) []look.StatusRule {
	out := slices.Clone(rules)
	for i := range out {
		out[i].Scope = scope
	}
	return out
}

// PlaceStatus is PlaceMenu for status rules. With no default declared, the
// default is the start of the list, where a use's rules can still match.
func PlaceStatus(rules []look.StatusRule, uses []Use) ([]look.StatusRule, error) {
	var marks []mark
	catchAll := false
	for _, r := range rules {
		var err error
		outlet, isOutlet := r.Outlet()
		switch {
		case isOutlet && catchAll:
			return nil, fmt.Errorf("%s: an outlet after a rule with no when: could never apply", r.Path())
		case isOutlet:
			marks, err = declare(marks, mark{outlet, r.Path()})
		case r.When == "":
			catchAll = true
		}
		if err != nil {
			return nil, err
		}
	}
	groups, err := group(marks, uses, func(u Use) []fragment[look.StatusRule] { return u.status }, scopeRules)
	if err != nil {
		return nil, err
	}
	var placed []look.StatusRule
	if !declaresDefault(marks) {
		placed = append(placed, groups[""]...)
	}
	for _, r := range rules {
		if outlet, ok := r.Outlet(); ok {
			placed = append(placed, groups[outlet]...)
			continue
		}
		placed = append(placed, r)
	}
	return placed, nil
}
