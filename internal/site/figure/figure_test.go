package figure

import (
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
	got := nodeHTML("", preview.Node{Field: "Search", Action: &preview.Action{Open: "x"}})
	if !strings.Contains(got, `class="row field" title="opens x"`) || !strings.Contains(got, ">Search<") {
		t.Errorf("got %s", got)
	}
}

func TestADisabledSubmenuDoesNotOpen(t *testing.T) {
	off := false
	got := nodeHTML("", preview.Node{Title: "Jobs", Enabled: &off, Items: []preview.Node{{Title: "Logs"}}})
	if !strings.Contains(got, `class="row label"`) || strings.Contains(got, "tabindex") || strings.Contains(got, "Logs") {
		t.Errorf("got %s", got)
	}
}

func TestStateButtonsSayWhichIsShown(t *testing.T) {
	got := HTML("", "", []preview.Frame{{State: "up"}, {State: "down"}})
	for _, want := range []string{`aria-pressed="true" data-frame="0">up<`, `aria-pressed="false" data-frame="1">down<`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
}

func TestADotIsDrawnOnArtwork(t *testing.T) {
	got := barHTML("", preview.Frame{Face: preview.Face{Icon: preview.Icon{Asset: "wall"}, Tint: &preview.Tint{Color: "teal", Alpha: 1, Style: "dot", Size: "small", Corner: "top-left"}}})
	if !strings.Contains(got, `<span class="dotted"><img `) {
		t.Errorf("the image has no element around it to carry the dot: %s", got)
	}
}
