package preview

import (
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

// jobs is the docs' own example: a run watch with a declared shape, rules that
// branch on it, and an each: with a submenu.
const jobs = `
app: {name: onto, id: dev.onto.menubar, icon: rectangle.3.group, interval: 5s}
watch:
  fleet:
    run: [onto, top, --once, --json]
    json: true
    shape:
      nodes: [{name: string, up: bool}]
      jobs:  [{id: string, node: string, cmd: string}]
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
      - {text: Logs, run: [onto, logs, "{{it.id}}"]}
  - separator
  - {text: Quit, quit: true}
`

// net covers the kinds jobs does not: an http watch, an exists watch, artwork
// for an icon, the open and post actions, and menu item icons.
const net = `
app: {name: net, id: dev.net.menubar, icon: circle, interval: 10s}
watch:
  server:
    http: http://127.0.0.1:8765/health
    json: true
  plist:
    exists: ~/Library/LaunchAgents/dev.net.plist
status:
  - when: "!plist.ok"
    icon: circle.dashed
  - when: "!server.ok"
    icon: {asset: alarm}
    dim: true
  - badge: "string(server.data.sessions.size())"
menu:
  - {text: Open, icon: safari, open: "http://127.0.0.1:8765"}
  - {text: Ping, icon: {asset: alarm}, post: {url: "http://127.0.0.1:8765/ping", body: {source: menubar}}}
  - {text: Quit, quit: true}
  - {text: Reported, open: "{{server.out}}"}
`

func parse(t *testing.T, doc string) *spec.Spec {
	t.Helper()
	s, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	return s
}

func state(t *testing.T, s *spec.Spec, name, src string) State {
	t.Helper()
	st, err := ParseState(name, []byte(src), s)
	if err != nil {
		t.Fatalf("ParseState(%s): %v", name, err)
	}
	return st
}

func render(t *testing.T, s *spec.Spec, states []State) []Frame {
	t.Helper()
	if _, err := exec.LookPath("swiftc"); err != nil {
		t.Skip("swiftc not on PATH")
	}
	frames, err := Renderer{}.Render(t.Context(), s, states)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(frames) != len(states) {
		t.Fatalf("got %d frames for %d states", len(frames), len(states))
	}
	return frames
}

// A state naming something the file does not declare is the mistake worth
// catching: it renders a menu that silently ignores what the page stated.
func TestParseStateRefusesAWatchTheFileDoesNotDeclare(t *testing.T) {
	_, err := ParseState("healthy", []byte("fleat: {out: '{}'}\n"), parse(t, jobs))
	if err == nil {
		t.Fatal("a state naming no declared watch was accepted")
	}
	if got := err.Error(); !strings.Contains(got, "fleat") || !strings.Contains(got, "fleet") {
		t.Errorf("the error names neither the typo nor what is declared: %s", got)
	}
}

func TestParseStateRefusesAKeyTheKindDoesNotBind(t *testing.T) {
	_, err := ParseState("healthy", []byte("fleet: {status: 503}\n"), parse(t, jobs))
	if err == nil {
		t.Fatal("status was accepted on a run watch")
	}
}

func TestParseStateRefusesAMappingForAnExistsWatch(t *testing.T) {
	_, err := ParseState("gone", []byte("plist: {code: 1}\n"), parse(t, net))
	if err == nil {
		t.Fatal("a mapping was accepted for an exists watch")
	}
}

// out: is what the command printed, and a JSON-printing command is far easier
// to state as the document itself than as a quoted string.
func TestParseStateWritesStructuredOutAsJSON(t *testing.T) {
	st := state(t, parse(t, jobs), "healthy", "fleet:\n  out:\n    jobs: [{id: a&b}]\n")
	got := st.Watches["fleet"].Out
	if got == nil {
		t.Fatal("no out recorded")
	}
	if *got != `{"jobs":[{"id":"a&b"}]}` {
		t.Errorf("out = %s", *got)
	}
}

func TestParseStateKeepsDatesAndNumericKeysInStructuredOut(t *testing.T) {
	st := state(t, parse(t, jobs), "healthy", "fleet:\n  out: {200: ok, date: 2026-12-18}\n")
	if got := st.Watches["fleet"].Out; got == nil || *got != `{"200":"ok","date":"2026-12-18"}` {
		t.Errorf("out = %v", got)
	}
}

// err: is the text a command wrote to stderr, which has no JSON shorthand.
func TestParseStateRefusesStructuredErr(t *testing.T) {
	for _, src := range []string{"fleet: {err: {permission: denied}}", "fleet: {err: [denied]}"} {
		_, err := ParseState("x", []byte(src), parse(t, jobs))
		if err == nil || !strings.Contains(err.Error(), "fleet: err: want text") {
			t.Errorf("%s: err = %v, want the structure refused", src, err)
		}
	}
}

func TestParseStateReadsAnAliasAsWhatItPointsAt(t *testing.T) {
	st := state(t, parse(t, jobs), "healthy", "fleet: {out: &env staging, err: *env}\n")
	got := st.Watches["fleet"].Err
	if got == nil || *got != "staging" {
		t.Errorf("err = %v, want staging", got)
	}
}

const mergeDoc = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
watch:
  first: {run: [a]}
  second: {run: [b]}
use:
  daemon:
    service: {label: dev.example.daemon}
menu:
  - outlet
  - {text: Quit, quit: true}
`

func TestParseStateMergesAsYAMLDoes(t *testing.T) {
	s := parse(t, mergeDoc)
	failed := func(st State, watch string, code int) {
		t.Helper()
		got := st.Watches[watch]
		if got.Code == nil || *got.Code != code || got.Err == nil || *got.Err != "offline" {
			t.Errorf("%s: %s = %+v, want code %d and err offline", st.Name, watch, got, code)
		}
	}
	running := func(st State) {
		t.Helper()
		got := st.Watches["daemon.agent"]
		if got.Running == nil || !*got.Running || got.Pid == nil || *got.Pid != 42 {
			t.Errorf("%s: daemon.agent = %+v, want it running with pid 42", st.Name, got)
		}
	}

	sample := state(t, s, "sample", "first: &failed {code: 1, err: offline}\nsecond: {<<: *failed, code: 2}\n")
	failed(sample, "first", 1)
	failed(sample, "second", 2)
	running(state(t, s, "use", "daemon: {<<: {agent: {running: true, pid: 42}}}\n"))
	top := state(t, s, "top", "<<: {first: {code: 1, err: offline}, daemon: {agent: {running: true, pid: 42}}}\nsecond: {code: 2, err: offline}\n")
	failed(top, "first", 1)
	failed(top, "second", 2)
	running(top)
}

func TestParseStateSaysWhatAMergeTakes(t *testing.T) {
	s := parse(t, mergeDoc)
	for _, src := range []string{"<<: 3", "first: {<<: 3}", "daemon: {<<: 3}", "daemon: {agent: {<<: 3}}"} {
		_, err := ParseState("x", []byte(src), s)
		if err == nil || !strings.Contains(err.Error(), "<< merges a mapping or a list of mappings") {
			t.Errorf("%s: err = %v, want it to say what << takes", src, err)
		}
	}
}

func TestRenderShowsWhatTheStatusItemAndMenuSay(t *testing.T) {
	s := parse(t, jobs)
	out := `{"nodes": [{"name": "studio", "up": true}], "jobs": [{"id": "j1", "node": "studio", "cmd": "render"}, {"id": "j2", "node": "studio", "cmd": "encode"}]}`
	frames := render(t, s, []State{
		state(t, s, "busy", "fleet:\n  out: '"+out+"'\n"),
		state(t, s, "idle", "fleet:\n  out: '{\"nodes\": [], \"jobs\": []}'\n"),
		state(t, s, "unreachable", "fleet:\n  code: 3\n  err: no such command\n"),
		state(t, s, "silent", ""),
	})

	busy := frames[0]
	if busy.Face.Icon.Symbol != "rectangle.3.group" || busy.Face.Badge != "2" || busy.Face.Dim {
		t.Errorf("busy shows %+v", busy.Face)
	}
	if busy.Menu[0].Title != "1 nodes · 2 running" {
		t.Errorf("busy's first item says %q", busy.Menu[0].Title)
	}
	if got := busy.Menu[2].Title; got != "studio — render" {
		t.Errorf("busy's first job says %q", got)
	}
	logs := busy.Menu[2].Items[0]
	if logs.Action == nil || len(logs.Action.Run) != 3 || logs.Action.Run[2] != "j1" {
		t.Errorf("Logs runs %+v", logs.Action)
	}
	if last := busy.Menu[len(busy.Menu)-1]; last.Action == nil || !last.Action.Quit {
		t.Errorf("the last item is not Quit: %+v", last)
	}

	idle := frames[1]
	if !idle.Face.Dim || idle.Face.Badge != "" {
		t.Errorf("an idle fleet shows %+v", idle.Face)
	}

	// A watch that failed and a watch that never answered read the same, and
	// the menu still opens on whatever the zero value says.
	for _, f := range frames[2:] {
		if f.Face.Icon.Symbol != "exclamationmark.triangle" {
			t.Errorf("%s shows %+v", f.State, f.Face)
		}
		if f.Menu[0].Title != "0 nodes · 0 running" {
			t.Errorf("%s's first item says %q", f.State, f.Menu[0].Title)
		}
	}
}

// The preview decodes neither as null.
func TestNilStatesAndWatchesAreWrittenAsEmpty(t *testing.T) {
	states := []State{{Name: "silent"}}
	for _, c := range []struct {
		states []State
		want   string
	}{{nil, `[]`}, {states, `[{"name":"silent","watches":{}}]`}} {
		if got, err := encodeStates(c.states); err != nil || string(got) != c.want {
			t.Errorf("encodeStates(%+v) = %s, %v; want %s", c.states, got, err, c.want)
		}
	}
	if states[0].Watches != nil {
		t.Error("encodeStates changed the caller's state")
	}
}

func TestRenderCoversTheOtherWatchKindsAndActions(t *testing.T) {
	s := parse(t, net)
	frames := render(t, s, []State{
		state(t, s, "up", "server:\n  out:\n    sessions: [{id: a}, {id: b}]\nplist: true\n"),
		state(t, s, "down", "server:\n  status: 503\nplist: true\n"),
		state(t, s, "uninstalled", "plist: false\n"),
	})

	up := frames[0]
	if up.Face.Badge != "2" || up.Face.Icon.Symbol != "circle" {
		t.Errorf("up shows %+v", up.Face)
	}
	if got := up.Menu[0].Action; got == nil || got.Open == nil || *got.Open != "http://127.0.0.1:8765" {
		t.Errorf("Open opens %+v", got)
	}
	ping := up.Menu[1].Action
	if ping == nil || ping.Post == nil || ping.Post.Body != `{"source":"menubar"}` {
		t.Errorf("Ping posts %+v", ping)
	}
	if got := up.Menu[0].Icon; got == nil || got.Symbol != "safari" {
		t.Errorf("Open's icon is %+v", got)
	}
	if got := up.Menu[1].Icon; got == nil || got.Asset != "alarm" {
		t.Errorf("Ping's icon is %+v", got)
	}
	if got := up.Menu[2].Icon; got != nil {
		t.Errorf("Quit sets no icon but shows %+v", got)
	}

	if down := frames[1].Face; down.Icon.Asset != "alarm" || !down.Dim {
		t.Errorf("a 503 shows %+v", down)
	}
	if got := frames[1].Menu[3].Action; got == nil || got.Open == nil || *got.Open != "" || got.Refused == "" {
		t.Errorf("an open: whose target is empty does %+v, want it refused", got)
	}
	if gone := frames[2].Face; gone.Icon.Symbol != "circle.dashed" {
		t.Errorf("a missing plist shows %+v", gone)
	}
}

func TestRenderSaysWhatAWindowItemDoes(t *testing.T) {
	s := parse(t, `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
window: {url: "http://127.0.0.1:8765"}
menu:
  - {text: Open, window: open}
`)
	menu := render(t, s, []State{state(t, s, "up", "{}")})[0].Menu
	if got := menu[0].Action; got == nil || got.Window != "open" {
		t.Errorf("Open does %+v", got)
	}
}

func TestRenderSaysAnItemRunsSwift(t *testing.T) {
	s := parse(t, `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
menu:
  - {text: Prefs, swift: Dash.showPreferences}
`)
	menu := render(t, s, []State{state(t, s, "up", "{}")})[0].Menu
	if got := menu[0].Action; got == nil || !got.Swift {
		t.Errorf("Prefs does %+v", got)
	}
}

const useDoc = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
use:
  daemon:
    service: {label: dev.example.daemon}
menu:
  - outlet
  - {text: Quit, quit: true}
`

func TestParseStateReadsAUsesWatches(t *testing.T) {
	s := parse(t, useDoc)
	st := state(t, s, "running", "daemon: {agent: {running: true, pid: 42}}")
	got, ok := st.Watches["daemon.agent"]
	if !ok || got.Running == nil || !*got.Running || got.Pid == nil || *got.Pid != 42 {
		t.Errorf("watches = %+v, want daemon.agent running with pid 42", st.Watches)
	}
}

// A job has a pid exactly while it runs, so a pid alone says it is running, and
// a state that says otherwise shows a menu no Mac would.
func TestAPidMeansTheJobIsRunning(t *testing.T) {
	s := parse(t, watchAndUseDoc)
	frames := render(t, s, []State{state(t, s, "pid only", "daemon: {agent: {pid: 42}}")})
	var titles []string
	for _, n := range frames[0].Menu {
		titles = append(titles, n.Title)
	}
	if !slices.Contains(titles, "Service: running · pid 42") {
		t.Errorf("titles = %q, want the job running", titles)
	}
	for src, want := range map[string]string{
		"{pid: 42, running: false}":      "pid: 42 with running: false",
		"{pid: 0, running: true}":        "pid: 0 with running: true",
		"{pid: -1}":                      "pid: -1 is no process",
		"{pid: 42, loaded: false}":       "loaded: false for a running job",
		"{running: true, loaded: false}": "loaded: false for a running job",
	} {
		if _, err := ParseState("x", []byte("daemon: {agent: "+src+"}"), s); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", src, err, want)
		}
	}
	state(t, s, "stopped", "daemon: {agent: {loaded: true, running: false, pid: 0}}")
}

