package figure

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/preview"
)

func TestHighlightMarksKeysStringsAndComments(t *testing.T) {
	got := HighlightYAML("# a note\napp:\n  name: \"fleet\"\n  interval: 5s\n")
	for _, want := range []string{
		`<span class="c"># a note</span>`,
		`<span class="k">app</span>`,
		`<span class="s">&#34;fleet&#34;</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
}

func TestHighlightEscapesWhatItDoesNotColor(t *testing.T) {
	if got := HighlightYAML("text: a <b> & c"); strings.Contains(got, "<b>") {
		t.Errorf("unescaped markup: %s", got)
	}
}

// Text inside a scalar is the reader's, whatever YAML it resembles.
func TestHighlightColorsNothingInsideAScalar(t *testing.T) {
	key := func(k string) string { return `<span class="k">` + k + `</span><span class="p">:</span>` }
	comment := ` <span class="c"># note</span>`
	for _, c := range []struct{ name, src, want string }{
		{"an escaped quote", `text: "Say \"hi\" #1" # note`, key("text") + ` <span class="s">&#34;Say \&#34;hi\&#34; #1&#34;</span>` + comment},
		{"a doubled apostrophe", `text: 'it''s #1' # note`, key("text") + ` <span class="s">&#39;it&#39;&#39;s #1&#39;</span>` + comment},
		{"an apostrophe", `text: What's new # note`, key("text") + ` What&#39;s new` + comment},
		{"a URL", `http: https://example.com`, key("http") + ` https://example.com`},
		{"a URL in a flow mapping", `{open: http://localhost:8080}`, `<span class="p">{</span>` + key("open") + ` http://localhost:8080<span class="p">}</span>`},
		{"a block scalar", "- text: |- # note\n    Status: ready\n\n    # one\n  open: x", `<span class="p">-</span> ` + key("text") + ` |-` + comment + "\n    Status: ready\n\n    # one\n  " + key("open") + ` x`},
		{"a string over two lines", "text: \"a\n  b: c\"\nopen: x", key("text") + ` <span class="s">&#34;a</span>` + "\n" + `<span class="s">  b: c&#34;</span>` + "\n" + key("open") + ` x`},
		{"a plain scalar over two lines", "text: a\n  'b' c\nopen: x", key("text") + " a\n  &#39;b&#39; c\n" + key("open") + ` x`},
	} {
		if got := HighlightYAML(c.src); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// The two-layer symbols are those AppKit draws in both of two palette colors. A
// stand-in copied fresh from Lucide has lost its marks.
func TestStandInsMarkASecondaryLayerWhereTheSymbolHasOne(t *testing.T) {
	layered := []string{
		"arrow.up.circle", "bolt.horizontal.circle", "checkmark.circle", "exclamationmark.icloud",
		"exclamationmark.triangle", "externaldrive.badge.xmark", "macwindow", "pencil.circle",
		"questionmark.circle", "xmark.circle", "xmark.octagon",
	}
	files, err := symbols.ReadDir("symbols")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".svg")
		svg, _ := symbolSVG(name)
		if got, want := strings.Contains(svg, `class="secondary"`), slices.Contains(layered, name); got != want {
			t.Errorf("%s: has a secondary layer = %t, want %t", name, got, want)
		}
	}
}

// A symbol with no look-alike would draw as a blank, so it fails the build.
func TestMissingSymbolsNamesOnlyTheUndrawn(t *testing.T) {
	frames := []preview.Frame{{
		Face: preview.Face{Icon: preview.Icon{Symbol: "gearshape"}},
		Menu: []preview.Node{
			{Title: "a", Icon: &preview.Icon{Symbol: "no.such.symbol"}},
			{Title: "b", Icon: &preview.Icon{Symbol: ""}},
			{Title: "c", Items: []preview.Node{{Title: "d", Icon: &preview.Icon{Symbol: "also.missing"}}}},
			{Title: "e", Enabled: new(bool), Items: []preview.Node{{Title: "f", Icon: &preview.Icon{Symbol: "never.drawn"}}}},
		},
	}}
	got := MissingSymbols(frames)
	if len(got) != 2 || got[0] != "no.such.symbol" || got[1] != "also.missing" {
		t.Errorf("MissingSymbols = %v, want [no.such.symbol also.missing]", got)
	}
}

func TestMenuDrawsAFieldAsASearchRow(t *testing.T) {
	placeholder := "Search"
	target := "x"
	got := nodeHTML(Art{}, preview.Node{Field: &placeholder, Action: &preview.Action{Open: &target}})
	if !strings.Contains(got, `class="row field" title="opens x"`) || !strings.Contains(got, ">Search<") {
		t.Errorf("got %s", got)
	}
	placeholder = ""
	if got := nodeHTML(Art{}, preview.Node{Field: &placeholder}); !strings.Contains(got, `class="row field"`) || !strings.Contains(got, "<svg") {
		t.Errorf("a field with no placeholder drew as %s", got)
	}
}

func TestADisabledSubmenuDoesNotOpen(t *testing.T) {
	off := false
	got := nodeHTML(Art{}, preview.Node{Title: "Jobs", Enabled: &off, Items: []preview.Node{{Title: "Logs"}}})
	if !strings.Contains(got, `class="row label"`) || strings.Contains(got, "tabindex") || strings.Contains(got, "Logs") {
		t.Errorf("got %s", got)
	}
}

func TestAMenuKeepsACheckmarkColumnUnlessItsGutterIsOff(t *testing.T) {
	off := false
	inner := []preview.Node{{Title: "Logs"}}
	for _, c := range []struct {
		name string
		got  string
		want string
	}{
		{"a menu", menuHTML(Art{}, inner, nil), `<div class="menu gutter">`},
		{"a menu with gutter: false", menuHTML(Art{}, inner, &off), `<div class="menu">`},
		{"a submenu", nodeHTML(Art{}, preview.Node{Items: inner}), `<div class="menu submenu gutter">`},
		{"a submenu with gutter: false", nodeHTML(Art{}, preview.Node{Items: inner, Gutter: &off}), `<div class="menu submenu">`},
	} {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("%s: missing %s in %s", c.name, c.want, c.got)
		}
	}
}

