package spec

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// yaml.v3 reports a type mismatch by naming a Go type and counting lines in a
// re-encoded copy, neither of which appears in the document the author wrote.
func TestParseTranslatesTypeErrorsIntoTheDocumentsVocabulary(t *testing.T) {
	cases := []struct{ doc, want string }{
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: Quit, run: "echo hi"}]
`, "want a list of strings, got a string"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: [a, b], quit: true}]
`, "want a string, got a list"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: Quit, quit: yes please}]
`, "want true or false, got a string"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: Quit, post: "http://x"}]
`, "want a mapping, got a string"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
window: {url: "http://x", zoom: {min: 0.5, max: 2, step: [0.1]}}
`, "window.zoom: want a number, got a list"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
window: {url: "http://x", zoom: {min: abc, max: 2, step: 0.1}}
`, "window.zoom: want a number, got a string"},
		{`
app: {name: a, id: b, icon: c, interval: 1s, quit: [{confirm: Quit now, buttons: Quit}]}
`, "app.quit[0].buttons: want a list of buttons"},
	}
	for _, c := range cases {
		got := parseErr(t, c.doc)
		if !strings.Contains(got, c.want) {
			t.Errorf("error = %q, want it to contain %q", got, c.want)
		}
		if strings.Contains(got, "yaml:") || strings.Contains(got, "line ") {
			t.Errorf("error = %q, want it free of yaml.v3's own wording", got)
		}
	}
}

// A single typo names one key; several name all of them, so the author fixes
// them in one pass rather than one build at a time.
func TestParseNamesEveryUnknownKeyAtOnce(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{txet: Quit, quti: true}]
`)
	for _, key := range []string{"txet", "quti"} {
		if !strings.Contains(got, key) {
			t.Errorf("error = %q, want it to quote %q", got, key)
		}
	}
	if !strings.Contains(got, "unknown keys") {
		t.Errorf("error = %q, want the plural form", got)
	}
}

// Every diagnostic has to say where in the document to look, because a
// menubar.yaml has no other landmark than its own paths.
func TestParseErrorsNameTheirPath(t *testing.T) {
	cases := []struct{ doc, want string }{
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: a}, {text: b, nope: 1}]
`, "menu[1]"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: a, menu: [{text: b, nope: 1}]}]
`, "menu[0].menu[0]"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
watch: {w: {run: [x], nope: 1}}
menu: [{text: Quit, quit: true}]
`, "watch.w"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
watch: {w: {run: [x], json: true, shape: {a: {b: nope}}}}
menu: [{text: Quit, quit: true}]
`, "watch.w.shape.a.b"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
watch: {w: {run: [x], json: true, shape: {a: [nope]}}}
menu: [{text: Quit, quit: true}]
`, "watch.w.shape.a[]"},
		{`
app: {name: a, id: b, icon: c, interval: 1s}
status: [{when: "a", nope: 1}]
menu: [{text: Quit, quit: true}]
`, "status[0]"},
	}
	for _, c := range cases {
		if got := parseErr(t, c.doc); !strings.Contains(got, c.want) {
			t.Errorf("error = %q, want it to name %q", got, c.want)
		}
	}
}

// The kind names appear in diagnostics, so they have to read as the document's
// own vocabulary rather than as Go constant names.
func TestKindsPrintTheirDocumentSpelling(t *testing.T) {
	types := map[TypeKind]string{
		TypeString: "string", TypeInt: "int", TypeDouble: "double",
		TypeBool: "bool", TypeAny: "any", TypeObject: "object", TypeList: "list",
		TypeKind(99): "unknown",
	}
	for k, want := range types {
		if got := k.String(); got != want {
			t.Errorf("TypeKind(%d) = %q, want %q", k, got, want)
		}
	}
	watches := map[watch.WatchKind]string{
		WatchRun: "run", WatchHTTP: "http", WatchExists: "exists", watch.WatchKind(99): "unknown",
	}
	for k, want := range watches {
		if got := k.String(); got != want {
			t.Errorf("WatchKind(%d) = %q, want %q", k, got, want)
		}
	}
	actions := map[menu.ActionKind]string{
		ActionNone: "none", ActionRun: "run", ActionOpen: "open",
		ActionPost: "post", ActionQuit: "quit", menu.ActionKind(99): "unknown",
	}
	for k, want := range actions {
		if got := k.String(); got != want {
			t.Errorf("ActionKind(%d) = %q, want %q", k, got, want)
		}
	}
}