// A number no poll reports would show a menu the app never does.
func TestParseStateRefusesANumberNoPollReports(t *testing.T) {
	s := parse(t, "app: {name: w, id: dev.example.w, icon: circle, interval: 10s}\n"+
		"watch: {job: {run: [w]}, server: {http: 'http://localhost/'}}\nmenu:\n  - {text: Quit, quit: true}\n")
	for src, want := range map[string]string{
		"job: {code: -2}":        "code: -2 is no exit status",
		"job: {code: -1}":        "",
		"job: {code: 255}":       "",
		"job: {code: 256}":       "code: 256 is no exit status",
		"server: {status: -1}":   "status: -1 is no HTTP status",
		"server: {status: 0}":    "",
		"server: {status: 99}":   "status: 99 is no HTTP status",
		"server: {status: 100}":  "",
		"server: {status: 999}":  "",
		"server: {status: 1000}": "status: 1000 is no HTTP status",
	} {
		_, err := ParseState("x", []byte(src), s)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: err = %v, want %q", src, err, want)
		}
	}
}

func TestParseStateReadsEveryYAMLBooleanSpelling(t *testing.T) {
	st := state(t, parse(t, watchAndUseDoc), "x", "health: False\ndaemon: {agent: {running: TRUE}}\n")
	if got := st.Watches["health"].Exists; got == nil || *got {
		t.Errorf("health = %v, want false", got)
	}
	if got := st.Watches["daemon.agent"].Running; got == nil || !*got {
		t.Errorf("running = %v, want true", got)
	}
}

