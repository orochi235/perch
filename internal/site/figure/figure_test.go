package figure

import (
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
		},
	}}
	got := MissingSymbols(frames)
	if len(got) != 2 || got[0] != "no.such.symbol" || got[1] != "also.missing" {
		t.Errorf("MissingSymbols = %v, want [no.such.symbol also.missing]", got)
	}
}

func TestMenuDrawsAFieldAsASearchRow(t *testing.T) {
	placeholder := "Search"
	got := nodeHTML(Art{}, preview.Node{Field: &placeholder, Action: &preview.Action{Open: "x"}})
	if !strings.Contains(got, `class="row field" title="opens x"`) || !strings.Contains(got, ">Search<") {
		t.Errorf("got %s", got)
	}
	placeholder = ""
	if got := nodeHTML(Art{}, preview.Node{Field: &placeholder}); !strings.Contains(got, `class="row field"`) {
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

func TestADotIsDrawnOnArtwork(t *testing.T) {
	got := barHTML(Art{}, preview.Frame{Face: preview.Face{Icon: preview.Icon{Asset: "wall"}, Tint: &preview.Tint{Color: "teal", Alpha: 1, Style: "dot", Size: "small", Corner: "top-left"}}})
	if !strings.Contains(got, `<span class="dotted"><img `) {
		t.Errorf("the image has no element around it to carry the dot: %s", got)
	}
}

func TestAnOpaqueTintCarriesTheInkThatReadsOnIt(t *testing.T) {
	for _, c := range []struct {
		color string
		alpha float64
		ink   string
	}{{"#000000", 1, "#fff"}, {"yellow", 0.6, "#000"}, {"#000000", 0.59, ""}} {
		face := preview.Face{Tint: &preview.Tint{Color: c.color, Alpha: c.alpha, Style: "chip", Wrap: "all", Menu: true}}
		got := HTML(Art{}, "", []preview.Frame{{Face: face}})
		want := 0
		if c.ink != "" {
			want = 2 // the status item and the menu
		}
		if n := strings.Count(got, "--tint-ink: "+c.ink); n != want || strings.Contains(got, "menu-opaque") != (want > 0) {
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

func TestASwiftItemSaysItRunsTheAppsOwn(t *testing.T) {
	if got := actionText(preview.Action{Swift: true}); got != "runs the app's own Swift" {
		t.Errorf("a swift: item says %q", got)
	}
}

func TestArtworkWithADarkVariantFollowsTheReader(t *testing.T) {
	got := iconHTML(Art{Root: "../", Dark: map[string]bool{"wall": true}}, preview.Icon{Asset: "wall"})
	for _, want := range []string{`media="(prefers-color-scheme: dark)" srcset="../icons/wall~dark.png"`, `<img src="../icons/wall.png"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}
