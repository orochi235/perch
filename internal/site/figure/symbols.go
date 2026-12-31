package figure

import (
	"embed"
	"regexp"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/preview"
)

// symbols holds a Lucide look-alike for every SF Symbol a page's previews draw,
// named <sf symbol>.svg. SF Symbols are licensed for apps on Apple's platforms,
// so a web page draws a stand-in and names the real one. Where the SF Symbol has
// a secondary layer, which is what it draws in the second of two palette
// colors, the strokes standing in for it carry class="secondary", for site.css
// to tint as the app does.
//
//go:embed symbols/*.svg
var symbols embed.FS

var svgComment = regexp.MustCompile(`(?s)<!--.*?-->`)

func symbolSVG(name string) (string, bool) {
	b, err := symbols.ReadFile("symbols/" + name + ".svg")
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(svgComment.ReplaceAllString(string(b), "")), true
}

// MissingSymbols is every symbol the frames draw that has no look-alike, which
// fails the build rather than drawing a blank. A menu's icons and badges come
// without the names AppKit does not know, since the app draws nothing for one;
// the status item's icon is never templated, so an unknown name there is a
// mistake, and is one of these.
func MissingSymbols(frames []preview.Frame) []string {
	var out []string
	noteName := func(name string) {
		if name == "" {
			return
		}
		if _, ok := symbolSVG(name); !ok && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	note := func(i *preview.Icon) {
		if i != nil {
			noteName(i.Symbol)
		}
	}
	var walk func([]preview.Node)
	walk = func(nodes []preview.Node) {
		for _, n := range nodes {
			note(n.Icon)
			for _, b := range n.Badges {
				noteName(b.Symbol)
			}
			if opens(n) {
				walk(n.Items)
			}
		}
	}
	for _, f := range frames {
		note(&f.Face.Icon)
		walk(f.Menu)
	}
	return out
}