func TestParseStateRefusesWhatAUseDoesNotHave(t *testing.T) {
	s := parse(t, useDoc)
	for src, want := range map[string]string{
		"daemon: {nope: {running: true}}": `use daemon: no watch named "nope"; it has agent`,
		"daemon: {agent: {out: running}}": `does not bind "out"; it binds installed`,
		"daemon: true":                    "use daemon: want a mapping of its watches (agent)",
	} {
		_, err := ParseState("x", []byte(src), s)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to mention %q", src, err, want)
		}
	}
}

// fakeTemplates stands in for a repo's own templates, so a test can give a
// use no watches without depending on which shipped template has none.
type fakeTemplates map[string]string

func (f fakeTemplates) Template(name string) ([]byte, string, bool, error) {
	src, ok := f[name]
	return []byte(src), "templates/" + name + ".yaml", ok, nil
}

func (f fakeTemplates) Names() []string {
	var out []string
	for name := range f {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

const bareUseDoc = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
use:
  idle:
    bare:
menu:
  - outlet
  - {text: Quit, quit: true}
`

func TestParseStateNamesAUseWithNoWatches(t *testing.T) {
	s, err := spec.ParseWith([]byte(bareUseDoc), fakeTemplates{"bare": "state:\n  - a: \"true\"\n  - b:\nmenu:\n  default:\n    - {text: a, when: self.a}\n"})
	if err != nil {
		t.Fatalf("spec.ParseWith: %v", err)
	}
	for src, want := range map[string]string{
		"idle: {x: true}": `use idle: no watch named "x"; it has no watches`,
		"idle: true":      "use idle: want a mapping of its watches (no watches)",
	} {
		_, err := ParseState("x", []byte(src), s)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to mention %q", src, err, want)
		}
	}
}

const watchAndUseDoc = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
watch:
  health: {exists: /tmp}
use:
  daemon:
    service: {label: dev.example.daemon}
menu:
  - outlet
  - {text: Quit, quit: true}
`

func TestParseStateReadsAFileWatchAndAUseTogether(t *testing.T) {
	s := parse(t, watchAndUseDoc)
	st := state(t, s, "up", "health: true\ndaemon: {agent: {running: true}}\n")
	if _, ok := st.Watches["health"]; !ok {
		t.Errorf("watches = %+v, want health", st.Watches)
	}
	if _, ok := st.Watches["daemon.agent"]; !ok {
		t.Errorf("watches = %+v, want daemon.agent", st.Watches)
	}
}

func TestParseStateErrorListsWatchesAndUses(t *testing.T) {
	s := parse(t, watchAndUseDoc)
	_, err := ParseState("x", []byte("nope: true\n"), s)
	if err == nil || !strings.Contains(err.Error(), "this file declares watches health and uses daemon") {
		t.Errorf("err = %v, want it to list watches and uses", err)
	}
}

func TestParseStateErrorSaysNoWatchesOrUsesWhenThereAreNeither(t *testing.T) {
	s := parse(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 5s}\nmenu: [{text: Q, quit: true}]\n")
	_, err := ParseState("x", []byte("nope: true\n"), s)
	if err == nil || !strings.Contains(err.Error(), "no watches or uses") {
		t.Errorf("err = %v, want it to say no watches or uses", err)
	}
}

// jobs has no uses, so the omitted group is uses rather than a printed "no uses".
func TestParseStateErrorOmitsUsesWhenThereAreNone(t *testing.T) {
	_, err := ParseState("x", []byte("nope: true\n"), parse(t, jobs))
	if err == nil || !strings.Contains(err.Error(), "this file declares watches fleet") || strings.Contains(err.Error(), "uses") {
		t.Errorf("err = %v, want it to name only watches", err)
	}
}

// useDoc has no file-level watches, so the omitted group is watches.
func TestParseStateErrorOmitsWatchesWhenThereAreNone(t *testing.T) {
	_, err := ParseState("x", []byte("nope: true\n"), parse(t, useDoc))
	if err == nil || !strings.Contains(err.Error(), "this file declares uses daemon") || strings.Contains(err.Error(), "watches") {
		t.Errorf("err = %v, want it to name only uses", err)
	}
}

func TestParseStateOffersTheNestFormForADottedUseKey(t *testing.T) {
	s := parse(t, useDoc)
	_, err := ParseState("x", []byte("daemon.agent: {running: true}\n"), s)
	if err == nil || !strings.Contains(err.Error(), "write daemon.agent as daemon: {agent: …}") {
		t.Errorf("err = %v, want the nest hint", err)
	}
}

// daemon.nope falls to the use's own "no watch named" error; a second dot
// falls to the ordinary unknown-key error.
func TestParseStateFallsThroughForOtherDottedKeys(t *testing.T) {
	s := parse(t, useDoc)
	for src, want := range map[string]string{
		"daemon.nope: {running: true}": `use daemon: no watch named "nope"; it has agent`,
		"daemon.agent.pid: 42":         `no watch or use named "daemon.agent.pid"; this file declares uses daemon`,
	} {
		_, err := ParseState("x", []byte(src), s)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to mention %q", src, err, want)
		}
	}
}

func TestParseStateRefusesAKeyStatedTwice(t *testing.T) {
	s := parse(t, watchAndUseDoc)
	for src, want := range map[string]string{
		"health: true\nhealth: false\n":                               `"health" is written twice`,
		"daemon: {agent: {running: true}}\ndaemon: {agent: {pid: 1}}": `"daemon" is written twice`,
		"daemon: {agent: {running: true, running: false}}":            `daemon.agent: "running" is written twice`,
	} {
		_, err := ParseState("x", []byte(src), s)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to mention %q", src, err, want)
		}
	}
}

