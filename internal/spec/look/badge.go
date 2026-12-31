package look

import (
	"fmt"
	"strconv"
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
	// Plain is a condition, "" for never: while it holds, the text is drawn as
	// a run of the label, in FG, with no pill and so no BG.
	Plain string
}

// The sides of the label a badge can sit on.
const (
	BadgeEnd   = "end"
	BadgeStart = "start"
)

// newlines are the characters Swift's isNewline takes, which the app leaves out of
// a badge.
const newlines = "\n\r\v\f\u0085\u2028\u2029"

type rawBadge struct {
	Text   yaml.Node `yaml:"text"`
	Symbol yaml.Node `yaml:"symbol"`
	FG     yaml.Node `yaml:"fg"`
	BG     yaml.Node `yaml:"bg"`
	At     yaml.Node `yaml:"at"`
	Plain  yaml.Node `yaml:"plain"`
}

func ParseBadges(n *yaml.Node, path string) (Badges, error) {
	switch n.Kind {
	case 0:
		return Badges{}, nil
	case yaml.ScalarNode:
		if node.IsBlank(n) {
			return Badges{}, fmt.Errorf("%s: want a list of badges, or an expression naming one", path)
		}
		expr, err := node.String(n, path)
		if err != nil {
			return Badges{}, err
		}
		expr = strings.TrimSpace(expr)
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
	label, err := node.String(&raw.Text, path+".text")
	if err != nil {
		return Badge{}, err
	}
	symbol, err := node.String(&raw.Symbol, path+".symbol")
	if err != nil {
		return Badge{}, err
	}
	if symbol == "" && strings.Trim(label, newlines) == "" {
		if label != "" {
			return Badge{}, fmt.Errorf("%s: text: is only line breaks, which draw nothing", path)
		}
		return Badge{}, fmt.Errorf("%s: needs text:, symbol:, or both", path)
	}
	fg, bg, err := colors(&raw.FG, &raw.BG, path)
	if err != nil {
		return Badge{}, err
	}
	plain, err := parsePlain(&raw.Plain, path+".plain")
	if err != nil {
		return Badge{}, err
	}
	// {{true}} is a condition like any other, and those may sit beside a bg.
	if plain == "true" && raw.Plain.ShortTag() == "!!bool" && bg != "" {
		return Badge{}, fmt.Errorf("%s.bg: a plain: badge is a run of text with no pill to fill", path)
	}
	if blank(&raw.At) {
		return Badge{}, fmt.Errorf("%s.at: blank; leave it out to take the default, end", path)
	}
	at, err := node.String(&raw.At, path+".at")
	if err != nil {
		return Badge{}, err
	}
	switch {
	case at == "":
		at = BadgeEnd
	case at == BadgeEnd, at == BadgeStart, node.HasHole(at):
	default:
		return Badge{}, fmt.Errorf("%s.at: %q is neither start nor end", path, at)
	}
	return Badge{Text: label, Symbol: symbol, FG: fg, BG: bg, At: at, Plain: plain}, nil
}

// parsePlain reads plain: as a condition: "" for one that is off or left out.
func parsePlain(n *yaml.Node, path string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if n.ShortTag() == "!!bool" {
		on, err := node.Bool(n, path)
		if on {
			return "true", err
		}
		return "", err
	}
	got := "a list or mapping"
	switch {
	case node.IsNull(n):
		got = "nothing"
	case n.Kind == yaml.ScalarNode:
		got = strconv.Quote(n.Value)
		if expr, ok := node.SoleHole(n.Value); ok {
			return expr, nil
		}
	}
	return "", fmt.Errorf("%s: want true, false, or a condition in one {{ }} hole, got %s", path, got)
}