// The app sets a size and weight on the title alone, so the row only hands them to
// what the stylesheet draws by them.
func TestARowHandsItsTitleItsLook(t *testing.T) {
	on := true
	got := nodeHTML(Art{}, preview.Node{Title: "Big", On: &on, Size: 32, Weight: "bold", Indent: 1})
	if want := `<div class="row label" style="--size: 32px; --weight: 700; --indent: 10px">`; !strings.HasPrefix(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestStateButtonsSayWhichIsShown(t *testing.T) {
	got := HTML(Art{}, "", []preview.Frame{{State: "up"}, {State: "down"}})
	for _, want := range []string{`aria-pressed="true" data-frame="0">up<`, `aria-pressed="false" data-frame="1">down<`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
}

func TestEachOfSeveralFramesNamesItsState(t *testing.T) {
	got := HTML(Art{}, "", []preview.Frame{{State: "up"}, {State: "down"}})
	for _, want := range []string{`data-frame="0"><p class="frame-state">up</p>`, `data-frame="1"><p class="frame-state">down</p>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
	if one := HTML(Art{}, "", []preview.Frame{{State: "up"}}); strings.Contains(one, "frame-state") {
		t.Errorf("a lone frame is named twice, by its caption too:\n%s", one)
	}
}

// White ink at 0.6 of its tint is on whatever the menu under it is.
func TestAnOpaqueTintSettlesTheMenusAppearance(t *testing.T) {
	for _, c := range []struct {
		color string
		alpha float64
		want  string
	}{{"#707070", 0.6, "menu-tinted menu-opaque menu-dark"}, {"yellow", 0.6, "menu-tinted menu-opaque menu-light"}, {"#707070", 0.5, "menu-tinted"}} {
		got := HTML(Art{}, "", []preview.Frame{{Face: preview.Face{Tint: &preview.Tint{Color: c.color, Alpha: c.alpha, Style: "chip", Menu: true}}}})
		if !strings.Contains(got, `<div class="frame is-on `+c.want+`" `) {
			t.Errorf("%s at %v: want a frame that is %s in %s", c.color, c.alpha, c.want, got)
		}
	}
}

func TestADotIsDrawnOnArtwork(t *testing.T) {
	got := barHTML(Art{}, preview.Frame{Face: preview.Face{Icon: preview.Icon{Asset: "wall"}, Tint: &preview.Tint{Color: "teal", Alpha: 1, Style: "dot", Size: "small", Corner: "top-left"}}})
	if !strings.Contains(got, `<span class="dotted"><img `) {
		t.Errorf("the image has no element around it to carry the dot: %s", got)
	}
}

// The app cuts a gap in the icon only for a dot that shows.
func TestADotAtNoOpacityLeavesTheIconWhole(t *testing.T) {
	got := barHTML(Art{}, preview.Frame{Face: preview.Face{Icon: preview.Icon{Symbol: "circle"}, Tint: &preview.Tint{Color: "teal", Style: "dot", Size: "small", Corner: "top-left"}}})
	if strings.Contains(got, `class="dotted"`) {
		t.Errorf("a clear dot is still drawn: %s", got)
	}
}

// A glyph's strokes are all there is of its icon, so a faint one is mixed with
// the bar's text color rather than faded out.
func TestAFaintGlyphIsMixedWithTheInk(t *testing.T) {
	const mix = "--tint-stroke: color-mix(in srgb, rgb(255, 0, 0) 25.0%, var(--ink))"
	for _, c := range []struct {
		style string
		alpha float64
		want  bool
	}{{"glyph", 0.25, true}, {"accent", 0.25, true}, {"glyph", 1, false}, {"dot", 0.25, false}, {"chip", 0.25, false}} {
		_, style := tintAttrs(&preview.Tint{Color: "#ff0000", Alpha: c.alpha, Style: c.style})
		if strings.Contains(style, mix) != c.want || strings.Contains(style, "--tint-stroke") != c.want {
			t.Errorf("%s at %v: want a mixed stroke = %t in %s", c.style, c.alpha, c.want, style)
		}
	}
}

func TestAnOpaqueTintCarriesTheInkThatReadsOnIt(t *testing.T) {
	for _, c := range []struct {
		color string
		alpha float64
		ink   string
		menu  string // the appearance the app gives the menu
	}{{"#000000", 1, "#fff", " menu-opaque menu-dark"}, {"#777777", 0.6, "#000", " menu-opaque menu-light"}, {"#000000", 0.59, "", ""}} {
		face := preview.Face{Tint: &preview.Tint{Color: c.color, Alpha: c.alpha, Style: "chip", Wrap: "all", Menu: true}}
		got := HTML(Art{}, "", []preview.Frame{{Face: face}})
		want := 0
		if c.ink != "" {
			want = 2 // the status item and the menu
		}
		if n := strings.Count(got, "--tint-ink: "+c.ink); n != want || !strings.Contains(got, `class="frame is-on menu-tinted`+c.menu+`"`) {
			t.Errorf("%s at %v: want ink %q on the status item and menu:\n%s", c.color, c.alpha, c.ink, got)
		}
	}
}

// An expression can give any text, and the app draws an outline for what is no color.
func TestABadgeColorThatNamesNothingIsLeftOut(t *testing.T) {
	want := `<span class="pill outline">3</span>`
	if got := withBadges("", []preview.Badge{{Text: "3", BG: "#zzzzzz"}}); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestAPlainBadgeHasNoPatch(t *testing.T) {
	want := `<span class="run">3</span>`
	if got := withBadges("", []preview.Badge{{Text: "3", BG: "red", Plain: true}}); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestBadgesAndTheLabelHaveOneSpaceBetweenThem(t *testing.T) {
	badges := []preview.Badge{{Text: "a", At: "start", Plain: true}, {Text: "b", At: "start"}, {Text: "c"}, {Text: "d", Plain: true}}
	before := `<span class="run">a</span> <span class="pill outline">b</span>`
	after := `<span class="pill outline">c</span> <span class="run">d</span>`
	for title, want := range map[string]string{
		"Deploy": before + " Deploy " + after,
		"":       before + " " + after,
	} {
		if got := withBadges(title, badges); got != want {
			t.Errorf("title %q: got %s, want %s", title, got, want)
		}
	}
}

func TestAWindowItemSaysWhatItDoes(t *testing.T) {
	if got := actionText(preview.Action{Window: "open"}); got != "opens the window" {
		t.Errorf("window: open says %q", got)
	}
}

func TestAnActionTheAppRefusesSaysWhy(t *testing.T) {
	target := ""
	for want, a := range map[string]preview.Action{
		"opens nothing: The target is empty.": {Open: &target, Refused: "The target is empty."},
		"sends nothing: Not a URL.":           {Post: &preview.Post{URL: "x"}, Refused: "Not a URL."},
		"runs nothing: No command.":           {Run: []string{"A=b"}, Refused: "No command."},
	} {
		if got := actionText(a); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestAPostWithNoBodySaysOnlyWhereItGoes(t *testing.T) {
	for body, want := range map[string]string{"": "posts to http://x/a", "{}": "posts {} to http://x/a"} {
		if got := actionText(preview.Action{Post: &preview.Post{URL: "http://x/a", Body: body}}); got != want {
			t.Errorf("body %q: got %q, want %q", body, got, want)
		}
	}
}

func TestASwiftItemSaysItRunsTheAppsOwn(t *testing.T) {
	if got := actionText(preview.Action{Swift: true}); got != "runs the app's own Swift" {
		t.Errorf("a swift: item says %q", got)
	}
}

func TestArtworkWithADarkVariantFollowsTheReader(t *testing.T) {
	got := iconHTML(Art{Base: "../icons/", Files: map[string]image.Point{"wall": {X: 32, Y: 32}}, Dark: map[string]bool{"wall": true}}, preview.Icon{Asset: "wall"})
	for _, want := range []string{`media="(prefers-color-scheme: dark)" srcset="../icons/wall~dark.png"`, `<img src="../icons/wall.png"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// The app fits the dark file in the light one's box, so a switch of appearance
// moves nothing beside it.
func TestDarkArtworkKeepsTheShapeOfTheLight(t *testing.T) {
	art := Art{Base: "icons/", Files: map[string]image.Point{"wall": {X: 32, Y: 16}}, Dark: map[string]bool{"wall": true}}
	for ink, dark := range map[string]string{"": `srcset="icons/wall~dark.png"`, whiteInk: `src="icons/wall~dark.png"`} {
		art.ink = ink
		if got := iconHTML(art, preview.Icon{Asset: "wall"}); !strings.Contains(got, dark) || !strings.Contains(got, `style="aspect-ratio: 32 / 16"`) {
			t.Errorf("ink %q: got %s, want the dark file in the light one's shape", ink, got)
		}
	}
}

// The app gives a menu whose tint hides the glass the appearance its ink reads
// in, whatever the system's, and a chip that hides the bar picks for its icon.
func TestArtworkOnAnOpaqueTintFollowsIt(t *testing.T) {
	const byReader, light, dark = "prefers-color-scheme", `<img class="icon art" src="icons/wall.png"`, `<img class="icon art" src="icons/wall~dark.png"`
	art := Art{Base: "icons/", Files: map[string]image.Point{"wall": {X: 32, Y: 32}}, Dark: map[string]bool{"wall": true}}
	wall := preview.Icon{Asset: "wall"}
	for _, c := range []struct {
		name string
		tint preview.Tint
		bar  string
		menu string
	}{
		{"white ink", preview.Tint{Color: "#202020", Alpha: 1, Style: "chip", Menu: true}, dark, dark},
		{"black ink", preview.Tint{Color: "yellow", Alpha: 1, Style: "chip", Menu: true}, light, light},
		{"a faint tint", preview.Tint{Color: "#202020", Alpha: 0.5, Style: "chip", Menu: true}, byReader, byReader},
		{"a tint on the status item alone", preview.Tint{Color: "#202020", Alpha: 1, Style: "chip"}, dark, byReader},
		{"a dot", preview.Tint{Color: "#202020", Alpha: 1, Style: "dot", Menu: true}, byReader, dark},
	} {
		got := HTML(art, "", []preview.Frame{{
			Face: preview.Face{Icon: wall, Tint: &c.tint},
			Menu: []preview.Node{{Title: "row", Icon: &wall, Items: []preview.Node{{Title: "inner", Icon: &wall}}}},
		}})
		bar, menu, _ := strings.Cut(got, `<div class="menu gutter">`)
		if !strings.Contains(bar, c.bar) {
			t.Errorf("%s: the status item's icon does not draw %s in %s", c.name, c.bar, bar)
		}
		if n := strings.Count(menu, c.menu); n != 2 {
			t.Errorf("%s: %d of the row and its submenu's item draw %s in %s", c.name, n, c.menu, menu)
		}
	}
}

// The app shrinks a symbol to sit inside its bg, and a bg that names no color
// draws no patch to sit in.
func TestASymbolSitsInAPatchOnlyWhereItsBgIsAColor(t *testing.T) {
	for bg, want := range map[string]bool{"teal": true, "": false, "#zzzzzz": false} {
		got := iconHTML(Art{}, preview.Icon{Symbol: "shippingbox", FG: "red", BG: bg})
		if strings.Contains(got, `class="icon symbol patch"`) != want {
			t.Errorf("bg %q: want a patch = %t in %s", bg, want, got)
		}
	}
}

func TestABadgesSymbolIsSpacedOnlyFromText(t *testing.T) {
	for text, want := range map[string]string{":5173": `class="glyph spaced"`, "": `class="glyph"`} {
		if got := withBadges("", []preview.Badge{{Symbol: "network", Text: text}}); !strings.Contains(got, want) {
			t.Errorf("text %q: missing %s in %s", text, want, got)
		}
	}
}

func TestASubmenusArrowIsOnItsLabelsLine(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		got := nodeHTML(Art{}, preview.Node{Title: "Jobs", Subtitle: "3 running", Enabled: &enabled, Items: []preview.Node{{Title: "Logs"}}})
		if want := `Jobs</span><span class="chev">›</span><span class="subtitle">`; !strings.Contains(got, want) {
			t.Errorf("enabled %t: missing %s in %s", enabled, want, got)
		}
	}
}

func TestARunItemSaysWhereEachArgumentEnds(t *testing.T) {
	for want, a := range map[string]preview.Action{
		"runs echo hello world":                     {Run: []string{"echo", "hello", "world"}},
		"runs echo 'hello world' ''":                {Run: []string{"echo", "hello world", ""}},
		`runs echo 'it'\''s' '$HOME'`:               {Run: []string{"echo", "it's", "$HOME"}},
		"runs MSG='hi there' E='' printenv 'A=b c'": {Run: []string{"MSG=hi there", "E=", "printenv", "A=b c"}, Settings: 2},
		"runs env a.b=1 'MSG=hi there' printenv":    {Run: []string{"a.b=1", "MSG=hi there", "printenv"}, Settings: 2},
		"runs '/a b=c/tool'":                        {Run: []string{"/a b=c/tool"}},
		"runs 'TZ=UTC' date":                        {Run: []string{"TZ=UTC", "date"}},
		"runs LANG=C 'TZ=UTC' date":                 {Run: []string{"LANG=C", "TZ=UTC", "date"}, Settings: 1},
		"runs open --at=1.5 http://x:1/a":           {Run: []string{"open", "--at=1.5", "http://x:1/a"}},
	} {
		if got := actionText(a); got != want {
			t.Errorf("%q: got %s, want %s", a.Run, got, want)
		}
	}
}

// A scalar is a key or a value, and text or a number, as the parser reads it.
func TestHighlightColorsAScalarAsTheParserReadsIt(t *testing.T) {
	p := func(s string) string { return `<span class="p">` + s + `</span>` }
	key := func(k string) string { return `<span class="k">` + k + `</span>` + p(":") }
	str := func(s string) string { return `<span class="s">&#34;` + s + `&#34;</span>` }
	num := func(s string) string { return `<span class="n">` + s + `</span>` }
	note := func(s string) string { return `<span class="c">` + s + `</span>` }
	for _, c := range []struct{ name, src, want string }{
		{"a quoted key", `'text': "Quit"`, key("&#39;text&#39;") + " " + str("Quit")},
		{"quoted keys in a flow mapping", `{"text":"Quit", "quit":true}`, p("{") + key("&#34;text&#34;") + str("Quit") + p(",") + " " + key("&#34;quit&#34;") + num("true") + p("}")},
		{"a scalar going on after a space", "text: a \n  true", key("text") + " a \n  true"},
		{"a scalar starting with a number", "text: 123\n  widgets", key("text") + " 123\n  widgets"},
		{"an address", "run: [ping, 192.168.1.1]", key("run") + " " + p("[") + "ping" + p(",") + " 192.168.1.1" + p("]")},
		{"dots", "text: ...", key("text") + " ..."},
		{"numbers", "[1e-1, 1.3e1, -2, 0.5]", p("[") + num("1e-1") + p(",") + " " + num("1.3e1") + p(",") + " " + num("-2") + p(",") + " " + num("0.5") + p("]")},
		{"a separator", "- separator", p("-") + " " + num("separator")},
		{"a separator in a menu", "menu:\n- separator", key("menu") + "\n" + p("-") + " " + num("separator")},
		{"a separator in a template's menu", "menu: {default: [separator]}", key("menu") + " " + p("{") + key("default") + " " + p("[") + num("separator") + p("]") + p("}")},
		{"a label reading separator", "- text: separator", p("-") + " " + key("text") + " separator"},
		{"an argument reading separator", "- run: [echo, separator]", p("-") + " " + key("run") + " " + p("[") + "echo" + p(",") + " separator" + p("]")},
		{"CRLF line endings", "app:\r\n  size: 5\r\n", key("app") + "\r\n  " + key("size") + " " + num("5") + "\r\n"},
		{"a key after a value left out", "app:\nsize: 5", key("app") + "\n" + key("size") + " " + num("5")},
		{"a character of several bytes", "{é: 5, b: 6}", p("{") + key("é") + " " + num("5") + p(",") + " " + key("b") + " " + num("6") + p("}")},
		{"an anchor and a tag", "a: &x 5\nb: !!str 5\nc: *x", key("a") + " &amp;x " + num("5") + "\n" + key("b") + " !!str 5\n" + key("c") + " *x"},
		{"a second document", "a: 1\n---\nb: 2", key("a") + " " + num("1") + "\n" + p("---") + "\n" + key("b") + " " + num("2")},
		{"a document opened on its first line", `--- {text: "Quit", quit: true} # c`, p("---") + " " + p("{") + key("text") + " " + str("Quit") + p(",") + " " + key("quit") + " " + num("true") + p("}") + " " + note("# c")},
		{"an explicit key", "? text\n: Quit", p("?") + " " + `<span class="k">text</span>` + "\n" + p(":") + " Quit"},
		{"a comment after a comma", "run: [echo,# the closing ] is below\n  \"hello\"]", key("run") + " " + p("[") + "echo" + p(",") + note("# the closing ] is below") + "\n  " + str("hello") + p("]")},
		{"a block scalar under an anchored key", "&key text: |\n  # queued jobs\nopen: x", "&amp;key " + key("text") + " |\n  # queued jobs\n" + key("open") + " x"},
		{"a block scalar in an anchored mapping", "a: &x\n  b: |\n   # one\n  c: 1", key("a") + " &amp;x\n  " + key("b") + " |\n   # one\n  " + key("c") + " " + num("1")},
		{"a block scalar indented by number", "&k a: |2\n   # one\n# two", "&amp;k " + key("a") + " |2\n   # one\n" + note("# two")},
		{"an empty block scalar", "a: |\nb: 1", key("a") + " |\n" + key("b") + " " + num("1")},
		{"a colon ending an argument", "run: [echo, ready:]", key("run") + " " + p("[") + "echo" + p(",") + " ready:" + p("]")},
		{"a plain scalar over several lines", "a: &x one\n  two:3\n\n  - four # c\nb: 1", key("a") + " &amp;x one\n  two:3\n\n  - four " + note("# c") + "\n" + key("b") + " " + num("1")},
		{"a comment after a comma in what does not parse", "a: b: c\nrun: [echo,# ]\n ready:]", key("a") + " " + key("b") + " c\n" + key("run") + " " + p("[") + "echo" + p(",") + note("# ]") + "\n ready:" + p("]")},
		{"what does not parse", "a: {{ x }} b\nc: 1e-1\nd: 1.2.3", key("a") + " " + p("{") + p("{") + " x " + p("}") + p("}") + " b\n" + key("c") + " " + num("1e-1") + "\n" + key("d") + " 1.2.3"},
	} {
		if got := HighlightYAML(c.src); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// A pill keeps its gap from the label on either side, and has none at the row's edge.
func TestABadgeHasAGapOnlyBesideTheLabel(t *testing.T) {
	for at, want := range map[string]string{"start": `<span class="pill outline">3</span> Jobs`, "end": `Jobs <span class="pill outline">3</span>`} {
		if got := withBadges("Jobs", []preview.Badge{{Text: "3", At: at}}); got != want {
			t.Errorf("at %s: got %s, want %s", at, got, want)
		}
	}
}

// A template can name an asset that ships no file, which the app leaves out.
func TestAMenuItemDrawsOnlyArtworkThatIsThere(t *testing.T) {
	art := Art{Base: "icons/", Files: map[string]image.Point{"wall": {X: 32, Y: 32}}}
	if got := nodeHTML(art, preview.Node{Title: "a", Icon: &preview.Icon{Asset: "wall"}}); !strings.Contains(got, `src="icons/wall.png"`) {
		t.Errorf("the artwork is missing: %s", got)
	}
	if got := nodeHTML(art, preview.Node{Title: "a", Icon: &preview.Icon{Asset: "gone"}}); got != `<div class="row label"><span class="title">a</span></div>` {
		t.Errorf("got %s, want the row with no icon", got)
	}
}
