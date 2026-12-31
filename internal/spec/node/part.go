package node

import (
	"strconv"
	"strings"

	"cel.dev/cel-go/common/types"
)

// part is a piece of a template: text known at build, or a hole whose value is
// known only once the app polls.
type part struct {
	text string
	hole bool
}

// templateParts splits s at its {{ }} holes. A hole that writes out a string, an
// int or a bool is the text it renders as, so it joins the text around it. They
// are parts and not one string because that text may hold a {{ of its own.
func templateParts(s string) []part {
	var out []part
	add := func(text string) {
		switch {
		case text == "":
		case len(out) > 0 && !out[len(out)-1].hole:
			out[len(out)-1].text += text
		default:
			out = append(out, part{text: text})
		}
	}
	for {
		before, expr, after, found := cutHole(s)
		add(before)
		if !found {
			return out
		}
		if text, ok := literalText(expr); ok {
			add(text)
		} else {
			out = append(out, part{hole: true})
		}
		s = after
	}
}

// literalText is what a hole holding expr renders as, when expr is a literal
// with one spelling. A double is not: Swift decides how one prints.
func literalText(expr string) (string, bool) {
	switch l := literal(strings.TrimSpace(expr)).(type) {
	case types.String:
		return string(l), true
	case types.Int:
		return strconv.FormatInt(int64(l), 10), true
	case types.Bool:
		return strconv.FormatBool(bool(l)), true
	}
	return "", false
}

// asWritten is s as the one part it is where {{ }} means nothing.
func asWritten(s string) []part { return []part{{text: s}} }

// isBlankText reports parts sure to render as nothing but whitespace.
func isBlankText(parts []part) bool {
	for _, p := range parts {
		if p.hole || strings.TrimSpace(p.text) != "" {
			return false
		}
	}
	return true
}

// textHas reports whether the known text of parts holds sub.
func textHas(parts []part, sub string) bool {
	for _, p := range parts {
		if !p.hole && strings.Contains(p.text, sub) {
			return true
		}
	}
	return false
}
