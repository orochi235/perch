package look

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Tint colors the status item so that one app can be told from another in a
// crowded menu bar. A tinted icon is no longer a template, so it is drawn the
// same whether the bar is light or dark; the styles that keep most of the
// glyph in the bar's own text color read on both.
type Tint struct {
	// Color is a SystemColors name or #rrggbb, as written.
	Color string
	// Alpha is the color's opacity: from #rrggbbaa, otherwise the style's own.
	Alpha float64
	// Opacity, when set, replaces Alpha: a CEL expression giving a number,
	// so the strength of the color can carry a status.
	Opacity string
	Style   TintStyle
	Size    TintSize
	Corner  TintCorner
	Wrap    TintWrap
	// Menu tints the dropdown's glass as well as the status item.
	Menu bool
}

func (t Tint) IsZero() bool { return t.Color == "" }

type TintStyle string

const (
	// TintGlyph colors the whole symbol, its secondary layers fainter.
	TintGlyph TintStyle = "glyph"
	// TintAccent colors a symbol's secondary layer and leaves the rest in
	// the bar's text color.
	TintAccent TintStyle = "accent"
	// TintDot draws a dot on one corner of the icon.
	TintDot TintStyle = "dot"
	// TintChip draws the icon on a faint rounded patch of the color.
	TintChip TintStyle = "chip"
)

var tintStyles = []TintStyle{TintDot, TintGlyph, TintAccent, TintChip}

// SymbolOnly is a style that recolors a symbol's layers, which artwork does
// not have.
func (s TintStyle) SymbolOnly() bool { return s == TintGlyph || s == TintAccent }

type TintSize string

var tintSizes = []TintSize{"small", "medium", "large"}

type TintCorner string

var tintCorners = []TintCorner{"bottom-right", "bottom-left", "top-right", "top-left"}

// TintWrap is what a chip's patch covers: the icon alone, or the badge too.
type TintWrap string

var tintWraps = []TintWrap{"icon", "all"}

// SystemColors are the names a tint takes besides a hex code. Each is one of
// macOS's system colors, which shift between the light and dark menu bar.
var SystemColors = []string{
	"red", "orange", "yellow", "green", "mint", "teal", "cyan",
	"blue", "indigo", "purple", "pink", "brown", "gray",
}