func TestParseStateRefusesASecondDocument(t *testing.T) {
	_, err := ParseState("x", []byte("health: true\n---\ndaemon: {agent: {pid: 1}}\n"), parse(t, watchAndUseDoc))
	if err == nil || !strings.Contains(err.Error(), "want one YAML document") {
		t.Errorf("err = %v, want the second document refused", err)
	}
}

func TestRenderShowsAUsesReadout(t *testing.T) {
	s := parse(t, useDoc)
	frames := render(t, s, []State{state(t, s, "running", "daemon: {agent: {running: true, pid: 42}}")})
	var titles []string
	for _, n := range frames[0].Menu {
		titles = append(titles, n.Title)
	}
	if !slices.Contains(titles, "Service: running · pid 42") {
		t.Errorf("menu = %q", titles)
	}
}

// perProject names each item's icon from its element, which is the only way a
// repeated item can show a different one per row.
const perProject = `
app: {name: wall, id: dev.wall.menubar, icon: rectangle.stack, interval: 5s}
watch:
  zones:
    run: [wall, zones]
    json: true
    shape:
      zones: [{zone: string, icon: string}]
menu:
  - each: zones.data.zones
    text: "{{it.zone}}"
    icon: "{{it.icon}}"
  - each: zones.data.zones
    text: "{{it.zone}} logo"
    icon: {asset: "logo-{{it.zone}}"}
`

