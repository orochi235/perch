package spec

import (
	"maps"
	"strings"
	"testing"
)

func parse(t *testing.T, doc string) *Spec {
	t.Helper()
	s, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

const tail = "menu: [{text: Quit, quit: true}]\n"

func TestIconTakesASymbolOrAnAsset(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"+tail)
	if s.App.Icon.Symbol != "circle" || s.App.Icon.Asset != "" {
		t.Errorf("bare name = %+v, want a symbol", s.App.Icon)
	}

	s = parse(t, "app: {name: onto, id: dev.onto.menubar, icon: {asset: o-4}, interval: 1s}\n"+tail)
	if s.App.Icon.Asset != "o-4" || s.App.Icon.Symbol != "" {
		t.Errorf("mapping = %+v, want an asset", s.App.Icon)
	}
}

func TestStatusRuleIconTakesAnAsset(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: {asset: o-0}, interval: 1s}\n"+
		"status: [{icon: {asset: o-8}}]\n"+tail)
	if got := s.Status[0].Icon.Asset; got != "o-8" {
		t.Errorf("status[0].icon.asset = %q, want o-8", got)
	}
}

// The name is interpolated into a path the bundler reads and the app loads, so
// anything that could climb out of menubar/Icons is refused at parse.
func TestAssetNameCannotEscapeItsDirectory(t *testing.T) {
	for _, name := range []string{"../evil", "a/b", `a\b`, ".", "..", "o 4", "o.png"} {
		doc := "app: {name: onto, id: dev.onto.menubar, icon: {asset: " + quoteYAML(name) + "}, interval: 1s}\n" + tail
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("asset %q was accepted", name)
		}
	}
}

func TestIconMappingWantsASymbolOrAnAsset(t *testing.T) {
	doc := "app: {name: onto, id: dev.onto.menubar, icon: {fg: teal}, interval: 1s}\n" + tail
	if _, err := Parse([]byte(doc)); err == nil {
		t.Error("a mapping with neither symbol: nor asset: was accepted")
	}
}

func quoteYAML(s string) string {
	out := `"`
	for _, r := range s {
		if r == '"' || r == '\\' {
			out += `\`
		}
		out += string(r)
	}
	return out + `"`
}

func TestMenuItemTakesAnIcon(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"+
		"menu:\n"+
		"  - {text: Open, icon: safari, open: \"https://example.com\"}\n"+
		"  - text: More\n"+
		"    icon: {asset: o-4}\n"+
		"    menu: [{text: Quit, icon: power, quit: true}]\n")
	if got := s.Menu[0].Icon.Symbol; got != "safari" {
		t.Errorf("menu[0].icon = %q, want safari", got)
	}
	if got := s.Menu[1].Icon.Asset; got != "o-4" {
		t.Errorf("menu[1].icon.asset = %q, want o-4", got)
	}
	icons := maps.Collect(s.Icons())
	for path, want := range map[string]Icon{
		"menu[0].icon":         {Symbol: "safari"},
		"menu[1].icon":         {Asset: "o-4"},
		"menu[1].menu[0].icon": {Symbol: "power"},
	} {
		if icons[path] != want {
			t.Errorf("Icons()[%s] = %+v, want %+v", path, icons[path], want)
		}
	}
}

func TestMenuItemIconAssetCannotEscapeItsDirectory(t *testing.T) {
	_, err := Parse([]byte("app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n" +
		"menu: [{text: Open, icon: {asset: ../evil}}]\n"))
	if err == nil || !strings.Contains(err.Error(), "menu[0].icon.asset") {
		t.Errorf("err = %v, want one naming menu[0].icon.asset", err)
	}
}

func TestMenuItemIconTakesHoles(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"+
		"menu:\n"+
		"  - {text: a, icon: \"{{it.icon}}\"}\n"+
		"  - {text: b, icon: {asset: \"logo-{{it.zone}}\"}}\n"+
		"  - {text: c, icon: gear}\n")
	if !s.Menu[0].Icon.Templated() || !s.Menu[1].Icon.Templated() || s.Menu[2].Icon.Templated() {
		t.Errorf("Templated() = %v %v %v, want true true false",
			s.Menu[0].Icon.Templated(), s.Menu[1].Icon.Templated(), s.Menu[2].Icon.Templated())
	}
	// Not known until the app polls, so there is nothing to check at build.
	icons := maps.Collect(s.Icons())
	if _, ok := icons["menu[0].icon"]; ok {
		t.Errorf("Icons() holds the templated menu[0].icon")
	}
	if _, ok := icons["menu[2].icon"]; !ok {
		t.Errorf("Icons() lacks the fixed menu[2].icon")
	}
}