// ChipAlpha is how strongly a chip shows a color given without its own alpha:
// at full strength the patch would bury the glyph on it.
const ChipAlpha = 0.35

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$`)

type rawTint struct {
	Color  yaml.Node `yaml:"color"`
	Style  yaml.Node `yaml:"style"`
	Size   yaml.Node `yaml:"size"`
	Corner yaml.Node `yaml:"corner"`
	Wrap   yaml.Node `yaml:"wrap"`
	Menu   yaml.Node `yaml:"menu"`
	// Opacity is a number or a CEL expression, so it is read as either.
	Opacity yaml.Node `yaml:"opacity"`
}

// ParseTint takes a color alone, which draws a dot, or a mapping that picks
// the style.
func ParseTint(n *yaml.Node, path string) (Tint, error) {
	var raw rawTint
	colorAt := path + ".color"
	switch {
	case n == nil || n.Kind == 0:
		return Tint{}, nil
	case n.Kind == yaml.ScalarNode:
		raw.Color, colorAt = *n, path
	case n.Kind == yaml.MappingNode:
		if err := node.Strict(n, &raw, path); err != nil {
			return Tint{}, err
		}
	default:
		return Tint{}, fmt.Errorf("%s: want a color, or {color: <color>, style: <style>}", path)
	}

	color, err := node.String(&raw.Color, colorAt)
	if err != nil {
		return Tint{}, err
	}
	var style, size, corner, wrap string
	for _, f := range []struct {
		key  string
		n    *yaml.Node
		into *string
	}{{"style", &raw.Style, &style}, {"size", &raw.Size, &size}, {"corner", &raw.Corner, &corner}, {"wrap", &raw.Wrap, &wrap}} {
		if blank(f.n) {
			return Tint{}, fmt.Errorf("%s.%s: blank; leave it out to take the default", path, f.key)
		}
		if *f.into, err = node.String(f.n, path+"."+f.key); err != nil {
			return Tint{}, err
		}
	}
	menu, err := node.Bool(&raw.Menu, path+".menu")
	if err != nil {
		return Tint{}, err
	}

	t := Tint{Color: color, Alpha: 1, Style: TintDot, Size: "small", Corner: "bottom-right", Wrap: "icon", Menu: menu}
	if style != "" {
		t.Style = TintStyle(style)
	}
	if !slices.Contains(tintStyles, t.Style) {
		return Tint{}, fmt.Errorf("%s.style: %q is not one of %v", path, style, tintStyles)
	}
	if t.Style == TintChip {
		t.Alpha = ChipAlpha
	}
	switch {
	case color == "":
		return Tint{}, fmt.Errorf("%s.color: required (#rrggbb, or one of %v)", path, SystemColors)
	case hexColor.MatchString(color):
		if len(color) == 9 {
			a, _ := strconv.ParseUint(color[7:], 16, 8)
			t.Color, t.Alpha = color[:7], float64(a)/255
		}
	case !slices.Contains(SystemColors, color):
		return Tint{}, fmt.Errorf("%s.color: %q is neither #rrggbb, #rrggbbaa, nor one of %v", path, color, SystemColors)
	}
	if size != "" || corner != "" {
		if t.Style != TintDot {
			return Tint{}, fmt.Errorf("%s: size: and corner: place a dot; style %s has none", path, t.Style)
		}
	}
	if size != "" {
		t.Size = TintSize(size)
		if !slices.Contains(tintSizes, t.Size) {
			return Tint{}, fmt.Errorf("%s.size: %q is not one of %v", path, size, tintSizes)
		}
	}
	if corner != "" {
		t.Corner = TintCorner(corner)
		if !slices.Contains(tintCorners, t.Corner) {
			return Tint{}, fmt.Errorf("%s.corner: %q is not one of %v", path, corner, tintCorners)
		}
	}
	if raw.Opacity.Kind != 0 {
		if len(color) == 9 {
			return Tint{}, fmt.Errorf("%s: opacity: and a #rrggbbaa color both set the opacity; give one", path)
		}
		if raw.Opacity.Kind != yaml.ScalarNode || raw.Opacity.ShortTag() == "!!bool" || node.IsBlank(&raw.Opacity) {
			return Tint{}, fmt.Errorf("%s.opacity: want a number from 0 to 1, or a CEL expression giving one", path)
		}
		t.Opacity = raw.Opacity.Value
		if f, ok := node.LiteralNumber(t.Opacity); ok {
			if err := node.Finite(path+".opacity", f); err != nil {
				return Tint{}, err
			}
			if f < 0 || f > 1 {
				return Tint{}, fmt.Errorf("%s.opacity: %v is outside 0 to 1", path, f)
			}
			t.Alpha, t.Opacity = f, ""
		}
	}
	if wrap != "" {
		if t.Style != TintChip {
			return Tint{}, fmt.Errorf("%s: wrap: says what a chip covers; style %s has none", path, t.Style)
		}
		t.Wrap = TintWrap(wrap)
		if !slices.Contains(tintWraps, t.Wrap) {
			return Tint{}, fmt.Errorf("%s.wrap: %q is not one of %v", path, wrap, tintWraps)
		}
	}
	return t, nil
}

// CheckTint refuses a style that has nothing to recolor: artwork has no layers.
func CheckTint(icon Icon, t Tint, path string) error {
	if icon.Asset != "" && t.Style.SymbolOnly() {
		return fmt.Errorf("%s: tint style %s recolors an SF Symbol's layers, and {asset: %s} is artwork; use dot or chip", path, t.Style, icon.Asset)
	}
	return nil
}
