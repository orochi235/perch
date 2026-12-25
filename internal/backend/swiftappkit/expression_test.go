package swiftappkit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// expressionDoc binds each kind of value an expression can meet: w has a shape,
// raw is untyped. One é is composed and the other is e with a combining accent.
const expressionDoc = `
app: {name: expr, id: dev.expr.menubar, icon: circle, interval: 3s}
watch:
  w:
    run: [x]
    json: true
    shape:
      one: string
      two: string
      tags: [string]
      jobs: [{id: string, a: string, same: int, tags: [string]}]
      rows: [[string]]
  raw: {run: [x], json: true}
menu: [{text: Quit, quit: true}]
`

const expressionData = `{"one": "caf\u00e9", "two": "cafe\u0301", "tags": ["cafe\u0301"],
	"jobs": [{"id": "\u00e9"}, {"id": "e\u0301"}, {"tags": ["\u00e9"]}, {"tags": ["e\u0301"]}, {"id": "\u00e9"}],
	"rows": [["\u00e9"], ["e\u0301"]],
	"n": 123, "b": true, "z": null, "s": "job 12", "part": "12",
	"keyed": {"\u00e9": 1}, "other": {"e\u0301": 1}}`

// evaluate lowers each expression against expressionDoc and runs the Swift.
func evaluate(t *testing.T, exprs []string) []string {
	t.Helper()
	s, err := spec.Parse([]byte(expressionDoc))
	if err != nil {
		t.Fatal(err)
	}
	e := celswift.NewEnv(s.Watches)
	var b strings.Builder
	fmt.Fprintf(&b, "import Foundation\nlet out = RunOutcome(ok: true, code: 0, out: #\"\"\"\n%s\n\"\"\"#, err: \"\")\n", expressionData)
	b.WriteString("let w = WResult(out), raw = RawResult(out)\n")
	for _, src := range exprs {
		lowered, err := e.LowerExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		fmt.Fprintf(&b, "print(%s)\n", lowered)
	}
	return strings.Split(strings.TrimSpace(runEmitted(t, expressionDoc, b.String())), "\n")
}

func checkExpressions(t *testing.T, want map[string]bool) {
	t.Helper()
	var exprs []string
	for src := range want {
		exprs = append(exprs, src)
	}
	got := evaluate(t, exprs)
	if len(got) != len(exprs) {
		t.Fatalf("got %d results for %d expressions: %q", len(got), len(exprs), got)
	}
	for i, src := range exprs {
		if got[i] != fmt.Sprint(want[src]) {
			t.Errorf("%s = %s, want %v", src, got[i], want[src])
		}
	}
}

// Swift's own String == and < take composed and decomposed é for one string.
func TestStringsCompareByCodePoint(t *testing.T) {
	checkExpressions(t, map[string]bool{
		`w.data.one == w.data.two`:             false,
		`w.data.one != w.data.two`:             true,
		`w.data.two < w.data.one`:              true,
		`w.data.one <= w.data.two`:             false,
		`w.data.one == w.data.one`:             true,
		`"caf" < w.data.one`:                   true,
		`w.data.one > "caf"`:                   true,
		`"\uffff" < "\U0001f600"`:              true,
		`w.data.one in w.data.tags`:            false,
		`w.data.two in w.data.tags`:            true,
		`raw.data.one == raw.data.two`:         false,
		`raw.data.two < raw.data.one`:          true,
		`raw.data.one == w.data.two`:           false,
		`raw.data.one in raw.data.tags`:        false,
		`raw.data.two in raw.data.tags`:        true,
		`raw.data.rows[0] == raw.data.rows[1]`: false,
		`raw.data.keyed == raw.data.other`:     false,
		`raw.data.keyed == raw.data.keyed`:     true,
		`raw.data.keyed["\u00e9"] == 1`:        true,
		`raw.data.keyed["e\u0301"] == 1`:       false,
	})
}

// A declared list of objects or of lists reaches the strings inside its elements.
func TestDeclaredObjectsAndListsMatchByCodePoint(t *testing.T) {
	probe := `
import Foundation

let out = RunOutcome(ok: true, code: 0, out: #"""
` + expressionData + `
"""#, err: "")
let data = WResult(out).data
print([0, 1, 2, 3].map { i in data.jobs.prefix(i).contains(data.jobs[i]) }, data.jobs.prefix(4).contains(data.jobs[4]))
print([data.rows[0]].holds(data.rows[1]), data.rows.holds(data.rows[1]))
`
	if got, want := runEmitted(t, expressionDoc, probe), "[false, false, false, false] true\nfalse true\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