// A submenu item that also carries an action is the one mistake whose symptom
// is nothing at all: the submenu opens and the action never runs.
func TestValidateNamesTheActionASubmenuWouldSupersede(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: c, interval: 1s}
menu: [{text: a, open: "http://x", menu: [{text: b, quit: true}]}]
`)
	if !strings.Contains(got, "open") {
		t.Errorf("error = %q, want it to name the action that would never run", got)
	}
}

// A name perch cannot use has to say which of the reasons applies, because the
// four failures are fixed in four different ways.
func TestParseRefusesEachKindOfUnusableName(t *testing.T) {
	cases := []struct{ name, want string }{
		{"", "cannot be empty"},
		{"_", "not a usable watch name"},
		{"my-fleet", "letters, digits and underscores"},
		{"9fleet", "letters, digits and underscores"},
		{"package", "reserved in CEL"},
		{"it", "each: binds its element"},
		{"init", "a name Swift reserves even after a dot"},
		{"Type", "a name Swift reserves even after a dot"},
		{"Protocol", "a name Swift reserves even after a dot"},
	}
	for _, c := range cases {
		got := parseErr(t, `
app: {name: a, id: b, icon: c, interval: 1s}
watch: {"`+c.name+`": {run: [x]}}
menu: [{text: Quit, quit: true}]
`)
		if !strings.Contains(got, c.want) {
			t.Errorf("watch %q: error = %q, want it to say %q", c.name, got, c.want)
		}
	}
}

func TestParseRefusesUnusableShapeFieldNames(t *testing.T) {
	for _, name := range []string{"", "_", "a-b", "9a", "package", "init"} {
		got := parseErr(t, `
