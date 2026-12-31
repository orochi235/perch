package spec

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec/look"
)

func tinted(tint string) string {
	return "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s, tint: " + tint + "}\n" + tail
}

func TestTintAloneIsADot(t *testing.T) {
	got := parse(t, tinted("teal")).App.Tint
	want := Tint{Color: "teal", Alpha: 1, Style: look.TintDot, Size: "small", Corner: "bottom-right", Wrap: "icon"}
	if got != want {
		t.Errorf("tint = %+v, want %+v", got, want)
	}
}

func TestTintTakesAStyleAndPlacesADot(t *testing.T) {
	for doc, want := range map[string]Tint{
		`{color: "#eeb48d", style: glyph}`:               {Color: "#eeb48d", Alpha: 1, Style: look.TintGlyph, Size: "small", Corner: "bottom-right", Wrap: "icon"},
		`{color: pink, style: accent}`:                   {Color: "pink", Alpha: 1, Style: look.TintAccent, Size: "small", Corner: "bottom-right", Wrap: "icon"},
		`{color: orange, size: large, corner: top-left}`: {Color: "orange", Alpha: 1, Style: look.TintDot, Size: "large", Corner: "top-left", Wrap: "icon"},
		`{color: blue, style: chip}`:                     {Color: "blue", Alpha: look.ChipAlpha, Style: look.TintChip, Size: "small", Corner: "bottom-right", Wrap: "icon"},
		`{color: "#eeb48d80", style: chip}`:              {Color: "#eeb48d", Alpha: 128.0 / 255, Style: look.TintChip, Size: "small", Corner: "bottom-right", Wrap: "icon"},
		`{color: purple, style: chip, wrap: all}`:        {Color: "purple", Alpha: look.ChipAlpha, Style: look.TintChip, Size: "small", Corner: "bottom-right", Wrap: "all"},
		`{color: purple, style: chip, menu: true}`:       {Color: "purple", Alpha: look.ChipAlpha, Style: look.TintChip, Size: "small", Corner: "bottom-right", Wrap: "icon", Menu: true},
		`{color: purple, style: chip, opacity: 0.6}`:     {Color: "purple", Alpha: 0.6, Style: look.TintChip, Size: "small", Corner: "bottom-right", Wrap: "icon"},
		`{color: teal, opacity: "up.ok ? 1.0 : 0.3"}`:    {Color: "teal", Alpha: 1, Opacity: "up.ok ? 1.0 : 0.3", Style: look.TintDot, Size: "small", Corner: "bottom-right", Wrap: "icon"},
	} {
		if got := parse(t, tinted(doc)).App.Tint; got != want {
			t.Errorf("%s: tint = %+v, want %+v", doc, got, want)
		}
	}
}

func TestTintOpacityIsTheNumberYAMLReads(t *testing.T) {
	for opacity, want := range map[string]float64{"0b1": 1, "0o1": 1, "0b0": 0, "0x1": 1, "0_0.5": 0.5} {
		got := parse(t, tinted("{color: teal, opacity: "+opacity+"}")).App.Tint
		if got.Alpha != want || got.Opacity != "" {
			t.Errorf("opacity %s: alpha = %v, expression = %q, want %v and none", opacity, got.Alpha, got.Opacity, want)
		}
	}
	if got := parse(t, tinted(`{color: teal, opacity: "0b1"}`)).App.Tint.Opacity; got != "0b1" {
		t.Errorf("quoted 0b1: expression = %q, want it kept as CEL source", got)
	}
}

func TestTintRefusesWhatItCannotDraw(t *testing.T) {
	for doc, msg := range map[string]string{
		`magenta`:                                   "neither #rrggbb",
		`"#eeb"`:                                    "neither #rrggbb",
		`{style: dot}`:                              "color: required",
		`{color: red, style: halo}`:                 "not one of",
		`{color: red, style: ""}`:                   "style: blank",
		`{color: red, size: }`:                      "size: blank",
		`{color: red, corner: ""}`:                  "corner: blank",
		`{color: red, style: chip, wrap: ""}`:       "wrap: blank",
		`{color: red, size: huge}`:                  "not one of",
		`{color: red, corner: middle}`:              "not one of",
		`{color: red, style: chip, size: large}`:    "place a dot",
		`{color: red, shade: dark}`:                 "shade",
		`{color: red, wrap: all}`:                   "what a chip covers",
		`{color: red, style: chip, wrap: badge}`:    "not one of",
		`{color: red, opacity: 1.5}`:                "outside 0 to 1",
		`{color: red, opacity: " 2 "}`:              "outside 0 to 1",
		`{color: red, opacity: 0x2}`:                "outside 0 to 1",
		`{color: red, opacity: 0b10}`:               "outside 0 to 1",
		`{color: red, opacity: 2u}`:                 "outside 0 to 1",
		`{color: red, opacity: (2)}`:                "outside 0 to 1",
		`{color: red, opacity: NaN}`:                "want a finite number",
		`{color: red, opacity: +Inf}`:               "want a finite number",
		`{color: red, opacity: -Inf}`:               "want a finite number",
		`{color: "#ff000080", opacity: 0.5}`:        "give one",
		`{color: red, opacity: [1]}`:                "want a number",
		`{color: red, opacity: true}`:               "want a number",
		`123456`:                                    `app.tint: want a string, got a number; quote it: "123456"`,
		`{color: 123456}`:                           "app.tint.color: want a string, got a number",
		`{color: null}`:                             "app.tint.color: want a string, got nothing",
		`{color: red, size: 3}`:                     "app.tint.size: want a string, got a number",
		`{color: red, menu: null}`:                  "app.tint.menu: want true or false, got nothing",
		`{color: red, menu: "yes"}`:                 "app.tint.menu: want true or false, got a string",
		`{color: red, <<: {menu: }}`:                "app.tint.menu: want true or false, got nothing",
		`{color: red, <<: {style: ""}}`:             "style: blank",
		`{color: red, <<: {size: }}`:                "size: blank",
		`{color: red, <<: {corner: ""}}`:            "corner: blank",
		`{<<: {wrap: ""}, color: red, style: chip}`: "wrap: blank",
	} {
		_, err := Parse([]byte(tinted(doc)))
		if err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: err = %v, want one saying %q", doc, err, msg)
		}
	}
}

func TestStatusRuleReplacesTheTint(t *testing.T) {
	s := parse(t, tinted("teal")+"status: [{when: 'true', tint: red}]\n")
	if got := s.Status[0].Tint.Color; got != "red" {
		t.Errorf("status[0].tint.color = %q, want red", got)
	}
}

// Artwork has no layers, so the two styles that recolor layers are refused on
// it, wherever the icon and the tint each came from.
func TestLayerStylesAreRefusedOnArtwork(t *testing.T) {
	for _, doc := range []string{
		"app: {name: onto, id: dev.onto.menubar, icon: {asset: o-0}, interval: 1s, tint: {color: red, style: glyph}}\n" + tail,
		tinted("{color: red, style: accent}") + "status: [{icon: {asset: o-0}}]\n",
		"app: {name: onto, id: dev.onto.menubar, icon: {asset: o-0}, interval: 1s}\n" + tail + "status: [{tint: {color: red, style: glyph}}]\n",
	} {
		if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "use dot or chip") {
			t.Errorf("err = %v, want a refusal\n%s", err, doc)
		}
	}
	for _, style := range []string{"dot", "chip"} {
		parse(t, "app: {name: onto, id: dev.onto.menubar, icon: {asset: o-0}, interval: 1s, tint: {color: red, style: "+style+"}}\n"+tail)
	}
}
