package spec

import (
	"strconv"
	"strings"
	"testing"
)

func parseErr(t *testing.T, doc string) string {
	t.Helper()
	_, err := Parse([]byte(doc))
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return err.Error()
}

func TestValidateRequiresAppName(t *testing.T) {
	got := parseErr(t, `
app: {id: b, icon: circle, interval: 1s}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "app.name") {
		t.Errorf("error = %q, want it to name app.name", got)
	}
}

func TestValidateRequiresAppID(t *testing.T) {
	got := parseErr(t, `
app: {name: a, icon: circle, interval: 1s}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "app.id") {
		t.Errorf("error = %q, want it to name app.id", got)
	}
}

func TestValidateRequiresPositiveInterval(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 0s}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "app.interval") {
		t.Errorf("error = %q, want it to name app.interval", got)
	}
}

func TestValidateRejectsUnknownTopLevelKey(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menus: []
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "menus") {
		t.Errorf("error = %q, want it to quote the unknown key", got)
	}
}

func TestValidateRejectsShapeWithoutJSON(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: [x], shape: {n: int}}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "shape") {
		t.Errorf("error = %q, want it to explain shape needs json", got)
	}
}

func TestValidateRejectsJSONOnExistsWatch(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {exists: /tmp/x, json: true}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "json") {
		t.Errorf("error = %q, want it to say an exists watch has no output", got)
	}
}

func TestValidateAcceptsTheDesignDocExample(t *testing.T) {
	_, err := Parse([]byte(`
app:
  name: onto
  id: dev.onto.menubar
  icon: rectangle.3.group
  interval: 5s
watch:
  fleet:
    run: [onto, top, --once, --json]
    json: true
    shape:
      nodes: [{name: string, up: bool}]
      jobs: [{id: string, node: string, cmd: string}]
status:
  - when: "!fleet.ok"
    icon: exclamationmark.triangle
  - when: "fleet.data.jobs.size() == 0"
    dim: true
  - badge: "fleet.data.jobs.size()"
menu:
  - text: "{{fleet.data.nodes.size()}} nodes · {{fleet.data.jobs.size()}} running"
  - separator
  - each: fleet.data.jobs
    text: "{{it.node}} — {{it.cmd}}"
    menu:
      - {text: Logs,  run: [onto, logs, "{{it.id}}"]}
      - {text: Prune, run: [onto, prune, "{{it.id}}"]}
      - {text: Kill,  run: [onto, kill, "{{it.id}}"]}
  - separator
  - {text: Quit, quit: true}
`))
	if err != nil {
		t.Fatalf("the design doc's own example must parse: %v", err)
	}
}

func TestValidateRejectsUnguardedStatusRuleBeforeOthers(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
status:
  - {badge: "1"}
  - {when: "true", icon: circle}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "last") {
		t.Errorf("error = %q, want it to say an unguarded rule must be last", got)
	}
}

func TestValidateRejectsActionOnAnItemWithASubmenu(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu:
  - text: More
    run: [ls]
    menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "submenu") {
		t.Errorf("error = %q, want it to explain a submenu supersedes an action", got)
	}
}

func TestValidateRejectsWatchNameThatIsNotAnIdentifier(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {my-fleet: {run: [x]}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "my-fleet") {
		t.Errorf("error = %q, want it to quote the unusable name", got)
	}
}

func TestValidateRejectsWatchNamedIt(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {it: {run: [x]}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "each:") {
		t.Errorf("error = %q, want it to explain that each: binds it", got)
	}
}

func TestValidateRejectsWatchNameReservedInCEL(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {package: {run: [x]}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "reserved") {
		t.Errorf("error = %q, want it to say the name is reserved", got)
	}
}

func TestValidateRejectsShapeFieldThatIsNotAnIdentifier(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: [x], json: true, shape: {content-type: string}}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "content-type") {
		t.Errorf("error = %q, want it to quote the unusable field", got)
	}
}

func TestValidateRejectsShapeFieldNamedSelf(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: [x], json: true, shape: {self: string}}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "self") {
		t.Errorf("error = %q, want it to name the field", got)
	}
}

func TestValidateRejectsDuplicateShapeField(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: [x], json: true, shape: {n: [{id: string, id: int}]}}}
menu: [{text: Quit, quit: true}]
`)
	if want := `watch.w.shape.n[0]: "id" is written twice in one mapping`; !strings.Contains(got, want) {
		t.Errorf("error = %q, want it to mention %q", got, want)
	}
}

func TestValidateRejectsEmptyWatchRun(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: []}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "watch.w.run") {
		t.Errorf("error = %q, want it to name watch.w.run", got)
	}
}

func TestValidateRejectsEmptyItemRun(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu: [{text: Go, run: []}]
`)
	if !strings.Contains(got, "menu[0].run") {
		t.Errorf("error = %q, want it to name menu[0].run", got)
	}
}