app: {name: a, id: b, icon: c, interval: 1s}
watch: {w: {run: [x], json: true, shape: {"`+name+`": int}}}
menu: [{text: Quit, quit: true}]
`)
		if !strings.Contains(got, "watch.w.shape") {
			t.Errorf("field %q: error = %q, want it to name the shape", name, got)
		}
	}
}

// Every section says what it wants to be given, because the mistake is nearly
// always a mapping written where a list goes or the other way round.
func TestParseNamesTheShapeEachSectionTakes(t *testing.T) {
	cases := []struct{ doc, want string }{
		{"watch: [a]", "watch: want a mapping"},
		{"status: {a: b}", "status: want a list of rules"},
		{"menu: {a: b}", "menu: want a list of menu items"},
		{"menu: [{text: a, menu: {b: c}}]", "menu[0].menu: want a list"},
		{"menu: [[a]]", "want a menu item mapping"},
		{"menu: [nope]", `bare "nope" is not a menu item`},
		{"watch: {w: {run: [x], json: true, shape: [int, int]}}", "exactly one element"},
	}
	for _, c := range cases {
		got := parseErr(t, "app: {name: a, id: b, icon: c, interval: 1s}\n"+c.doc+"\n")
		if !strings.Contains(got, c.want) {
			t.Errorf("%s\n error = %q\n  want %q", c.doc, got, c.want)
		}
	}
}

// An empty document has no app: to report against, so it cannot come back as a
// nil dereference or as yaml.v3's own wording.
func TestParseRefusesAnEmptyDocument(t *testing.T) {
	for _, doc := range []string{"", "\n", "# just a comment\n", "---\n"} {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%q: want an error", doc)
		}
	}
}

// An anchor shares one declaration between two places, which is what a document
// with two watches against the same command is written with. The parser
// re-encodes each subtree on its own to reject unknown keys, so an anchor
// defined in a sibling subtree has to be expanded before that happens.
func TestParseFollowsAliasesAcrossSections(t *testing.T) {
	s, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
watch:
  one: {run: [x], json: true, shape: &job {id: string, node: string}}
  two: {run: [y], json: true, shape: *job}
menu:
  - &quit {text: Quit, quit: true}
  - separator
  - *quit
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, w := range s.Watches {
		if w.Shape == nil || len(w.Shape.Fields) != 2 {
			t.Errorf("watch %s: shape = %+v, want the two fields the anchor declares", w.Name, w.Shape)
		}
	}
	if len(s.Menu) != 3 || s.Menu[2].Text != "Quit" || s.Menu[2].Action.Kind != ActionQuit {
		t.Errorf("menu = %+v, want the aliased item expanded", s.Menu)
	}
}

// A cycle and a doubling chain are both short to write and unbounded to expand,
// so each has to come back as a diagnostic rather than as a hang.
func TestParseRefusesAliasesThatDoNotTerminate(t *testing.T) {
	bomb := "app: {name: a, id: b, icon: c, interval: 1s}\nmenu: &a0 [{text: q, quit: true}]\n"
	for i := 1; i < 24; i++ {
		bomb += "x" + strconv.Itoa(i) + ": &a" + strconv.Itoa(i) +
			" [*a" + strconv.Itoa(i-1) + ", *a" + strconv.Itoa(i-1) + "]\n"
	}
	for _, doc := range []string{
		"app: &x {name: a, id: b, icon: c, interval: 1s, self: *x}\nmenu: [{text: q, quit: true}]\n",
		bomb,
	} {
		done := make(chan error, 1)
		go func() { _, err := Parse([]byte(doc)); done <- err }()
		select {
		case err := <-done:
			if err == nil {
				t.Error("want a refusal for an alias that does not terminate")
			}
		case <-time.After(20 * time.Second):
			t.Fatal("Parse did not return; an alias expansion ran away")
		}
	}
}

// yaml.v3 drops a null key on the way into a struct, so nothing downstream
// would say it means nothing.
func TestANullKeyIsAnUnknownKey(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for doc, want := range map[string]string{
		head + "menu: [{text: a, null: true}]":                                                     "menu[0]: unknown key null",
		head + "menu: [{text: a, ~: true}]":                                                        "menu[0]: unknown key null",
		head + "menu: [{text: a, post: {url: 'http://x', null: 1}}]":                               "menu[0].post: unknown key null",
		head + "window: {url: 'http://x', zoom: {min: 0.5, max: 2, step: 0.1, null: 1}}\nmenu: []": "window.zoom: unknown key null",
		"app: {name: a, id: b, icon: c, interval: 1s, null: 1}\nmenu: []":                          "app: unknown key null",
	} {
		if got := parseErr(t, doc+"\n"); got != want {
			t.Errorf("%s: error = %q, want %q", doc, got, want)
		}
	}
	s, err := Parse([]byte(head + "menu: [{text: a, post: {url: 'http://x', body: {null: 1}}}]\n"))
	if err != nil {
		t.Fatalf("a null key in a post body: %v", err)
	}
	if got := s.Menu[0].Action.PostBody; got != `{"null":1}` {
		t.Errorf("body = %s, want the key's text kept", got)
	}
}

// A hole can add digits to a port or end it, but take none away.
func TestAPortNothingListensOnIsRefused(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for port, refused := range map[string]bool{
		"65535": false, "65536": true, "0": true,
		"{{w.ok}}": false, "65535{{w.ok}}": false, "{{w.ok}}65535": false, "0{{w.ok}}": false,
		"65536{{w.ok}}": true, "655{{w.ok}}36": true, "8080{{w.ok}}items": false,
	} {
		docs := []string{"menu: [{text: a, post: {url: 'http://{{w.ok}}h:" + port + "/{{w.ok}}'}}]\n"}
		if !strings.Contains(port, "{") {
			docs = append(docs, "watch: {w: {http: 'http://h:"+port+"'}}\n", "window: {url: 'http://h:"+port+"/'}\n")
		}
		for _, doc := range docs {
			_, err := Parse([]byte(head + doc))
			if (err != nil) != refused || refused && !strings.Contains(err.Error(), "a port is 1 to 65535") {
				t.Errorf("%s: err = %v, want refused = %v", doc, err, refused)
			}
		}
	}
}

// The app requests post.url once its holes are filled, so a hole in the host or
// port may give the / that ends it, whatever is written behind.
func TestAHoleMayEndAPostURLsHost(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for url, refused := range map[string]bool{
		"http://localhost:8080{{w.ok}}refresh":        false,
		"http://localhost:{{w.ok}}refresh":            false,
		"http://localhost{{w.ok}}items:all":           false,
		"{{'https'}}://localhost:8080{{w.ok}}refresh": false,
		"http://:{{w.ok}}@h{{w.ok}}refresh":           false,
		"http://[::1]{{w.ok}}refresh":                 false,
		"http://[::1]{{w.ok}}/refresh":                false,
		"http://[{{w.ok}}]:8080/":                     false,
		"http://[fe80::{{w.ok}}%25en0]/":              false,
		"http://[{{w.ok}}refresh":                     false,
		"http://localhost:65536{{w.ok}}refresh":       true,
		"http://{{w.ok}}:65536/refresh":               true,
		"http://[::1]{{w.ok}}:65536/":                 true,
		"http://localhost{{w.ok}}items%zz":            true,
		"http://localhost/{{w.ok ? 'a' : 'b'}}%zz":    true,
		"http://:{{w.ok}}refresh":                     true,
		"http://localhost:abcd/{{w.ok}}":              true,
		"http://a b/{{w.ok}}":                         true,
		"http://h:%{{w.ok}}/":                         true,
		"http://[zz{{w.ok}}]/":                        true,
	} {
		_, err := Parse([]byte(head + "menu: [{text: a, post: {url: " + strconv.Quote(url) + "}}]\n"))
		if (err != nil) != refused {
			t.Errorf("%s: err = %v, want refused = %v", url, err, refused)
		}
	}
}

// A hole that writes out a literal is known at build, so an action it breaks is
// refused, as one written without the hole is. One that has to be evaluated may
// give anything.
func TestAnActionIsReadThroughItsLiteralHoles(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for action, want := range map[string]string{
		`run: ['{{"/opt/tools/"}}report=prod']`:               "",
		`run: ['{{w.dir}}report=prod']`:                       "",
		`run: ['{{"A"}}=prod']`:                               "run: sets variables but names no command",
		`run: ['{{""}}=prod', tool]`:                          `run[0]: "{{\"\"}}=prod" names no variable`,
		`run: ['{{""}}']`:                                     "run[0]: empty",
		`run: ['{{" "}} {{""}}']`:                             "run[0]: empty",
		`run: ['{{w.dir}}']`:                                  "",
		`run: ['{{""}}{{w.dir}}']`:                            "",
		`run: ['{{0}}', '{{true}}']`:                          "",
		`run: [/bin/echo, '{{"a\u0000b"}}']`:                  "run[1]: holds a NUL",
		`run: [/bin/echo, '{{"a\u0000b" + w.dir}}']`:          "",
		`run: ['{{"{{"}}=x']`:                                 "run: sets variables but names no command",
		`run: ['{{"{{\"\"}}"}}']`:                             "",
		`open: '{{"/tmp/a\u0000b"}}'`:                         "open: ",
		`open: '{{""}}'`:                                      "open: ",
		`open: '{{w.dir}}'`:                                   "",
		`post: {url: 'http:{{"//"}}localhost:65536/reload'}`:  "a port is 1 to 65535",
		`post: {url: 'http:{{"//"}}localhost:65535/reload'}`:  "",
		`post: {url: 'http:{{w.dir}}localhost:65536/reload'}`: "",
		`post: {url: 'http://localhost:{{"70000"}}/api'}`:     "a port is 1 to 65535",
		`post: {url: 'http://localhost:{{70000}}/api'}`:       "a port is 1 to 65535",
		`post: {url: 'http://localhost:{{w.port}}/api'}`:      "",
		`post: {url: 'http://localhost/{{"{{"}}'}`:            "",
		`post: {url: 'http://localhost/{{"\u0000"}}'}`:        "is not an http:// or https:// URL",
		`post: {url: 'http://localhost{{"/items"}}:65536'}`:   "",
	} {
		_, err := Parse([]byte(head + "menu: [{text: a, " + action + "}]\n"))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: err = %v, want %q", action, err, want)
		}
	}
}

// The empty name would go into the command's environment, and set nothing.
func TestASettingAheadOfACommandNamesAVariable(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for run, at := range map[string]string{
		`["=C", locale]`:         "[0]: \"=C\" names no variable",
		`[LANG=C, "=C", locale]`: "[1]: \"=C\" names no variable",
		`[echo, "=C"]`:           "",
	} {
		for doc, path := range map[string]string{
			"watch: {w: {run: " + run + "}}":      "watch.w.run",
			"menu: [{text: a, run: " + run + "}]": "menu[0].run",
		} {
			_, err := Parse([]byte(head + doc + "\n"))
			if at == "" && err != nil || at != "" && (err == nil || !strings.Contains(err.Error(), path+at)) {
				t.Errorf("%s: err = %v, want %q", doc, err, path+at)
			}
		}
	}
}

// env, which the app runs argv through, prints its environment and exits 0
// when it is given variables and no command.
func TestARunThatOnlySetsVariablesNamesNoCommand(t *testing.T) {
	const head = "app: {name: a, id: b, icon: c, interval: 1s}\n"
	for doc, want := range map[string]string{
		"watch: {w: {run: [LANG=C]}}":                  "watch.w.run: sets variables but names no command",
		"menu: [{text: a, run: [LANG=C, TZ=UTC]}]":     "menu[0].run: sets variables but names no command",
		"menu: [{text: a, run: [LANG=C, '', --now]}]":  "menu[0].run[1]: empty",
		"menu: [{text: a, run: ['TZ={{ \"UTC\" }}']}]": "menu[0].run: sets variables but names no command",
	} {
		if got := parseErr(t, head+doc+"\n"); !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want %q", doc, got, want)
		}
	}
}