func TestIconHolesAreRefusedOffTheMenu(t *testing.T) {
	for _, doc := range []string{
		"app: {name: onto, id: dev.onto.menubar, icon: \"{{x}}\", interval: 1s}\n" + tail,
		"app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nstatus: [{icon: {asset: \"o-{{x}}\"}}]\n" + tail,
	} {
		if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "holes are for a menu item's icon") {
			t.Errorf("Parse(%q) = %v, want holes refused", doc, err)
		}
	}
}

func TestTemplatedAssetStillChecksItsLiteralText(t *testing.T) {
	_, err := Parse([]byte("app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n" +
		"menu: [{text: a, icon: {asset: \"../{{it.zone}}\"}}]\n"))
	if err == nil || !strings.Contains(err.Error(), "menu[0].icon.asset") {
		t.Errorf("err = %v, want menu[0].icon.asset refused", err)
	}
}

func TestMenuIconTakesColors(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"+
		"menu: [{text: a, icon: {symbol: atom, fg: '#000000', bg: teal}}, {text: Quit, quit: true}]\n")
	if got := s.Menu[0].Icon; got != (Icon{Symbol: "atom", FG: "#000000", BG: "teal"}) {
		t.Errorf("icon = %+v", got)
	}
	parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"+
		"menu: [{text: a, icon: {symbol: atom, fg: '{{x}}'}}, {text: Quit, quit: true}]\n")
}

func TestIconColorsAreRefusedWhereTheyCannotDraw(t *testing.T) {
	for name, doc := range map[string]string{
		"status item": "app: {name: onto, id: dev.onto.menubar, icon: {symbol: atom, bg: teal}, interval: 1s}\n" + tail,
		"asset":       "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nmenu: [{text: a, icon: {asset: o, bg: teal}}, {text: Quit, quit: true}]\n",
		"bad color":   "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nmenu: [{text: a, icon: {symbol: atom, bg: chartreuse}}, {text: Quit, quit: true}]\n",
		"both":        "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nmenu: [{text: a, icon: {symbol: atom, asset: o}}, {text: Quit, quit: true}]\n",
	} {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A use's rules land ahead of the file's own, so a rule's place in Status is
// not where its author wrote it.
func TestAStatusIconIsReportedWhereItWasWritten(t *testing.T) {
	s := parse(t, "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"+
		"use: {svc: {service: {label: dev.a.x}}}\n"+
		"status: [{icon: {asset: gone}}]\n"+tail)
	icons := maps.Collect(s.Icons())
	if got := icons["status[0].icon"].Asset; got != "gone" {
		t.Errorf("status[0].icon = %q, want gone; Icons() = %v", got, icons)
	}
}

// Build checks read a hole as lowering does: across lines, and past a }} inside
// a CEL string.
func TestNameChecksReadWholeHoles(t *testing.T) {
	for _, item := range []string{
		`{text: a, icon: {symbol: folder, fg: "{{\n  it.live ? 'green' : 'red' }}"}}`,
		`{text: a, icon: {asset: "o-{{ it.tag == '}}' ? 'a' : 'b' }}"}}`,
		`{text: a, badges: [{text: b, bg: "{{\n  it.live ? 'green' : 'red' }}"}]}`,
		`{text: a, weight: "{{\n  it.live ? 'bold' : 'regular' }}"}`,
	} {
		parse(t, badgeHead+"menu: ["+item+"]\n")
	}
}

// A blank icon is not the key left out, which would keep app.icon or draw none.
func TestABlankIconIsRefused(t *testing.T) {
	for _, icon := range []string{`""`, `" "`, "", "~", `{symbol: ""}`, `{asset: ""}`} {
		for _, at := range []string{"status", "menu"} {
			_, err := Parse([]byte(badgeHead + at + ": [{icon: " + icon + "}]\n"))
			if err == nil || !strings.Contains(err.Error(), at+"[0].icon: want an SF Symbol name") {
				t.Errorf("%s icon %s: err = %v, want a name asked for", at, icon, err)
			}
		}
	}
}

func TestASymbolNameIsAString(t *testing.T) {
	for doc, at := range map[string]string{
		"app: {name: a, id: b, icon: false, interval: 1s}\n":         "app.icon",
		badgeHead + "status: [{icon: true}]\n":                       "status[0].icon",
		badgeHead + "menu: [{text: a, icon: 42}]\n":                  "menu[0].icon",
		badgeHead + "menu: [{text: a, icon: {symbol: false}}]\n":     "menu[0].icon.symbol",
		badgeHead + "menu: [{text: a, icon: {asset: 42}}]\n":         "menu[0].icon.asset",
		badgeHead + "menu: [{text: a, badges: [{symbol: false}]}]\n": "menu[0].badges[0].symbol",
	} {
		if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), at+": want a string, got") {
			t.Errorf("%s: err = %v, want it refused at %s", doc, err, at)
		}
	}
}

