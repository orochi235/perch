package spec

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/spec/watch"
)

const watchDoc = `
app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 5s}
watch:
  fleet:
    run: [onto, top, --once, --json]
    json: true
  server:
    http: http://127.0.0.1:8080/health
  plist:
    exists: ~/Library/LaunchAgents/dev.onto.plist
menu:
  - {text: Quit, quit: true}
`

func TestParseWatchKinds(t *testing.T) {
	s, err := Parse([]byte(watchDoc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(s.Watches) != 3 {
		t.Fatalf("got %d watches, want 3", len(s.Watches))
	}
	w := s.Watches[0]
	if w.Name != "fleet" || w.Kind != WatchRun {
		t.Errorf("watch 0 = %q/%v, want fleet/run", w.Name, w.Kind)
	}
	if got, want := len(w.Run), 4; got != want {
		t.Fatalf("fleet.run has %d args, want %d", got, want)
	}
	if w.Run[0] != "onto" || w.Run[3] != "--json" {
		t.Errorf("fleet.run = %v", w.Run)
	}
	if !w.JSON {
		t.Error("fleet.json = false, want true")
	}
	if s.Watches[1].Kind != WatchHTTP || s.Watches[1].HTTP != "http://127.0.0.1:8080/health" {
		t.Errorf("watch 1 = %v/%q", s.Watches[1].Kind, s.Watches[1].HTTP)
	}
	if s.Watches[2].Kind != WatchExists || s.Watches[2].Exists == "" {
		t.Errorf("watch 2 = %v/%q", s.Watches[2].Kind, s.Watches[2].Exists)
	}
}

func TestParseWatchesKeepDocumentOrder(t *testing.T) {
	s, err := Parse([]byte(watchDoc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []string{"fleet", "server", "plist"}
	for i, name := range want {
		if s.Watches[i].Name != name {
			t.Errorf("watch %d = %q, want %q", i, s.Watches[i].Name, name)
		}
	}
}

func TestParseWatchRejectsTwoKinds(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
watch:
  both:
    run: [ls]
    http: http://example.com
menu: [{text: Quit, quit: true}]
`))
	if err == nil {
		t.Fatal("want error for a watch with two kinds, got nil")
	}
}

func TestParseWatchRejectsNoKind(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: a, id: b, icon: c, interval: 1s}
watch:
  empty:
    json: true
menu: [{text: Quit, quit: true}]
`))
	if err == nil {
		t.Fatal("want error for a watch with no kind, got nil")
	}
}

func TestRunWatchTimeout(t *testing.T) {
	doc := func(watch string) string {
		return "app: {name: a, id: dev.a, icon: circle, interval: 5s}\nwatch:\n  w: " + watch + "\nmenu:\n  - {text: Quit, quit: true}\n"
	}
	for watch, want := range map[string]time.Duration{
		"{run: [true]}":               watch.DefaultRunTimeout,
		"{run: [true], timeout: 90s}": 90 * time.Second,
	} {
		s, err := Parse([]byte(doc(watch)))
		if err != nil {
			t.Fatalf("%s: %v", watch, err)
		}
		if got := s.Watches[0].Timeout; got != want {
			t.Errorf("%s: timeout %v, want %v", watch, got, want)
		}
	}
	for _, watch := range []string{
		"{run: [true], timeout: soon}",
		"{run: [true], timeout: 0s}",
		"{run: [true], timeout: -1s}",
		"{http: 'http://x', timeout: 5s}",
	} {
		if _, err := Parse([]byte(doc(watch))); err == nil {
			t.Errorf("%s: parsed, want an error", watch)
		}
	}
}

func TestRunNeedsACommandButTakesAnEmptyArgument(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	if got := parseErr(t, app+`watch: {w: {run: ["", --json]}}`); !strings.Contains(got, "watch.w.run[0]") {
		t.Errorf("error = %q, want it to name watch.w.run[0]", got)
	}
	if got := parseErr(t, app+`watch: {w: {run: [echo, "a\0b"]}}`); !strings.Contains(got, "watch.w.run[1]: holds a NUL") {
		t.Errorf("error = %q, want it to refuse the NUL in watch.w.run[1]", got)
	}
	parse(t, app+`watch: {w: {run: [x, ""]}}`)
}

// A watch has no holes, so a = in braces sets a variable, as Watcher.run has it.
func TestAWatchsBracesAreReadAsWritten(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	for run, want := range map[string]string{
		`['{{MODE=prod}}']`:                         "watch.w.run: sets variables but names no command",
		`['FILTER={{name=value}}']`:                 "watch.w.run: sets variables but names no command",
		`['LANG={{locale}}', '{{profile=dev}}']`:    "watch.w.run: sets variables but names no command",
		`['{{name=value}}', '']`:                    "watch.w.run[1]: empty",
		`['FILTER={{name=value}}', tool]`:           "",
		`[docker, ps, --format, '{{json .}}', a=b]`: "",
	} {
		_, err := Parse([]byte(app + "watch: {w: {run: " + run + "}}\n"))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: err = %v, want %q", run, err, want)
		}
	}
	parse(t, app+`menu: [{text: a, run: ['{{a == b ? "x" : "y"}}']}]`)
}

func TestRunRefusesANullArgument(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	for doc, at := range map[string]string{
		`watch: {w: {run: [printf, "%s:%s", null, ready]}}`: "watch.w.run[2]: ",
		"watch:\n  w:\n    run:\n      - echo\n      -\n":   "watch.w.run[1]: ",
		`menu: [{text: a, run: [echo, ~, ready]}]`:          "menu[0].run[1]: ",
		`menu: [{text: a, run: [echo, {b: c}]}]`:            "menu[0].run[1]: want a string, got a mapping",
		`menu: [{text: a, run: echo}]`:                      "menu[0].run: want a list of strings, got a string",
	} {
		if got := parseErr(t, app+doc); !strings.Contains(got, at) {
			t.Errorf("%s: error = %q, want it to mention %q", doc, got, at)
		}
	}
	s := parse(t, app+`watch: {w: {run: [sleep, 5, "", true]}}`)
	if got := s.Watches[0].Run; !slices.Equal(got, []string{"sleep", "5", "", "true"}) {
		t.Errorf("run = %q, want each argument as written", got)
	}
}

// A key written with nothing in it, or with false, is still a key: read as one
// left out, it would slip past the rules on which keys go together.
func TestAWatchKeyCountsWhateverItHolds(t *testing.T) {
	const app = "app: {name: a, id: dev.a, icon: circle, interval: 1s}\n"
	for w, want := range map[string]string{
		`{run: [uptime], http: ""}`:           "watch.w: has [run http]",
		`{run: null, exists: /tmp/x}`:         "watch.w: has [run exists]",
		`{exists: /tmp/x, timeout: ""}`:       "watch.w: timeout bounds a run watch",
		`{exists: /tmp/x, plist: null}`:       "watch.w: plist says where a launchagent watch",
		`{exists: /tmp/x, json: false}`:       "watch.w: json has no meaning on an exists watch",
		`{launchagent: dev.a.x, json: false}`: "watch.w: json has no meaning on a launchagent watch",
		`{run: [x], timeout: ""}`:             "watch.w.timeout: empty",
		`{run: [x], json: null}`:              "watch.w.json: want true or false, got nothing",
		`{launchagent: dev.a.x, plist: ""}`:   "watch.w.plist: empty",
		`{exists: " "}`:                       "watch.w.exists: empty",
		`{exists: false}`:                     `watch.w.exists: want a string, got true or false; quote it: "false"`,
	} {
		if got := parseErr(t, app+"watch: {w: "+w+"}"); !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want it to mention %q", w, got, want)
		}
	}
	if w := parse(t, app+`watch: {w: {run: [x], json: false}}`).Watches[0]; w.JSON {
		t.Error("json: false on a run watch read as true")
	}
}
