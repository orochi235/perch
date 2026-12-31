package spec

import (
	"fmt"
	"strings"
	"testing"
)

func menuOf(t *testing.T, menu string) []Item {
	t.Helper()
	s, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
menu:
` + menu + `
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s.Menu
}

func TestParseSeparatorScalar(t *testing.T) {
	items := menuOf(t, "  - separator\n  - {text: Quit, quit: true}")
	if !items[0].Separator {
		t.Error("item 0 Separator = false, want true")
	}
	if items[1].Separator {
		t.Error("item 1 Separator = true, want false")
	}
}

func TestParseTextAndWhen(t *testing.T) {
	items := menuOf(t, `  - text: "{{fleet.data.jobs.size()}} running"
    when: "fleet.ok"`)
	if items[0].Text != "{{fleet.data.jobs.size()}} running" {
		t.Errorf("Text = %q", items[0].Text)
	}
	if items[0].When != "fleet.ok" {
		t.Errorf("When = %q, want fleet.ok", items[0].When)
	}
}

func TestParseEachWithSubmenu(t *testing.T) {
	items := menuOf(t, `  - each: fleet.data.jobs
    text: "{{it.node}} — {{it.cmd}}"
    menu:
      - {text: Logs, run: [onto, logs, "{{it.id}}"]}
      - {text: Kill, run: [onto, kill, "{{it.id}}"]}`)
	it := items[0]
	if it.Each != "fleet.data.jobs" {
		t.Errorf("Each = %q", it.Each)
	}
	if len(it.Menu) != 2 {
		t.Fatalf("submenu has %d items, want 2", len(it.Menu))
	}
	if it.Menu[0].Action.Kind != ActionRun {
		t.Fatalf("submenu 0 action = %v, want run", it.Menu[0].Action.Kind)
	}
	if got := it.Menu[0].Action.Run; len(got) != 3 || got[2] != "{{it.id}}" {
		t.Errorf("submenu 0 run = %v", got)
	}
}

func TestParseActionVerbs(t *testing.T) {
	items := menuOf(t, `  - {text: R, run: [ls, -l]}
  - {text: O, open: "https://example.com"}
  - {text: P, post: {url: "http://x/y", body: {action: restart}}}
  - {text: Q, quit: true}`)
	if items[0].Action.Kind != ActionRun || items[0].Action.Run[1] != "-l" {
		t.Errorf("run action = %+v", items[0].Action)
	}
	if items[1].Action.Kind != ActionOpen || items[1].Action.Open != "https://example.com" {
		t.Errorf("open action = %+v", items[1].Action)
	}
	if items[2].Action.Kind != ActionPost || items[2].Action.PostURL != "http://x/y" {
		t.Errorf("post action = %+v", items[2].Action)
	}
	if items[2].Action.PostBody != `{"action":"restart"}` {
		t.Errorf("post body = %q, want compact JSON", items[2].Action.PostBody)
	}
	if items[3].Action.Kind != ActionQuit {
		t.Errorf("quit action = %+v", items[3].Action)
	}
}

// The body goes through the parser's own re-encoding on its way to JSON, so
// what was written has to survive that too.
func TestAPostBodyIsSentAsWritten(t *testing.T) {
	for body, want := range map[string]string{
		`{200: ok, date: 2026-12-18}`:              `{"200":"ok","date":"2026-12-18"}`,
		`{<<: {a: 1, b: 1}, "<<": incoming, b: 2}`: `{"<<":"incoming","a":1,"b":2}`,
		`null`: `null`,
		`""`:   `""`,
	} {
		items := menuOf(t, "  - {text: P, post: {url: 'http://x/y', body: "+body+"}}\n")
		if got := items[0].Action.PostBody; got != want {
			t.Errorf("%s was sent as %s, want %s", body, got, want)
		}
	}
	// Only a body left out is no body.
	if got := menuOf(t, "  - {text: P, post: {url: 'http://x/y'}}\n")[0].Action.PostBody; got != "" {
		t.Errorf("a post with no body sends %q", got)
	}
	got := parseErr(t, badgeHead+"menu: [{text: P, post: {url: 'http://x/y', body: {? [a] : b}}}]\n")
	if !strings.HasPrefix(got, "menu[0].post.body: a key is itself a list") {
		t.Errorf("error = %q", got)
	}
}

func TestParseItemWithNoActionIsInert(t *testing.T) {
	items := menuOf(t, `  - {text: Just a label}`)
	if items[0].Action.Kind != ActionNone {
		t.Errorf("action = %v, want none", items[0].Action.Kind)
	}
}

