package spec

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec/menu"
)

func TestSizeTakesANumberOrAnExpression(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: a, size: 15}\n  - {text: b, size: 'it.header ? 15 : 0'}\n  - {text: Quit, quit: true}\n")
	if s.Menu[0].Look.Size != "15" || s.Menu[1].Look.Size != "it.header ? 15 : 0" {
		t.Errorf("sizes = %q, %q", s.Menu[0].Look.Size, s.Menu[1].Look.Size)
	}
}

func TestSizeRefusesWhatCannotBeAFont(t *testing.T) {
	for name, c := range map[string]struct{ item, want string }{
		"tiny":   {"{text: a, size: 2}", "outside 6 to 32"},
		"quoted": {"{text: a, size: ' 90 '}", "outside 6 to 32"},
		"huge":   {"{text: a, size: 90}", "outside 6 to 32"},
		"list":   {"{text: a, size: [15]}", "want a font size"},
		"field":  {"{field: Search, open: 'https://x/?q={{query}}', size: 15}", "takes no size:"},
	} {
		_, err := Parse([]byte(badgeHead + "menu: [" + c.item + ", {text: Quit, quit: true}]\n"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

// CEL reads each of these as the number it is, so the range holds for them too.
func TestALookNumberIsCheckedHoweverItIsSpelled(t *testing.T) {
	for item, want := range map[string]string{
		"{text: a, indent: 0x10}":    "menu[0].indent: 16 is outside 0 to 15",
		"{text: a, indent: '16u'}":   "menu[0].indent: 16 is outside 0 to 15",
		"{text: a, indent: '(16)'}":  "menu[0].indent: 16 is outside 0 to 15",
		"{text: a, indent: 0b10000}": "menu[0].indent: 16 is outside 0 to 15",
		"{text: a, size: 0b100001}":  "menu[0].size: 33 is outside 6 to 32",
		"{text: a, size: 0x21}":      "menu[0].size: 33 is outside 6 to 32",
		"{text: a, size: '33u'}":     "menu[0].size: 33 is outside 6 to 32",
		"{text: a, size: '(33)'}":    "menu[0].size: 33 is outside 6 to 32",
		"{text: a, size: +90}":       "menu[0].size: 90 is outside 6 to 32",
		"{text: a, size: 9_0}":       "menu[0].size: 90 is outside 6 to 32",
		"{text: a, indent: 0o20}":    "menu[0].indent: 16 is outside 0 to 15",
		"{text: a, size: .inf}":      "menu[0].size: want a finite number",
	} {
		if got := parseErr(t, badgeHead+"menu: ["+item+"]\n"); !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want %q", item, got, want)
		}
	}
	for _, zero := range []string{"0x0", "'(0)'"} {
		parse(t, badgeHead+"menu: [{text: a, size: "+zero+"}]\n")
	}
}

// Read as left out, an expression cleared while editing it would change what the
// item does without a word.
func TestAnItemExpressionWrittenEmptyIsRefused(t *testing.T) {
	for _, key := range []string{"each", "enabled", "header", "separator", "when"} {
		for _, blank := range []string{`""`, `"  "`, "~", ""} {
			got := parseErr(t, badgeHead+"menu:\n  - {text: a, "+key+": "+blank+"}\n")
			if want := "menu[0]." + key + ": empty; write "; !strings.Contains(got, want) {
				t.Errorf("%s: %s: error = %q, want %q", key, blank, got, want)
			}
		}
	}
	it := parse(t, badgeHead+"menu: [{text: a}]\n").Menu[0]
	if it.Each != "" || it.Look.Enabled != "" || it.Look.Header != "" || it.SeparatorBefore != "" {
		t.Errorf("keys left out were read as %+v", it)
	}
}

// Size and Indent are lowered as CEL, which lacks some of YAML's spellings and
// reads 012 as twelve.
func TestALookNumberIsTheOneYAMLReads(t *testing.T) {
	for written, want := range map[string]string{"0b1010": "10", "0o12": "10", "012": "10", "+10": "10", "0xa": "0xa", "10.0": "10.0", "'+10'": "10", "'5 + 5'": "5 + 5"} {
		l := parse(t, badgeHead+"menu: [{text: a, size: "+written+", indent: "+written+"}]\n").Menu[0].Look
		if l.Size != want || l.Indent != want {
			t.Errorf("%s: size = %q, indent = %q, want %q", written, l.Size, l.Indent, want)
		}
	}
}

func TestLookTakesBareBooleans(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: h, header: true}\n  - {text: e, enabled: false, open: 'https://x'}\n  - {text: Quit, quit: true}\n")
	if s.Menu[0].Look.Header != "true" || s.Menu[1].Look.Enabled != "false" {
		t.Errorf("look = %+v / %+v", s.Menu[0].Look, s.Menu[1].Look)
	}
}

func TestLookRefusesWhatAnItemCannotWear(t *testing.T) {
	agent := "watch: {svc: {launchagent: dev.example.svc}}\n"
	for name, c := range map[string]struct{ app, extra, item, want string }{
		"weight":             {"", "", "{text: a, weight: chunky}", "not one of"},
		"indent":             {"", "", "{text: a, indent: 20}", "outside 0 to 15"},
		"key, no act":        {"", "", "{text: a, key: cmd+r}", "no action for a shortcut"},
		"key, each":          {"", "", "{text: a, each: x, key: cmd+r, open: 'https://x'}", "every row the same shortcut"},
		"key, under each":    {"", "", "{text: a, each: x, menu: [{text: s, menu: [{text: b, key: cmd+l, open: 'https://x'}]}]}", "menu[0].menu[0].menu[0].key: an each: would give every row the same shortcut"},
		"key, bad":           {"", "", "{text: a, key: cmd+banana, open: 'https://x'}", "key"},
		"header acts":        {"", "", "{text: a, header: true, open: 'https://x'}", "takes no action"},
		"header literal":     {"", "", "{text: a, header: '((true)) // on', open: 'https://x'}", "takes no action"},
		"header menu":        {"", "", "{text: a, header: true, menu: [{text: b}]}", "takes no submenu"},
		"gutter, leaf":       {"", "", "{text: a, gutter: false}", "it has no menu:"},
		"gutter, empty menu": {"", "", "{text: a, menu: [], gutter: false, run: [x]}", "it has no menu:"},
		"toggle, app":        {", gutter: false", agent, "{text: a, toggle: svc.enabled}", "app.gutter: false"},
		"toggle, sub":        {"", agent, "{text: s, gutter: false, menu: [{text: a, toggle: svc.enabled}]}", "menu[0].gutter: false"},
		"field indent":       {"", "", "{field: Find, open: 'https://x/?q={{query}}', indent: 1}", "takes no size:, weight:, indent:"},
		"field weight":       {"", "", "{field: Find, open: 'https://x/?q={{query}}', weight: bold}", "takes no size:"},
	} {
		doc := "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s" + c.app + "}\n" + c.extra +
			"menu: [" + c.item + ", {text: Quit, quit: true}]\n"
		_, err := Parse([]byte(doc))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestLookTakesEveryPart(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s, gutter: false}\nmenu:\n"+
		"  - {text: a, size: 15, weight: '{{w}}', indent: 'it.depth', enabled: 'x.ok', subtitle: '{{s}}', key: cmd+shift+r, open: 'https://x'}\n"+
		"  - {text: s, gutter: false, menu: [{text: b}]}\n  - {text: Quit, quit: true}\n")
	want := menu.Look{Size: "15", Weight: "{{w}}", Indent: "it.depth", Enabled: "x.ok", Subtitle: "{{s}}", Key: Hotkey{Cmd: true, Shift: true, Key: "r"}}
	if got := s.Menu[0].Look; got != want {
		t.Errorf("look = %+v", got)
	}
	if !s.App.NoGutter || !s.Menu[1].Look.NoGutter {
		t.Error("gutter: false was not kept")
	}
}

func TestSeparatorKeyIsACondition(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - separator\n  - {text: a, separator: it.header, each: x}\n  - {text: Quit, quit: true}\n")
	if !s.Menu[0].Separator || s.Menu[1].Separator || s.Menu[1].SeparatorBefore != "it.header" {
		t.Errorf("menu = %+v / %+v", s.Menu[0], s.Menu[1])
	}
}

func TestAHeaderConditionMayShareAnItemWithASubmenu(t *testing.T) {
	parse(t, badgeHead+"menu:\n  - {text: a, each: x, header: it.header, menu: [{text: b}]}\n"+
		"  - {text: c, header: y.ok, open: 'https://x'}\n  - {text: Quit, quit: true}\n")
}

// A chord picks one item, so two always there cannot share it, whichever of the
// file and its uses each came from.
func TestTwoItemsOfAMenuCannotShareAShortcut(t *testing.T) {
	src := fakeTemplates{"r": "params: {target: ~}\nmenu:\n  default:\n    - {text: \"${target}\", key: cmd+shift+r, run: [refresh, \"${target}\"]}\n"}
	for doc, want := range map[string]string{
		"use: {a: {r: {target: x}}, b: {r: {target: y}}}":                                                                 "use.b (templates/r.yaml): menu.default[0].key: shift+cmd+r is already the shortcut of use.a (templates/r.yaml): menu.default[0]",
		"use: {a: {r: {target: x}}}\nmenu: [{text: b, key: shift+cmd+r, run: [y]}]":                                       "use.a (templates/r.yaml): menu.default[0].key: shift+cmd+r is already the shortcut of menu[0]",
		"menu: [{text: m, menu: [{text: a, key: f1, run: [x]}, {text: b, key: f1, quit: true}]}]":                         "menu[0].menu[1].key: f1 is already the shortcut of menu[0].menu[0]",
		"watch: {w: {exists: /tmp}}\nmenu: [{text: a, when: w.ok, key: f1, run: [x]}, {text: b, key: f1, run: [y]}]":      "",
		"watch: {w: {exists: /tmp}}\nmenu: [{text: a, enabled: w.ok, key: f1, run: [x]}, {text: b, key: f1, run: [y]}]":   "",
		"watch: {w: {launchagent: dev.a}}\nmenu: [{text: a, key: f1, agent: w.start}, {text: b, key: f1, agent: w.stop}]": "",
		"menu: [{text: a, key: f1, run: [x]}, {text: m, menu: [{text: b, key: f1, run: [y]}]}]":                           "",
	} {
		_, err := ParseWith([]byte(useHead+doc+"\n"), src)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s\n err = %v\nwant %q", doc, err, want)
		}
	}
}