func TestRenderResolvesATemplatedIconPerElement(t *testing.T) {
	s := parse(t, perProject)
	out := `{"zones": [{"zone": "perch", "icon": "bird"}, {"zone": "slop", "icon": ""}, {"zone": "a.b", "icon": "not.a.symbol"}]}`
	frames := render(t, s, []State{state(t, s, "two", "zones:\n  out: '"+out+"'\n")})

	// The app draws no icon for a name that is no symbol's, or can be no asset's.
	want := []*Icon{{Symbol: "bird"}, nil, nil, {Asset: "logo-perch"}, {Asset: "logo-slop"}, nil}
	menu := frames[0].Menu
	// Then the separator and Quit perch adds to a menu with none.
	if len(menu) != len(want)+2 || menu[len(want)+1].Title != "Quit" {
		t.Fatalf("got %d items, want %d and Quit: %+v", len(menu), len(want), menu)
	}
	for i, w := range want {
		if got := menu[i].Icon; (got == nil) != (w == nil) || got != nil && *got != *w {
			t.Errorf("%s's icon is %+v, want %+v", menu[i].Title, menu[i].Icon, w)
		}
	}
}

// The bar is one line high, so the app puts a badge on one line, or draws none.
func TestRenderPutsTheStatusBadgeOnOneLine(t *testing.T) {
	s := parse(t, `app: {name: t, id: dev.example.t, icon: circle, interval: 5s}
watch:
  n: {run: [count]}
status:
  - badge: "n.out"
menu:
  - {text: Quit, quit: true}
`)
	outs := map[string]string{"\n": "", "3\n": "3", "a \n\n b\u2028c": "a b c"}
	for out, want := range outs {
		quoted, _ := json.Marshal(out)
		frames := render(t, s, []State{state(t, s, "any", "n:\n  out: "+string(quoted)+"\n")})
		if got := frames[0].Face.Badge; got != want {
			t.Errorf("a badge of %q is drawn as %q, want %q", out, got, want)
		}
	}
}

