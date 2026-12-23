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
  web: {http: "http://localhost/", json: true, shape: {n: int}}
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
    print("\(out) \(WResult(ran(out)).data.workers.count)")
}

// A field may have the name of a member Swift gives every enum of keys.
let names = NamesResult(ran(#"{"rawValue":"ready","stringValue":"s","intValue":1,"hashValue":2,"description":"d","default":"e","key0":"k"}"#)).data
print(names.rawValue, names.stringValue, names.intValue, names.hashValue, names.description, names.default, names.key0)

// A failure may print the last good document too.
for ok in [true, false] {
    let job = ran(#"{"n":7}"#, code: ok ? 0 : 1)
    let page = HTTPOutcome(ok: ok, status: ok ? 200 : 503, out: #"{"n":7}"#)
    print("ok=\(ok) run=\(WResult(ran(#"{"workers":[{}]}"#, code: ok ? 0 : 1)).data.workers.count)",
          "loose=\(LooseResult(job).data["n"].asString)", "out=\(LooseResult(job).out)",
          "http=\(WebResult(page).data.n)", "looseHTTP=\(LooseWebResult(page).data["n"].asString)")
}
`

// A result is built by the emitted init, so this compiles the emitted files
// around a main of its own and hands that init what a command could print.
func TestEmittedResultsDecode(t *testing.T) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	s, err := spec.Parse([]byte(decodeDoc))
	if err != nil {
		t.Fatal(err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range files {
		if f.Name == "main.swift" {
			files[i] = backend.File{Name: f.Name, Body: []byte(decodeProbe)}
		}
	}
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `{"workers":[false]} 0
{"workers":[[]]} 0
{"workers":[{},{"a":1}]} 2
ready s 1 2 d e k
ok=true run=1 loose=7 out={"n":7} http=7 looseHTTP=7
ok=false run=0 loose= out={"n":7} http=0 looseHTTP=
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