func TestAnIconReadsKeysMergedIn(t *testing.T) {
	for icon, want := range map[string]Icon{
		`{<<: {symbol: folder}, fg: teal}`:             {Symbol: "folder", FG: "teal"},
		`{<<: {symbol: folder, fg: teal}}`:             {Symbol: "folder", FG: "teal"},
		`{<<: {symbol: folder, fg: teal}, fg: red}`:    {Symbol: "folder", FG: "red"},
		`{<<: {asset: logo}}`:                          {Asset: "logo"},
		`{<<: {symbol: folder}, fg: "", bg: "{{it}}"}`: {Symbol: "folder", BG: "{{it}}"},
	} {
		if got := parse(t, badgeHead+"menu: [{text: a, icon: "+icon+"}]\n").Menu[0].Icon; got != want {
			t.Errorf("%s: icon = %+v, want %+v", icon, got, want)
		}
	}
	s := parse(t, badgeHead+"menu:\n  - {text: a, icon: &folder {symbol: folder}}\n  - {text: b, icon: {<<: *folder, bg: teal}}\n")
	if got := s.Menu[1].Icon; got != (Icon{Symbol: "folder", BG: "teal"}) {
		t.Errorf("icon merged from an anchor = %+v", got)
	}
}

func TestAnIconRefusesWhatAMergeOrANullHides(t *testing.T) {
	for icon, want := range map[string]string{
		`{<<: {asset: logo}, symbol: folder}`: "menu[0].icon: takes symbol: or asset:, not both",
		`{<<: {asset: logo}, bg: teal}`:       "menu[0].icon: fg: and bg: color a symbol",
		`{<<: {symbol: ""}}`:                  "menu[0].icon: want an SF Symbol name",
		`{<<: {symbol: false}}`:               "menu[0].icon.symbol: want a string, got true or false",
		`{symbol: folder, fg: null}`:          "menu[0].icon.fg: want a string, got nothing",
		`{symbol: folder, bg: }`:              "menu[0].icon.bg: want a string, got nothing",
		`{symbol: folder, fg: 123456}`:        "menu[0].icon.fg: want a string, got a number",
	} {
		_, err := Parse([]byte(badgeHead + "menu: [{text: a, icon: " + icon + "}]\n"))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", icon, err, want)
		}
	}
}

// The status item's icon is a bare symbol name or an asset, colors or none.
func TestASymbolMappingIsRefusedOffTheMenu(t *testing.T) {
	for _, icon := range []string{`{symbol: folder}`, `{symbol: folder, fg: ""}`, `{symbol: folder, bg: teal}`, `{<<: {symbol: folder}}`} {
		for at, doc := range map[string]string{
			"app.icon":       "app: {name: a, id: b, icon: " + icon + ", interval: 1s}\n" + tail,
			"status[0].icon": badgeHead + "status: [{icon: " + icon + "}]\n" + tail,
		} {
			_, err := Parse([]byte(doc))
			if err == nil || !strings.Contains(err.Error(), at+": {symbol: <name>} is for a menu item's icon; write the bare name") {
				t.Errorf("%s: %s: err = %v, want the bare name asked for", at, icon, err)
			}
		}
	}
}