func TestParseRejectsTwoActionsOnOneItem(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
menu:
  - {text: X, run: [ls], quit: true}
`))
	if err == nil {
		t.Fatal("want error for an item with two actions, got nil")
	}
}

func TestParseRejectsUnknownItemKey(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
menu:
  - {text: X, tetx: typo}
`))
	if err == nil {
		t.Fatal("want error for an unknown menu item key, got nil")
	}
}

func TestSwiftActionTakesADottedPath(t *testing.T) {
	s, err := Parse([]byte(`
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu:
  - {text: Prefs, swift: Dash.showPreferences}
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := s.Menu[0].Action
	if got.Kind != ActionSwift {
		t.Fatalf("Kind = %v, want ActionSwift", got.Kind)
	}
	if got.Swift != "Dash.showPreferences" {
		t.Errorf("Swift = %q, want Dash.showPreferences", got.Swift)
	}
}

// Swift takes letters of any script in a name, a combining accent included.
func TestSwiftActionTakesAccentedNames(t *testing.T) {
	for _, name := range []string{"Caf\u00e9.\u00f6ffnen", "Cafe\u0301.ouvrir", "_A1._b"} {
		s := parse(t, "app: {name: a, id: dev.a, icon: circle, interval: 1s}\nmenu: [{text: P, swift: "+name+"}]\n")
		if got := s.Menu[0].Action.Swift; got != name {
			t.Errorf("swift = %q, want %q", got, name)
		}
	}
}

func TestSwiftActionRefusals(t *testing.T) {
	cases := map[string]string{
		"bare name":     `{text: P, swift: showPreferences}`,
		"leading dot":   `{text: P, swift: ".showPreferences"}`,
		"trailing dot":  `{text: P, swift: "Dash."}`,
		"not an ident":  `{text: P, swift: "Dash.show preferences"}`,
		"leading digit": `{text: P, swift: Dash.2show}`,
		"two dots":      `{text: P, swift: Dash.a.b}`,
		"two actions":   `{text: P, swift: Dash.show, quit: true}`,
	}
	for name, item := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(
				"app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\nmenu:\n  - " + item + "\n"))
			if err == nil {
				t.Fatal("accepted; want a refusal")
			}
		})
	}
}

// The Swift perch writes names Swift's module, which a type of that name hides
// from it, whatever else the app has.
func TestASwiftActionsTypeIsNotNamedSwift(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s%s}\nmenu: [%s]\n"
	const quit = ", quit: [{confirm: Q, buttons: [{text: S, swift: %s}]}]"
	for _, c := range []struct{ path, doc string }{
		{"menu[0].swift", fmt.Sprintf(app, "", "{text: P, swift: %s}")},
		{"menu[0].swift", fmt.Sprintf(app, "", "{field: P, swift: %s}")},
		{"app.quit[0].buttons[0].swift", fmt.Sprintf(app, quit, "{text: P}")},
	} {
		if _, err := Parse([]byte(fmt.Sprintf(c.doc, "Swift.show"))); err == nil || !strings.Contains(err.Error(), c.path+": ") || !strings.Contains(err.Error(), "named Swift") {
			t.Errorf("Swift.show: %v, want it refused at %s", err, c.path)
		}
		for _, name := range []string{"Swifty.show", "swift.show"} {
			parse(t, fmt.Sprintf(c.doc, name))
		}
	}
}

func TestParseField(t *testing.T) {
	items := menuOf(t, `  - field: Search GitHub
    open: "https://github.com/search?q={{query}}"`)
	if items[0].Field != "Search GitHub" || items[0].Action.Kind != ActionOpen {
		t.Errorf("got %+v", items[0])
	}
}

func TestAFieldMayHaveNoPlaceholder(t *testing.T) {
	items := menuOf(t, `  - {field: "", run: [onto, find, '{{query}}']}`)
	if it := items[0]; !it.IsField || it.Field != "" || it.Action.Kind != ActionRun {
		t.Errorf("got %+v", it)
	}
}

// Decoded into a Go string, a key left blank reads as one left out, so enabled:
// would turn an action back on and each: would draw one row.
func TestABlankItemKeyIsNotOneLeftOut(t *testing.T) {
	for _, key := range []string{"each", "enabled", "header", "separator", "open", "agent", "swift", "window", "toggle"} {
		for _, blank := range []string{"~", `""`, `" "`} {
			for _, item := range []string{
				"{text: a, " + key + ": " + blank + "}",
				"{text: a, <<: {" + key + ": " + blank + "}}",
			} {
				got := parseErr(t, badgeHead+"menu: ["+item+"]\n")
				if !strings.HasPrefix(got, "menu[0]."+key+": empty") {
					t.Errorf("%s: error = %q", item, got)
				}
			}
		}
	}
	if got := parseErr(t, badgeHead+"menu: [{field: ~, run: [x]}]\n"); !strings.HasPrefix(got, "menu[0].field: empty") {
		t.Errorf("a null field: error = %q", got)
	}
}

func TestAnItemStringHasToBeWrittenAsOne(t *testing.T) {
	for item, at := range map[string]string{
		"{text: 2026}":                             "text",
		"{text: a, subtitle: 5}":                   "subtitle",
		"{text: a, weight: 5}":                     "weight",
		"{text: a, open: 2026}":                    "open",
		"{text: a, each: 5}":                       "each",
		"{text: a, enabled: 1, run: [x]}":          "enabled",
		"{text: a, post: {url: 5}}":                "post.url",
		"{field: true, run: [x]}":                  "field",
		"{text: a, <<: {open: 2026}}":              "open",
		"{text: a, menu: [{text: b, open: 2026}]}": "menu[0].open",
	} {
		if got := parseErr(t, badgeHead+"menu: ["+item+"]\n"); !strings.HasPrefix(got, "menu[0]."+at+": want a string, got ") {
			t.Errorf("%s: error = %q", item, got)
		}
	}
}

// A !!binary decodes to bytes that may be no text, or to a blank where what is
// written is not one. A date is the text it is written as.
func TestBinaryIsNotAString(t *testing.T) {
	const app = "app: {name: a, id: b, icon: circle, interval: 1s}\n"
	for doc, at := range map[string]string{
		"app: {name: a, id: b, icon: !!binary IA==, interval: 1s}": "app.icon",
		app + "menu: [{text: !!binary /w==}]":                      "menu[0].text",
		app + "menu: [{text: !!binary aGk=}]":                      "menu[0].text",
		app + "menu: [{text: a, icon: !!binary IA==}]":             "menu[0].icon",
		app + "menu: [{text: a, icon: {symbol: !!binary IA==}}]":   "menu[0].icon.symbol",
		app + "menu: [{text: a, when: !!binary IA==}]":             "menu[0].when",
		app + "menu: [{text: a, run: [echo, !!binary /w==]}]":      "menu[0].run[1]",
		app + "watch: {w: {exists: !!binary IA==}}":                "watch.w.exists",
		app + "watch: {w: {launchagent: a, plist: !!binary IA==}}": "watch.w.plist",
	} {
		if got, want := parseErr(t, doc+"\n"), at+": want a string, got !!binary; write the text itself"; got != want {
			t.Errorf("%s: error = %q, want %q", doc, got, want)
		}
	}
	if got := parse(t, app+"menu: [{text: a, badges: [{text: 2026-12-18}]}]\n").Menu[0].Badges.List[0].Text; got != "2026-12-18" {
		t.Errorf("a date as badge text = %q", got)
	}
}

// YAML spells a boolean three ways and CEL one, so TRUE left as written would
// be a name no expression binds.
func TestAConditionTakesAnyYAMLBoolean(t *testing.T) {
	for src, want := range map[string]string{"true": "true", "TRUE": "true", "False": "false", `"w.ok"`: "w.ok"} {
		it := menuOf(t, "  - {text: a, enabled: "+src+", header: "+src+", separator: "+src+"}")[0]
		if it.Look.Enabled != want || it.Look.Header != want || it.SeparatorBefore != want {
			t.Errorf("%s = %q, %q, %q; want %q", src, it.Look.Enabled, it.Look.Header, it.SeparatorBefore, want)
		}
	}
}

func TestParseFieldRefusals(t *testing.T) {
	for name, tc := range map[string]struct{ item, want string }{
		"no action": {`{field: Find}`, "needs an action"},
		"quit":      {`{field: Find, quit: true}`, "cannot take a quit"},
		"agent":     {`{field: Find, agent: w.stop}`, "cannot take an agent"},
		"window":    {`{field: Find, window: open}`, "cannot take a window"},
		"text":      {`{field: Find, text: Go, open: x}`, "takes no text"},
		"icon":      {`{field: Find, icon: star, open: x}`, "takes no icon"},
		"submenu":   {"field: Find\n    menu: [{text: a}]", "takes no submenu"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte("app: {name: a, id: b, icon: c, interval: 1s}\nmenu:\n  - " + tc.item + "\n"))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to say %q", err, tc.want)
			}
		})
	}
}