func TestRenderCarriesTheTintARuleChose(t *testing.T) {
	s := parse(t, `app: {name: t, id: dev.example.t, icon: circle, interval: 5s, tint: {color: teal, corner: top-left}}
watch:
  up:
    run: ["true"]
status:
  - when: "!up.ok"
    tint: {color: "#ff000080", style: chip}
menu:
  - {text: Quit, quit: true}
`)
	frames := render(t, s, []State{
		state(t, s, "up", "up:\n  code: 0\n"),
		state(t, s, "down", "up:\n  code: 1\n"),
	})
	if got, want := *frames[0].Face.Tint, (Tint{Color: "teal", Alpha: 1, Style: "dot", Size: "small", Corner: "top-left", Wrap: "icon"}); got != want {
		t.Errorf("up's tint = %+v, want %+v", got, want)
	}
	if got := frames[1].Face.Tint; got == nil || got.Style != "chip" || got.Color != "#ff0000" || got.Alpha < 0.5 || got.Alpha > 0.51 {
		t.Errorf("down's tint = %+v", got)
	}
}

// The page draws the badge the app would: on one line, and none for a command
// that printed only a line break.
func TestRenderPutsTheBadgeOnOneLine(t *testing.T) {
	s := parse(t, `
app: {name: b, id: dev.example.b, icon: gear, interval: 5s}
watch: {w: {run: [echo]}}
status: [{badge: w.out}]
`)
	frames := render(t, s, []State{
		state(t, s, "two lines", `w: {out: "ready\n\n  now"}`),
		state(t, s, "blank", `w: {out: "\n"}`),
		state(t, s, "one line", `w: {out: "ready  now"}`),
	})
	for i, want := range []string{"ready now", "", "ready  now"} {
		if got := frames[i].Face.Badge; got != want {
			t.Errorf("%s: badge = %q, want %q", frames[i].State, got, want)
		}
	}
}

