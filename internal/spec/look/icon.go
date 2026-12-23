// Package look is what perch draws: icons, tints, badges, and the status rules
// that choose among them.
package look

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Icon is what the status item shows. An SF Symbol is a name macOS resolves and
// tints for the menu bar; an asset is a file the consuming repo drew itself,
// which macOS will not tint and which therefore carries its own color.
type Icon struct {
	Symbol string
	Asset  string
	// FG and BG color a menu item's symbol: the symbol drawn in FG on a rounded
	// patch of BG. Either may be empty; both empty is the usual template.
	FG string
	BG string
}

func (i Icon) IsZero() bool { return i.Symbol == "" && i.Asset == "" }

// Colored is a symbol drawn in its own colors rather than as a template.
func (i Icon) Colored() bool { return i.FG != "" || i.BG != "" }

// Templated is an icon whose name holds {{ }} holes, so it is known only once
// the app has polled. Nothing can check it at build: a name that resolves to no
// symbol or file draws no icon.
func (i Icon) Templated() bool { return strings.Contains(i.Symbol+i.Asset, "{{") }

// Icon names that vary are for menu items, where a missing one costs a picture
// beside a label. On the status item it would cost the whole status item.
type iconHoles bool

const (
	HolesRefused iconHoles = false
	HolesAllowed iconHoles = true
)

// rawIcon keeps each value as its node, as every raw struct here does: decoded,
// one written blank reads as one left out, and a number or boolean as a string.
type rawIcon struct {
	Asset  yaml.Node `yaml:"asset"`
	Symbol yaml.Node `yaml:"symbol"`
	FG     yaml.Node `yaml:"fg"`
	BG     yaml.Node `yaml:"bg"`
}

// written reports whether the file has the key n was read from, whatever it holds.
func written(n *yaml.Node) bool { return n.Kind != 0 }

// blank reports a key written with nothing in it.
func blank(n *yaml.Node) bool { return written(n) && node.IsBlank(n) }

// text reads a string that may be written empty, or "" for one left out. A null
// is refused: "" is how to write none.
func text(n *yaml.Node, path string) (string, error) {
	if node.IsNull(n) {
		return "", fmt.Errorf("%s: want a string, got nothing; write \"\" or leave the key out for none", path)
	}
	return node.String(n, path)
}

// colors reads the fg: and bg: of a symbol or a badge.
func colors(fg, bg *yaml.Node, path string) (f, b string, err error) {
	if f, err = color(fg, path+".fg"); err != nil {
		return "", "", err
	}
	b, err = color(bg, path+".bg")
	return f, b, err
}

func color(n *yaml.Node, path string) (string, error) {
	c, err := text(n, path)
	if err != nil {
		return "", err
	}
	if err := checkColor(c); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func ParseIcon(n *yaml.Node, path string, holes iconHoles) (Icon, error) {
	icon, err := parseIconName(n, path)
	if err != nil || holes == HolesAllowed {
		return icon, err
	}
	if icon.Symbol != "" && n.Kind == yaml.MappingNode {
		return Icon{}, fmt.Errorf("%s: {symbol: <name>} is for a menu item's icon; write the bare name here, and use tint: for color", path)
	}
	if icon.Templated() {
		return Icon{}, fmt.Errorf("%s: {{ }} holes are for a menu item's icon; the status item's has to be known at build", path)
	}
	return icon, nil
}

// parseIconName takes either form: a bare name is a symbol, because that is
// what every spec written before assets existed says.
func parseIconName(n *yaml.Node, path string) (Icon, error) {
	switch {
	case n == nil || n.Kind == 0:
		return Icon{}, nil
	case n.Kind == yaml.ScalarNode:
		if node.IsBlank(n) {
			return Icon{}, wantIcon(path)
		}
		s, err := node.String(n, path)
		return Icon{Symbol: s}, err
	case n.Kind == yaml.MappingNode:
		var raw rawIcon
		if err := node.Strict(n, &raw, path); err != nil {
			return Icon{}, err
		}
		switch {
		case written(&raw.Symbol) && written(&raw.Asset):
			return Icon{}, fmt.Errorf("%s: takes symbol: or asset:, not both", path)
		case !written(&raw.Symbol) && (written(&raw.FG) || written(&raw.BG)):
			return Icon{}, fmt.Errorf("%s: fg: and bg: color a symbol; an asset carries its own colors", path)
		case blank(&raw.Symbol), blank(&raw.Asset), !written(&raw.Symbol) && !written(&raw.Asset):
			return Icon{}, wantIcon(path)
		case written(&raw.Symbol):
			symbol, err := node.String(&raw.Symbol, path+".symbol")
			if err != nil {
				return Icon{}, err
			}
			fg, bg, err := colors(&raw.FG, &raw.BG, path)
			if err != nil {
				return Icon{}, err
			}
			return Icon{Symbol: symbol, FG: fg, BG: bg}, nil
		}
		asset, err := node.String(&raw.Asset, path+".asset")
		if err != nil {
			return Icon{}, err
		}
		// Only the literal text is checkable here; the runtime refuses a
		// resolved name that is not a bare file name.
		if err := checkAssetName(node.FillHoles(asset, "x")); err != nil {
			return Icon{}, fmt.Errorf("%s.asset: %w", path, err)
		}
		return Icon{Asset: asset}, nil
	}
	return Icon{}, wantIcon(path)
}

func wantIcon(path string) error {
	return fmt.Errorf("%s: want an SF Symbol name, {symbol: <name>, fg: <color>, bg: <color>}, or {asset: <file in menubar/Icons, without its extension>}", path)
}

// checkColor takes a tint's colors except #rrggbbaa: a patch behind a symbol has
// no bar to let through. A color with {{ }} holes is known only once the app
// polls, and one that resolves to nothing is drawn as no color.
func checkColor(c string) error {
	if c == "" || node.HasHole(c) {
		return nil
	}
	if (hexColor.MatchString(c) && len(c) == 7) || slices.Contains(SystemColors, c) {
		return nil
	}
	return fmt.Errorf("%q is neither #rrggbb nor one of %v", c, SystemColors)
}

// checkAssetName keeps the name a single file in one directory. It is
// interpolated into a path the bundler reads and the app loads, so a name that
// climbs out of menubar/Icons is refused here rather than resolved later.
func checkAssetName(name string) error {
	if name == "." || name == ".." || name == "" {
		return fmt.Errorf("%q is not a file name", name)
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_':
		default:
			return fmt.Errorf("%q: only letters, digits, - and _ (it names one file in menubar/Icons)", name)
		}
	}
	return nil
}
