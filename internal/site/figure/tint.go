package figure

import (
	"fmt"
	"html"
	"math"
	"strconv"

	"github.com/orochi235/perch/v2/internal/preview"
)

// systemCSS is each system color as macOS draws it on a light menu bar. The
// app's own are dynamic; a page shows the one appearance.
var systemCSS = map[string]string{
	"red": "#ff3b30", "orange": "#ff9500", "yellow": "#ffcc00", "green": "#34c759",
	"mint": "#00c7be", "teal": "#30b0c7", "cyan": "#32ade6", "blue": "#007aff",
	"indigo": "#5856d6", "purple": "#af52de", "pink": "#ff2d55", "brown": "#a2845e",
	"gray": "#8e8e93",
}

// coversBar is the opacity at which a tint hides what is behind it, so what is
// drawn on it takes its own ink: Tint.coversBar in the app.
const coversBar = 0.6

const (
	whiteInk = "#fff"
	blackInk = "#000"
)

// tintInk is what is drawn on a tint that covers what is behind it, or "" on a
// fainter one. The app gives a menu of white ink the dark appearance and one of
// black ink the light: MenuGlass.appearance.
func tintInk(t *preview.Tint) string {
	if t.Alpha < coversBar {
		return ""
	}
	return inkOn(tintHex(t))
}

// tintHex is a tint's color as #rrggbb.
func tintHex(t *preview.Tint) string {
	if css, ok := systemCSS[t.Color]; ok {
		return css
	}
	return t.Color
}

// tintAttrs are the classes and the colors a tinted status item carries. The
// colors are data, so they ride in custom properties rather than a class per
// hue: --tint, --tint-ink where the tint is opaque enough to need one, and
// --tint-stroke where a glyph or an accent is less than fully tinted.
func tintAttrs(t *preview.Tint) (classes, style string) {
	if t == nil {
		return "", ""
	}
	v, _ := strconv.ParseUint(tintHex(t)[1:], 16, 32)
	rgba := fmt.Sprintf("rgba(%d, %d, %d, %s)", v>>16, v>>8&0xff, v&0xff, strconv.FormatFloat(t.Alpha, 'f', 3, 64))
	classes = " is-tinted tint-" + t.Style
	if t.Style == "dot" {
		classes += " dot-" + t.Size + " at-" + t.Corner
	}
	decls := "--tint: " + rgba
	if ink := tintInk(t); ink != "" {
		decls += "; --tint-ink: " + ink
	}
	if t.Alpha < 1 && (t.Style == "glyph" || t.Style == "accent") {
		// The strokes are all there is of the icon: Tint.stroke in the app.
		decls += fmt.Sprintf("; --tint-stroke: color-mix(in srgb, rgb(%d, %d, %d) %s%%, var(--ink))",
			v>>16, v>>8&0xff, v&0xff, strconv.FormatFloat(t.Alpha*100, 'f', 1, 64))
	}
	return classes, ` style="` + html.EscapeString(decls) + `"`
}

// cssColor is a menu icon's or badge's fg or bg as CSS, or "" where it names nothing.
func cssColor(c string) string {
	if css, ok := systemCSS[c]; ok {
		return css
	}
	if len(c) != 7 || c[0] != '#' {
		return ""
	}
	if _, err := strconv.ParseUint(c[1:], 16, 32); err != nil {
		return ""
	}
	return c
}

// inkColors are the CSS colors a symbol or badge is drawn in: fg as given, or
// with only bg, white or black, whichever reads on it, as the app draws them.
func inkColors(fg, bg string) (ink, patch string) {
	ink, patch = cssColor(fg), cssColor(bg)
	if ink == "" && patch != "" {
		ink = inkOn(patch)
	}
	return ink, patch
}

// inkOn is white or black, whichever has the higher WCAG contrast against a
// #rrggbb color: Tint.ink(on:) in the app.
func inkOn(hex string) string {
	v, _ := strconv.ParseUint(hex[1:], 16, 32)
	linear := func(c uint64) float64 {
		s := float64(c&0xff) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(v>>16) + 0.7152*linear(v>>8) + 0.0722*linear(v)
	if 1.05/(luminance+0.05) > (luminance+0.05)/0.05 {
		return whiteInk
	}
	return blackInk
}