const fieldPreviewDoc = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
menu:
  - field: Search GitHub
    open: "https://github.com/search?q={{query}}"
`

func TestRenderShowsAFieldAndWhatItWouldOpen(t *testing.T) {
	s := parse(t, fieldPreviewDoc)
	frames := render(t, s, []State{state(t, s, "any", "")})
	n := frames[0].Menu[0]
	if n.Field == nil || *n.Field != "Search GitHub" || n.Action == nil || n.Action.Open == nil || *n.Action.Open != "https://github.com/search?q=query" {
		t.Errorf("got %+v", n)
	}
}

const lookPreviewDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s, gutter: false}
status: [{badge: '"up\n2  jobs"'}]
menu:
  - text: Bare
    gutter: false
    menu: [{text: Inside}]
  - text: Usual
    menu: [{text: Inside}]
  - {text: Back, key: cmd+left, run: [x]}
  - {text: Top, key: cmd+home, run: [x]}
  - {text: Next, key: opt+pagedown, run: [x]}
  - {text: Help, key: f1, run: [x]}
  - {text: Last, key: f20, run: [x]}
  - {text: Reload, key: cmd+r, run: [x]}
  - {text: "two  spaces\nplain"}
  - {text: "two  spaces\nbold", weight: bold}
`

func TestRenderSaysHowTheMenuIsLaidOut(t *testing.T) {
	s := parse(t, lookPreviewDoc)
	f := render(t, s, []State{state(t, s, "only", "")})[0]
	for _, m := range []struct {
		name   string
		gutter *bool
		drawn  bool
	}{{"the menu", f.Gutter, false}, {"Bare", f.Menu[0].Gutter, false}, {"Usual", f.Menu[1].Gutter, true}} {
		if drawn := m.gutter == nil || *m.gutter; drawn != m.drawn {
			t.Errorf("%s has a gutter: %v, want %v", m.name, drawn, m.drawn)
		}
	}
	if want := "up 2  jobs"; f.Face.Badge != want {
		t.Errorf("the badge is %q, want the one line the bar shows, %q", f.Face.Badge, want)
	}
	for i, want := range []string{"two  spacesplain", "two  spaces\nbold"} {
		if n := f.Menu[8+i]; n.Title != want {
			t.Errorf("a title is %q, want %q", n.Title, want)
		}
	}
	for i, want := range []string{"⌘←", "⌘↖", "⌥⇟", "F1", "F20", "⌘R"} {
		if n := f.Menu[2+i]; n.Key != want {
			t.Errorf("%s shows its key as %q, want %q", n.Title, n.Key, want)
		}
	}
}
