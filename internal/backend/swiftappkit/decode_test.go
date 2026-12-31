package swiftappkit

import (
	"os/exec"
	"testing"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/spec"
)

const decodeDoc = `
app: {name: decode, id: dev.decode.menubar, icon: circle, interval: 3s}
watch:
  w: {run: [echo, "{}"], json: true, shape: {workers: [{}]}}
  loose: {run: [echo, "{}"], json: true}
  web: {http: "http://localhost/", json: true, shape: {n: int, rawValue: int}}
  looseWeb: {http: "http://localhost/", json: true}
  names: {run: [echo, "{}"], json: true, shape: {rawValue: string, stringValue: string, intValue: int, hashValue: int, description: string, default: string, key0: string}}
menu: [{text: Quit, quit: true}]
`

const decodeProbe = `
import Foundation

func ran(_ out: String, code: Int = 0) -> RunOutcome {
    RunOutcome(ok: code == 0, code: code, out: out, err: "")
}

for out in [#"{"workers":[false]}"#, #"{"workers":[[]]}"#, #"{"workers":[{},{"a":1}]}"#] {
    print("\(out) \(PerchWResult(ran(out)).data.workers.count)")
}
print("rawValue=\(PerchWebResult(HTTPOutcome(ok: true, status: 200, out: #"{"rawValue":3}"#)).data.rawValue)")

// A field may have the name of a member Swift gives every enum of keys.
let names = PerchNamesResult(ran(#"{"rawValue":"ready","stringValue":"s","intValue":1,"hashValue":2,"description":"d","default":"e","key0":"k"}"#)).data
print(names.rawValue, names.stringValue, names.intValue, names.hashValue, names.description, names.default, names.key0)

// A failure may print the last good document too.
for ok in [true, false] {
    let job = ran(#"{"n":7}"#, code: ok ? 0 : 1)
    let page = HTTPOutcome(ok: ok, status: ok ? 200 : 503, out: #"{"n":7}"#)
    print("ok=\(ok) run=\(PerchWResult(ran(#"{"workers":[{}]}"#, code: ok ? 0 : 1)).data.workers.count)",
          "loose=\(PerchLooseResult(job).data["n"].asString)", "out=\(PerchLooseResult(job).out)",
          "http=\(PerchWebResult(page).data.n)", "looseHTTP=\(PerchLooseWebResult(page).data["n"].asString)")
}
`

// A result is built by the emitted init, so this compiles the emitted files
// around a main of its own and hands that init what a command could print.
func TestEmittedResultsDecode(t *testing.T) {
	out := runEmitted(t, decodeDoc, decodeProbe)
	want := `{"workers":[false]} 0
{"workers":[[]]} 0
{"workers":[{},{"a":1}]} 2
rawValue=3
ready s 1 2 d e k
ok=true run=1 loose=7 out={"n":7} http=7 looseHTTP=7
ok=false run=0 loose= out={"n":7} http=0 looseHTTP=
`
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const spellingDoc = `
app: {name: spelling, id: dev.spelling.menubar, icon: circle, interval: 3s}
watch:
  w: {run: [echo, "{}"], json: true, shape: {composed: string, combining: string, tags: [string], lists: [[string]], jobs: [{id: string, n: int, tags: [string]}]}}
state:
  - equal: "w.data.composed == w.data.combining"
  - ordered_same: "w.data.composed <= w.data.combining && w.data.composed >= w.data.combining"
  - tagged: "w.data.combining in w.data.tags"
  - unequal: "w.data.composed != w.data.combining"
  - other:
menu: [{text: Quit, quit: true}]
`

const spellingProbe = `
import Foundation

var r = Results()
r.w = PerchWResult(RunOutcome(ok: true, code: 0, out: #"{"composed":"caf\u00e9","combining":"cafe\u0301","tags":["caf\u00e9"],"lists":[["caf\u00e9"]],"jobs":[{"id":"caf\u00e9","n":1}]}"#, err: ""))
print(r.state_equal, r.state_ordered_same, r.state_tagged, r.state_unequal)
let d = r.w.data
print(d.tags.holds(d.composed), d.jobs.contains(d.jobs[0]), d.lists.holds([d.composed]), d.lists.holds([d.combining]))
var respelled = d.jobs[0], tagged = d.jobs[0]
respelled.id = d.combining
tagged.tags = [d.combining]
var composedTag = tagged
composedTag.tags = [d.composed]
print(respelled == d.jobs[0], tagged == composedTag, tagged == tagged)
`

// CEL's strings are equal by code point, which a declared string, a list of them
// and an object holding one all have to follow.
func TestDeclaredTextComparesByCodePoint(t *testing.T) {
	want := "false false false true\ntrue true true false\nfalse false true\n"
	if out := runEmitted(t, spellingDoc, spellingProbe); out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const agentIdentityDoc = `
app: {name: agents, id: dev.agents.menubar, icon: circle, interval: 3s}
watch:
  plain: {launchagent: dev.example.plain}
  moved: {launchagent: dev.example.moved, plist: ~/agents/moved.plist}
use:
  daemon: {service: {label: dev.example.daemon}}
menu: [{text: Quit, quit: true}]
`

const agentIdentityProbe = `
import Foundation

let r = Results()
let home = NSHomeDirectory(), domain = "gui/\(getuid())"
print(r.plain.label, r.plain.plist == home + "/Library/LaunchAgents/dev.example.plain.plist", r.plain.domain == domain, r.plain.target == domain + "/dev.example.plain")
print(r.moved.label, r.moved.plist == home + "/agents/moved.plist", r.moved.target == domain + "/dev.example.moved")
print(r.daemon.agent.label, r.daemon.agent.plist == home + "/Library/LaunchAgents/dev.example.daemon.plist", r.daemon.agent.target == domain + "/dev.example.daemon")
let polled = PerchPlainResult(LaunchAgentOutcome(loaded: true))
print(polled.loaded, polled.label, polled.target == r.plain.target)
`

// The menu can open before the first poll is in, and which agent a watch is
// about does not wait for one.
func TestAnAgentIsNamedBeforeTheFirstPoll(t *testing.T) {
	want := `dev.example.plain true true true
dev.example.moved true true
dev.example.daemon true true
true dev.example.plain true
`
	if got := runEmitted(t, agentIdentityDoc, agentIdentityProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// runEmitted runs what doc emits with probe for its main.swift.
func runEmitted(t *testing.T, doc, probe string) string {
	t.Helper()
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	s, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range files {
		if f.Name == "main.swift" {
			files[i] = backend.File{Name: f.Name, Body: []byte(probe)}
		}
	}
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	return string(out)
}