func TestValidateRejectsPostWithoutURL(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu: [{text: Ping, post: {body: {a: 1}}}]
`)
	if !strings.Contains(got, "url") {
		t.Errorf("error = %q, want it to say post needs a url", got)
	}
}

func TestValidateRejectsUnknownWatchKey(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch: {w: {run: [x], jsno: true}}
menu: [{text: Quit, quit: true}]
`)
	if !strings.Contains(got, "jsno") {
		t.Errorf("error = %q, want it to quote the misspelled key", got)
	}
}

func TestUnknownKeyErrorNamesOnlyThePathAndTheKey(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu: [{text: T, txet: no}]
`)
	if got != `menu[0]: unknown key "txet"` {
		t.Errorf("error = %q, want it to name just the item and the key", got)
	}
}

// install joins app.name onto ~/Applications and uninstall calls RemoveAll on
// the result, so a name that walks out of that directory removes something else.
func TestValidateRejectsAppNameThatEscapesItsDirectory(t *testing.T) {
	for _, name := range []string{"../../tmp/x", ".", "..", ".hidden"} {
		got := parseErr(t, `
app: {name: `+strconv.Quote(name)+`, id: dev.a, icon: circle, interval: 1s}
menu: [{text: Quit, quit: true}]
`)
		if !strings.Contains(got, "app.name") {
			t.Errorf("name %q: error = %q, want it to name app.name", name, got)
		}
	}
}

// macOS takes a backslash in a file name, and no path can hold a NUL.
func TestAppNameIsWhatMacOSTakesAsAFileName(t *testing.T) {
	doc := func(name string) string {
		return "app: {name: " + strconv.Quote(name) + ", id: dev.a, icon: circle, interval: 1s}\nmenu: [{text: Quit, quit: true}]\n"
	}
	if s := parse(t, doc(`Team\Ops`)); s.App.Name != `Team\Ops` {
		t.Errorf("name = %q", s.App.Name)
	}
	if got := parseErr(t, doc("a\x00b")); !strings.Contains(got, "app.name") || !strings.Contains(got, "NUL") {
		t.Errorf("error = %q, want it to name app.name and the NUL", got)
	}
}

func TestAPathHoldsNoNUL(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	for doc, at := range map[string]string{
		`watch: {w: {exists: "/tmp/a\0.json"}}`:                       "watch.w.exists",
		`watch: {w: {launchagent: dev.a.w, plist: "/tmp/a\0.plist"}}`: "watch.w.plist",
		`menu: [{text: a, open: "/tmp/a\0"}]`:                         "menu[0].open",
	} {
		if got := parseErr(t, app+doc); !strings.HasPrefix(got, at+": ") || !strings.Contains(got, "NUL") {
			t.Errorf("%s: error = %q, want it to name %s and the NUL", doc, got, at)
		}
	}
}

func TestValidateRejectsAppIDThatIsNotABundleIdentifier(t *testing.T) {
	for _, id := range []string{"../evil", "dev/a", "", ".dev.a"} {
		got := parseErr(t, `
app: {name: a, id: `+strconv.Quote(id)+`, icon: circle, interval: 1s}
menu: [{text: Quit, quit: true}]
`)
		if !strings.Contains(got, "app.id") {
			t.Errorf("id %q: error = %q, want it to name app.id", id, got)
		}
	}
}

// Read as left out, a condition cleared during an edit would make its rule
// apply at every poll.
func TestAnEmptyConditionIsNotAMissingOne(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s"
	for where, doc := range map[string]string{
		"status[0].when":   app + "}\nstatus: [{when: \"\", dim: true}]\n",
		"app.quit[0].when": app + ", quit: [{when: \"\", confirm: sure}]}\n",
		"menu[0].when":     app + "}\nmenu: [{text: a, when: \"\"}]\n",
		"state.up":         app + "}\nstate: [{up: \"\"}]\n",
	} {
		if got := parseErr(t, doc); !strings.Contains(got, where+": empty") {
			t.Errorf("error = %q, want it to name %s", got, where)
		}
	}
	parse(t, app+", quit: [{confirm: sure}]}\nstate: [{up: }]\nstatus: [{dim: true}]\nmenu: [{text: a}]\n")
}

// Uninstall finds an app by ParseIdentity, so it has to read a name as build does.
func TestAppStringsAreNotCoerced(t *testing.T) {
	for where, doc := range map[string]string{
		"app.name":            "app: {name: true, id: dev.a, icon: circle, interval: 1s}",
		"app.id":              "app: {name: a, id: 123, icon: circle, interval: 1s}",
		"app.icon":            "app: {name: a, id: dev.a, icon: 1.5, interval: 1s}",
		"app.sign":            "app: {name: a, id: dev.a, icon: circle, interval: 1s, sign: 42}",
		"app.quit[0].confirm": "app: {name: a, id: dev.a, icon: circle, interval: 1s, quit: [{confirm: true}]}",
		"window.title":        "app: {name: a, id: dev.a, icon: circle, interval: 1s}\nwindow: {url: \"http://x/\", title: 2048}",
	} {
		want := where + ": want a string"
		if got := parseErr(t, doc); !strings.Contains(got, want) {
			t.Errorf("error = %q, want %q", got, want)
		}
		if where != "app.name" && where != "app.id" {
			continue
		}
		if _, err := ParseIdentity([]byte(doc)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseIdentity = %v, want %q", err, want)
		}
	}
	const quoted = "x: &n \"123\"\napp: {name: *n, id: \"123\"}"
	if s, err := ParseIdentity([]byte(quoted)); err != nil || s.App.Name != "123" || s.App.ID != "123" {
		t.Errorf("ParseIdentity of quoted digits = %+v, %v", s, err)
	}
}

// Uninstall removes the app ParseIdentity names, so it must not pick one of two,
// and must still find it in a file that no longer builds.
func TestParseIdentityReadsOneAppAndNothingElse(t *testing.T) {
	const app = "app: {name: a, id: dev.a}\n"
	if _, err := ParseIdentity([]byte(app + "---\napp: {name: b, id: dev.b}\n")); err == nil || !strings.Contains(err.Error(), "want one YAML document") {
		t.Errorf("two documents: error = %v, want a refusal", err)
	}
	if s, err := ParseIdentity([]byte(app + "menu: [{text: a, text: b}]\n")); err != nil || s.App.ID != "dev.a" {
		t.Errorf("a duplicate key in menu: %+v, %v", s, err)
	}
	for _, doc := range []string{
		"app: {name: a, id: dev.a, interval: 1s, interval: 5s}\n",
		app + "menu: []\nmenu: []\n",
		"x: &x {id: dev.a}\napp: {<<: *x, name: a}\n",
		"x: &x {id: dev.b, name: a}\napp: {id: dev.a, <<: *x}\n",
		"x: [&x {name: a}, &y {name: b, id: dev.a}]\napp: {<<: [*x, *y]}\n",
		"x: &x {name: a, id: dev.a}\napp: *x\n",
		"app: &a {<<: *a, name: a, id: dev.a}\n",
	} {
		if s, err := ParseIdentity([]byte(doc)); err != nil || s.App.Name != "a" || s.App.ID != "dev.a" {
			t.Errorf("%s = %+v, %v; want a and dev.a", doc, s, err)
		}
	}
	for doc, want := range map[string]string{
		app + "app: {name: b, id: dev.b}\n":                                     `"app" is written twice`,
		"app: {name: a, name: b, id: dev.a}\n":                                  `app: "name" is written twice`,
		"app: {name: a, id: dev.a, id: dev.a}\n":                                `app: "id" is written twice`,
		"x: [&x {id: dev.a}, &y {id: dev.b}]\napp: {name: a, <<: *x, <<: *y}\n": `app: "<<" is written twice`,
		"app: {name: a}\n":            "app.id: required",
		"app: &a {<<: *a, name: a}\n": "app.id: required",
	} {
		if _, err := ParseIdentity([]byte(doc)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", doc, err, want)
		}
	}
	if _, err := ParseIdentity(nil); err == nil || !strings.Contains(err.Error(), "app.name: required") {
		t.Errorf("an empty file: error = %v, want app.name required", err)
	}
}

func TestValidateRejectsAnActionWithNoCommand(t *testing.T) {
	got := parseErr(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu: [{text: Go, run: ["", "--refresh"]}]
`)
	if !strings.Contains(got, "menu[0].run[0]: empty") {
		t.Errorf("error = %q, want it to name the empty command", got)
	}
}

// yaml.v3 leaves a null out of a []string, and the command would run without
// the argument it stands for.
func TestANullIsNotAnArgument(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	for doc, want := range map[string]string{
		"menu: [{text: a, run: [tool, --profile, null, list]}]\n": "menu[0].run[2]: want a string",
		"watch: {w: {run: [tool, ~]}}\n":                          "watch.w.run[1]: want a string",
	} {
		if got := parseErr(t, app+doc); !strings.HasPrefix(got, want) {
			t.Errorf("%s error = %q, want it to start %q", doc, got, want)
		}
	}
	s := parse(t, app+"menu: [{text: a, run: [tool, \"\"]}]\n")
	if got := s.Menu[0].Action.Run; len(got) != 2 {
		t.Errorf("run = %q, want the empty argument kept", got)
	}
}
