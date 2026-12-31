// Package figure draws a menubar.yaml example for the docs site: the file, and
// the status item and menu the emitted app builds from it in each state.
package figure

import (
	"fmt"
	"html"
	"image"
	"regexp"
	"strings"

	"github.com/orochi235/perch/v2/internal/preview"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Art is the artwork a page's previews draw from.
type Art struct {
	Base  string                 // the page's link to the directory holding the artwork, up to the name
	Files map[string]image.Point // the size of each asset's <name>.png
	Dark  map[string]bool        // the assets that ship a <name>~dark.png too

	// ink is what a tint that hides the menu behind it has the menu drawn in,
	// or "" where the menu follows the reader's light or dark.
	ink string
}

// HTML draws what the emitted app decided: the status item in a menu
// bar, and the menu it opens, one tab per state the page declared.
func HTML(art Art, yaml string, frames []preview.Frame) string {
	var b strings.Builder
	b.WriteString(`<figure class="preview">`)
	b.WriteString(`<div class="file">` + `<pre><code class="yaml">` + HighlightYAML(yaml) + `</code></pre></div>`)
	b.WriteString(`<div class="built">`)

	if len(frames) > 1 {
		b.WriteString(`<div class="states">`)
		for i, f := range frames {
			b.WriteString(fmt.Sprintf(`<button type="button" class="state" aria-pressed="%t" data-frame="%d">%s</button>`,
				i == 0, i, html.EscapeString(f.State)))
		}
		b.WriteString(`</div>`)
	}

	for i, f := range frames {
		menuTint, menuStyle := "", ""
		menuArt := art
		if f.Face.Tint != nil && f.Face.Tint.Menu {
			_, menuStyle = tintAttrs(f.Face.Tint)
			menuTint = " menu-tinted"
			if menuArt.ink = tintInk(f.Face.Tint); menuArt.ink != "" {
				menuTint += " menu-opaque" + appearance(menuArt.ink)
			}
		}
		b.WriteString(fmt.Sprintf(`<div class="frame%s%s" data-frame="%d"%s>`, on(i == 0), menuTint, i, menuStyle))
		if len(frames) > 1 {
			// Its button names it, but a page whose script is blocked has no buttons.
			b.WriteString(`<p class="frame-state">` + html.EscapeString(f.State) + `</p>`)
		}
		b.WriteString(barHTML(art, f))
		b.WriteString(menuHTML(menuArt, f.Menu, f.Gutter))
		b.WriteString(`</div>`)
	}

	b.WriteString(`</div>`)
	if len(frames) == 1 {
		b.WriteString(`<figcaption>` + html.EscapeString(frames[0].State) + `</figcaption>`)
	}
	b.WriteString(`</figure>`)
	return b.String()
}

// appearance is the class that draws a menu light or dark whatever the reader's,
// as the app does under a tint that needs this ink: MenuGlass.appearance.
func appearance(ink string) string {
	if ink == whiteInk {
		return " menu-dark"
	}
	return " menu-light"
}

func on(first bool) string {
	if first {
		return " is-on"
	}
	return ""
}

func barHTML(art Art, f preview.Frame) string {
	var b strings.Builder
	tint, style := tintAttrs(f.Face.Tint)
	b.WriteString(`<div class="bar"><span class="statusitem` + dimmed(f.Face.Dim) + tint + `"` + style + `>`)
	wrapped := f.Face.Tint != nil && f.Face.Tint.Style == "chip" && f.Face.Tint.Wrap == "all"
	if wrapped {
		b.WriteString(`<span class="chip">`)
	}
	if f.Face.Tint != nil && f.Face.Tint.Style == "chip" {
		art.ink = tintInk(f.Face.Tint)
	}
	icon := iconHTML(art, f.Face.Icon)
	if f.Face.Tint != nil && f.Face.Tint.Style == "dot" && f.Face.Tint.Alpha > 0 {
		// An <img> has no ::after to draw the dot with.
		icon = `<span class="dotted">` + icon + `</span>`
	}
	b.WriteString(icon)
	if f.Face.Badge != "" {
		b.WriteString(`<span class="badge">` + html.EscapeString(f.Face.Badge) + `</span>`)
	}
	if wrapped {
		b.WriteString(`</span>`)
	}
	b.WriteString(`</span></div>`)
	return b.String()
}

func dimmed(dim bool) string {
	if dim {
		return " is-dim"
	}
	return ""
}

// iconHTML draws artwork as itself, in the variant the app would pick for what
// it is drawn on, and an SF Symbol as its look-alike with the real name on hover.
// Dark artwork is fitted in the shape of the light, whose size the app gives both.
func iconHTML(art Art, icon preview.Icon) string {
	if icon.Asset != "" {
		src := art.Base + html.EscapeString(icon.Asset)
		size := art.Files[icon.Asset]
		shape := fmt.Sprintf(` style="aspect-ratio: %d / %d"`, size.X, size.Y)
		switch {
		case !art.Dark[icon.Asset] || art.ink == blackInk:
		case art.ink == whiteInk:
			return fmt.Sprintf(`<img class="icon art" src="%s~dark.png" alt=""%s>`, src, shape)
		default:
			return fmt.Sprintf(`<picture class="icon art"><source media="(prefers-color-scheme: dark)" srcset="%s~dark.png"><img src="%s.png" alt=""%s></picture>`, src, src, shape)
		}
		return fmt.Sprintf(`<img class="icon art" src="%s.png" alt="">`, src)
	}
	svg, _ := symbolSVG(icon.Symbol)
	class := "icon symbol"
	if cssColor(icon.BG) != "" {
		class += " patch"
	}
	return fmt.Sprintf(`<span class="%s"%s title="SF Symbol: %s">%s</span>`,
		class, colorStyle(icon.FG, icon.BG), html.EscapeString(icon.Symbol), svg)
}

// colorStyle carries a per-item color, which is data, so it cannot be a class.
func colorStyle(fg, bg string) string {
	ink, patch := inkColors(fg, bg)
	var decls []string
	if ink != "" {
		decls = append(decls, "color: "+ink)
	}
	if patch != "" {
		decls = append(decls, "background: "+patch)
	}
	if len(decls) == 0 {
		return ""
	}
	return ` style="` + html.EscapeString(strings.Join(decls, "; ")) + `"`
}

// withBadges sets the pills beside an escaped title, on the side each names,
// with one space between parts and none around them, as the app does.
func withBadges(title string, badges []preview.Badge) string {
	var before, after []string
	for _, b := range badges {
		class, bg := "pill", b.BG
		switch {
		case b.Plain:
			class, bg = "run", "" // the app draws a plain run on no patch
		case cssColor(b.BG) == "":
			class += " outline"
		}
		glyph := ""
		if svg, ok := symbolSVG(b.Symbol); ok {
			class := "glyph"
			if b.Text != "" {
				class += " spaced" // CSS cannot see that text follows
			}
			glyph = `<span class="` + class + `" title="SF Symbol: ` + html.EscapeString(b.Symbol) + `">` + svg + `</span>`
		}
		pill := `<span class="` + class + `"` + colorStyle(b.FG, bg) + `>` + glyph + html.EscapeString(b.Text) + `</span>`
		if b.At == "start" {
			before = append(before, pill)
		} else {
			after = append(after, pill)
		}
	}
	parts := before
	if title != "" {
		parts = append(parts, title)
	}
	return strings.Join(append(parts, after...), " ")
}

func menuHTML(art Art, nodes []preview.Node, gutter *bool) string {
	var b strings.Builder
	b.WriteString(`<div class="menu` + guttered(gutter) + `">`)
	for _, n := range nodes {
		b.WriteString(nodeHTML(art, n))
	}
	if len(nodes) == 0 {
		b.WriteString(`<div class="row label"><span class="title">no items</span></div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// guttered is the class that keeps a checkmark column on every row of a menu,
// which each menu has unless its frame says otherwise.
func guttered(gutter *bool) string {
	if gutter != nil && !*gutter {
		return ""
	}
	return " gutter"
}

func nodeHTML(art Art, n preview.Node) string {
	if n.Separator {
		return `<div class="sep"></div>`
	}
	if n.Field != nil {
		tip := ""
		if n.Action != nil {
			tip = ` title="` + html.EscapeString(actionText(*n.Action)) + `"`
		}
		glass, _ := symbolSVG("magnifyingglass")
		return `<div class="row field"` + tip + `><span class="input"><span class="glass">` + glass + `</span>` + html.EscapeString(*n.Field) + `</span></div>`
	}
	title := `<span class="title">` + withBadges(html.EscapeString(n.Title), n.Badges) + `</span>`
	// A templated asset can name no file, and the app draws no icon for it.
	if n.Icon != nil {
		if _, ok := art.Files[n.Icon.Asset]; ok || n.Icon.Symbol != "" {
			title = iconHTML(art, *n.Icon) + title
		}
	}
	if n.On != nil {
		mark := ""
		if *n.On {
			mark = "✓"
		}
		title = `<span class="check">` + mark + `</span>` + title
	}
	if n.Key != "" {
		title += `<span class="key">` + html.EscapeString(n.Key) + `</span>`
	}
	if len(n.Items) > 0 {
		title += `<span class="chev">›</span>`
	}
	if n.Subtitle != "" {
		title += `<span class="subtitle">` + html.EscapeString(n.Subtitle) + `</span>`
	}
	look := lookAttrs(n)
	if opens(n) {
		var sub strings.Builder
		for _, item := range n.Items {
			sub.WriteString(nodeHTML(art, item))
		}
		return `<div class="row sub` + rowClass(n) + `" tabindex="0"` + look + `>` + title +
			`<div class="menu submenu` + guttered(n.Gutter) + `">` + sub.String() + `</div></div>`
	}
	if n.Action == nil || len(n.Items) > 0 {
		return `<div class="row` + rowClass(n) + `"` + look + `>` + title + `</div>`
	}
	return `<div class="row` + rowClass(n) + `"` + look + ` title="` + html.EscapeString(actionText(*n.Action)) + `">` + title + `</div>`
}

// live is whether a row can be used, which enabled: decides where it is set and
// whether the item acts or opens a submenu where it is not.
func live(n preview.Node) bool {
	if n.Enabled != nil {
		return *n.Enabled
	}
	return n.Action != nil || len(n.Items) > 0
}

// opens is whether a row has a submenu that shows. The app's menu never opens
// a disabled one, so its items are not drawn.
func opens(n preview.Node) bool { return len(n.Items) > 0 && live(n) }

// rowClass is how a row reads: a section header, live, or grayed out.
func rowClass(n preview.Node) string {
	switch {
	case n.Header:
		return " header"
	case !live(n):
		return " label"
	case len(n.Items) > 0:
		return ""
	}
	return " action"
}

// lookAttrs carries a row's size, weight and indent, which are per-item
// numbers and names that cannot each be a class. The size and weight are the
// title's alone, as in the app, where AppKit draws the rest of an item; the row
// has them for the icon beside the title, which is placed by its size.
func lookAttrs(n preview.Node) string {
	var decls []string
	if n.Size > 0 {
		decls = append(decls, fmt.Sprintf("--size: %gpx", n.Size)) // a point is drawn as a pixel
	}
	if w, ok := cssWeights[n.Weight]; ok {
		decls = append(decls, "--weight: "+w)
	}
	if n.Indent > 0 {
		decls = append(decls, fmt.Sprintf("--indent: %dpx", 10*n.Indent))
	}
	if len(decls) == 0 {
		return ""
	}
	return ` style="` + html.EscapeString(strings.Join(decls, "; ")) + `"`
}

var cssWeights = map[string]string{
	"ultralight": "100", "thin": "200", "light": "300", "regular": "400", "medium": "500",
	"semibold": "600", "bold": "700", "heavy": "800", "black": "900",
}

// actionText says what activating an item would do, which a picture of a menu
// otherwise cannot.
func actionText(a preview.Action) string {
	switch {
	case a.Quit:
		return "quits"
	case a.Refused != "" && a.Post != nil:
		return "sends nothing: " + a.Refused
	case a.Refused != "" && a.Open != nil:
		return "opens nothing: " + a.Refused
	case a.Refused != "":
		return "runs nothing: " + a.Refused
	case a.Open != nil:
		return "opens " + *a.Open
	case a.Post != nil && a.Post.Body == "":
		return "posts to " + a.Post.URL
	case a.Post != nil:
		return "posts " + a.Post.Body + " to " + a.Post.URL
	case a.Agent != nil:
		return a.Agent.Verb + "s " + a.Agent.Label
	case a.Window != "":
		return a.Window + "s the window"
	case a.Swift:
		return "runs the app's own Swift"
	default:
		return "runs " + commandLine(a.Run, a.Settings)
	}
}

// bareArg is an argument a shell would take as written.
var bareArg = regexp.MustCompile(`^[\pL\pN_@%+=:,./-]+$`)

// shellName is a variable a shell can set ahead of a command.
var shellName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// commandLine is argv as it would be typed in a shell, so each argument's ends
// show: quoted wherever a shell would read it as anything else. A variable set
// for the command keeps its name outside the quotes, or a shell would take it
// for the command; env sets one a shell has no way to name. Only the first
// settings strings may set one, as in the app.
func commandLine(argv []string, settings int) string {
	command := 0
	named := true
	for command < min(settings, len(argv)) && node.SetsVariable(argv[command]) {
		name, _, _ := strings.Cut(argv[command], "=")
		named = named && shellName.MatchString(name)
		command++
	}
	var words []string
	if !named {
		words = append(words, "env")
	}
	for i, arg := range argv {
		if name, value, ok := strings.Cut(arg, "="); ok && named && i < command {
			words = append(words, name+"="+quoted(value))
			continue
		}
		if name, _, ok := strings.Cut(arg, "="); ok && i == command && shellName.MatchString(name) {
			words = append(words, "'"+strings.ReplaceAll(arg, "'", `'\''`)+"'")
			continue
		}
		words = append(words, quoted(arg))
	}
	return strings.Join(words, " ")
}

// quoted is an argument as a shell needs it typed.
func quoted(arg string) string {
	if bareArg.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}
