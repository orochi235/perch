package look

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Badges are the pills drawn beside a menu item's label. They are written out
// as a list, or named by an expression whose elements carry the same fields, so
// the data can decide how many a row gets.
type Badges struct {
	List []Badge
	Expr string
}

func (b Badges) IsZero() bool { return len(b.List) == 0 && b.Expr == "" }

// Badge is one pill: Symbol and Text in FG on a rounded patch of BG. Each takes
// {{ }} holes; a badge whose text and symbol both resolve to nothing is not drawn.
type Badge struct {
	Text   string
	Symbol string
	FG     string
	BG     string
	// At is BadgeStart, BadgeEnd, or a string whose holes resolve to one; what
	// resolves to neither is BadgeEnd.
	At string
	// Plain draws the text as a run of the label, in FG, with no pill and so
	// without BG.
	Plain Plain
}

// Plain is a badge's plain: Always, or a condition, or neither for a pill.
type Plain struct {
	Always bool
	When   string
}

// The sides of the label a badge can sit on.
const (
	BadgeEnd   = "end"
	BadgeStart = "start"
)

type rawBadge struct {
	Text   string    `yaml:"text"`
	Symbol string    `yaml:"symbol"`
	FG     string    `yaml:"fg"`
	BG     string    `yaml:"bg"`
	At     string    `yaml:"at"`
	Plain  yaml.Node `yaml:"plain"`
}

func ParseBadges(n *yaml.Node, path string) (Badges, error) {
	switch n.Kind {
	case 0:
		return Badges{}, nil
	case yaml.ScalarNode:
		expr := strings.TrimSpace(n.Value)
		if expr == "" {
			return Badges{}, fmt.Errorf("%s: want a list of badges, or an expression naming one", path)
		}
		// A {{ inside a CEL string is the author's own text, so only one that
		// CEL cannot read is a hole.
		if _, err := node.ParseCEL(expr); err != nil && strings.Contains(expr, "{{") {
			return Badges{}, fmt.Errorf("%s: a string here is an expression naming a list, so it takes no {{ }}; write it bare, as it.badges", path)
		}
		return Badges{Expr: expr}, nil
	case yaml.SequenceNode:
		out := make([]Badge, 0, len(n.Content))
		for i, c := range n.Content {
			b, err := parseBadge(c, fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return Badges{}, err
			}
			out = append(out, b)
		}
		return Badges{List: out}, nil
	}
	return Badges{}, fmt.Errorf("%s: want a list of {text, symbol, fg, bg, at}, or an expression naming one", path)
}

func parseBadge(n *yaml.Node, path string) (Badge, error) {
	if n.Kind != yaml.MappingNode {
		return Badge{}, fmt.Errorf("%s: want {text: <text>, symbol: <SF Symbol>, fg: <color>, bg: <color>, at: start|end}", path)
	}
	var raw rawBadge
	if err := node.Strict(n, &raw, path); err != nil {
		return Badge{}, err
	}
	if raw.Text == "" && raw.Symbol == "" {
		return Badge{}, fmt.Errorf("%s: needs text:, symbol:, or both", path)
	}
	if sym := node.ValueAt(n, "symbol"); sym != nil {
		if _, err := node.String(sym, path+".symbol"); err != nil {
			return Badge{}, err
		}
	}
	for key, c := range map[string]string{"fg": raw.FG, "bg": raw.BG} {
		if err := checkColor(c); err != nil {
			return Badge{}, fmt.Errorf("%s.%s: %w", path, key, err)
		}
	}
	plain, err := parsePlain(&raw.Plain, path+".plain")
	if err != nil {
		return Badge{}, err
	}
	if plain.Always && raw.BG != "" {
		return Badge{}, fmt.Errorf("%s.bg: a plain: badge is a run of text with no pill to fill", path)
	}
	if node.IsBlank(node.ValueAt(n, "at")) {
		return Badge{}, fmt.Errorf("%s.at: blank; leave it out to take the default, end", path)
	}
	at := raw.At
	switch {
	case at == "":
		at = BadgeEnd
	case at == BadgeEnd, at == BadgeStart, node.HasHole(at):
	default:
		return Badge{}, fmt.Errorf("%s.at: %q is neither start nor end", path, raw.At)
	}
	return Badge{Text: raw.Text, Symbol: raw.Symbol, FG: raw.FG, BG: raw.BG, At: at, Plain: plain}, nil
}

// parsePlain reads true or false, or a {{ }} hole holding a condition.
func parsePlain(n *yaml.Node, path string) (Plain, error) {
	if n.Kind == 0 {
		return Plain{}, nil
	}
	if n.Kind == yaml.ScalarNode && strings.Contains(n.Value, "{{") {
		expr, ok := node.SoleHole(n.Value)
		if !ok {
			return Plain{}, fmt.Errorf("%s: want true or false, or one {{ }} holding a condition, got %q", path, n.Value)
		}
		return Plain{When: expr}, nil
	}
	var p Plain
	err := node.Strict(n, &p.Always, path)
	return p, err
}
