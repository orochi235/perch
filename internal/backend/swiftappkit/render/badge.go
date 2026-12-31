package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// itemBadges is the badges as a Swift [MenuBadge], or "" where the item sets none.
func itemBadges(b spec.Badges, e *celswift.Env, name func(string) string) (string, error) {
	if b.Expr != "" {
		return badgesFromExpr(b.Expr, e, name)
	}
	if len(b.List) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(b.List))
	for i, badge := range b.List {
		var fields []string
		for _, f := range []struct{ key, src string }{{"text", badge.Text}, {"symbol", badge.Symbol}, {"fg", badge.FG}, {"bg", badge.BG}, {"at", badge.At}} {
			lowered, err := e.LowerTemplate(f.src)
			if err != nil {
				return "", fmt.Errorf("[%d].%s: %w", i, f.key, err)
			}
			fields = append(fields, f.key+": "+lowered)
		}
		if badge.Plain != "" {
			plain, err := e.LowerCondition(badge.Plain)
			if err != nil {
				return "", fmt.Errorf("[%d].plain: %w", i, err)
			}
			fields = append(fields, "plain: "+plain)
		}
		parts = append(parts, "MenuBadge("+strings.Join(fields, ", ")+")")
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}

// badgesFromExpr maps a list's elements to badges. Each element is bound as it,
// so its fields are read the way any expression reads them; a declared shape
// may leave out any field but text.
func badgesFromExpr(src string, e *celswift.Env, name func(string) string) (string, error) {
	list, elem, err := e.LowerList(src)
	if err != nil {
		return "", fmt.Errorf("%w; badges: takes a list of {text, symbol, fg, bg, at}", err)
	}
	if elem.Kind != spec.TypeObject && elem.Kind != spec.TypeAny {
		return "", fmt.Errorf("%q: badges: needs a list of {text, symbol, fg, bg, at}, this is a list of %v", src, elem.Kind)
	}
	v := name("badge")
	inner := e.WithEach(elem, v)
	fields := make([]string, 0, 5)
	// The text can be a number, but the others are each a name, and no number
	// written as text is one.
	named := []spec.TypeKind{spec.TypeString, spec.TypeAny}
	for _, f := range []struct {
		key, must string
		kinds     []spec.TypeKind
	}{
		{"text", "a string or a number", append([]spec.TypeKind{spec.TypeInt, spec.TypeDouble}, named...)},
		{"symbol", "a string", named},
		{"fg", "a string", named},
		{"bg", "a string", named},
		{"at", "a string", named},
	} {
		key := f.key
		if elem.Kind == spec.TypeObject {
			t := fieldType(elem, key)
			if t == nil && key != "text" { // which it needs, and reading it says so
				continue
			}
			if t != nil && !slices.Contains(f.kinds, t.Kind) {
				return "", fmt.Errorf("%q: each badge's %s must be %s, and the shape declares it %v", src, key, f.must, t.Kind)
			}
		}
		lowered, err := inner.LowerText("it." + key)
		if err != nil {
			return "", fmt.Errorf("%q: each badge's %s: %w", src, key, err)
		}
		fields = append(fields, key+": "+lowered)
	}
	if elem.Kind == spec.TypeAny || fieldType(elem, "plain") != nil {
		plain, err := inner.LowerCondition("it.plain")
		if err != nil {
			return "", fmt.Errorf("%q: each badge's plain: %w", src, err)
		}
		fields = append(fields, "plain: "+plain)
	}
	return fmt.Sprintf("%s.map { %s in MenuBadge(%s) }", list, v, strings.Join(fields, ", ")), nil
}

// fieldType is the declared type of a field of t, or nil for one it leaves out.
func fieldType(t *spec.Type, name string) *spec.Type {
	for _, f := range t.Fields {
		if f.Name == name {
			return f.Type
		}
	}
	return nil
}
