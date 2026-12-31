package celswift

import (
	"strings"
	"testing"
)

// mixed binds one untyped watch and one with a declared shape, so an expression
// can put a dynamic operand and a concrete one on either side of the same
// comparison.
func mixed(t *testing.T) *Env {
	return env(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
watch:
  raw: {run: [x], json: true}
  fleet:
    run: [y]
    json: true
    shape:
      count: int
      label: string
      jobs: [{id: string}]
      tags: [string]
menu: [{text: Quit, quit: true}]
`)
}

// A concrete operand is wrapped to meet a dynamic one, so the pair compares by
// the kinds the values have and not by a conversion of one to the other's type.
func TestLowerComparesADynamicOperandAsJSON(t *testing.T) {
	e := mixed(t)
	cases := []struct{ cel, want string }{
		{`raw.data.n == 3`, `(raw.data["n"].or(.int(0)) == JSONValue(3))`},
		{`raw.data.a > raw.data.b`, `(raw.data["a"].order(raw.data["b"]).map { $0 > 0 } ?? false)`},
		{`raw.data.xs[raw.data.i]`, `raw.data["xs"][raw.data["i"]]`},
		{`fleet.data.tags[raw.data.i]`, `fleet.data.tags.at(raw.data["i"])`},
		{`fleet.data.jobs[0] in fleet.data.jobs`, `fleet.data.jobs.contains(fleet.data.jobs.at(0))`},
		{`(fleet.ok ? fleet.data.jobs[0] : fleet.data.jobs[1]).id`, `(fleet.ok ? fleet.data.jobs.at(0) : fleet.data.jobs.at(1)).id`},
		{`3 == raw.data.n`, `(JSONValue(3) == raw.data["n"].or(.int(0)))`},
		{`3 <= raw.data.n`, `(JSONValue(3).order(raw.data["n"].or(.int(0))).map { $0 <= 0 } ?? false)`},
		{`raw.data.f > 1.5`, `(raw.data["f"].or(.int(0)).order(JSONValue(1.5)).map { $0 > 0 } ?? false)`},
		{`raw.data.s == "x"`, `(raw.data["s"].or(.string("")) == JSONValue("x"))`},
		{`!(raw.data.s != "x")`, `!((raw.data["s"].or(.string("")) != JSONValue("x")))`},
		{`"x" <= raw.data.s`, `(JSONValue("x").order(raw.data["s"].or(.string(""))).map { $0 <= 0 } ?? false)`},
		{`raw.data.b == true`, `(raw.data["b"].or(.bool(false)) == JSONValue(true))`},
		{`raw.data.n == fleet.data.count`, `(raw.data["n"].or(.int(0)) == JSONValue(fleet.data.count))`},
		{`raw.data.s.startsWith("x")`, `raw.data["s"].begins(JSONValue("x"))`},
		{`fleet.data.label.contains(raw.data.s)`, `JSONValue(fleet.data.label).includes(raw.data["s"])`},
		{`string(raw.data.n).startsWith("12")`, `raw.data["n"].asString.begins("12")`},
		// Two dynamic operands stay JSONValue on both sides.
		{`raw.data.a == raw.data.b`, `(raw.data["a"] == raw.data["b"])`},
	}
	for _, c := range cases {
		got, err := e.LowerExpr(c.cel)
		if err != nil {
			t.Errorf("%s: %v", c.cel, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.cel, got, c.want)
		}
	}
}

func TestLowerRefusesToCompareAgainstAListOrObject(t *testing.T) {
	e := mixed(t)
	for _, src := range []string{
		"raw.data.x == fleet.data.jobs",
		"fleet.data.jobs == raw.data.x",
		"fleet.data.jobs == fleet.data.jobs",
		"raw == fleet",
		"fleet.data.label == fleet.data.count",
	} {
		got, err := e.LowerExpr(src)
		if err == nil {
			t.Errorf("%s: want a refusal, lowered to %q", src, got)
			continue
		}
		if !strings.Contains(err.Error(), "compare") {
			t.Errorf("%s: error = %q, want it to say the comparison is the problem", src, err)
		}
	}
}

// in against a dynamic list has to wrap the concrete element, because
// JSONValue.contains takes a JSONValue.
func TestLowerInWrapsAConcreteElementForADynamicList(t *testing.T) {
	e := mixed(t)
	cases := []struct{ cel, want string }{
		{`"a" in raw.data.tags`, `raw.data["tags"].contains(JSONValue("a"))`},
		{`fleet.data.count in raw.data.tags`, `raw.data["tags"].contains(JSONValue(fleet.data.count))`},
		{`raw.data.x in raw.data.tags`, `raw.data["tags"].contains(raw.data["x"])`},
	}
	for _, c := range cases {
		got, err := e.LowerExpr(c.cel)
		if err != nil {
			t.Errorf("%s: %v", c.cel, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.cel, got, c.want)
		}
	}
}

func TestLowerInRefusesAMismatchedOrNonList(t *testing.T) {
	e := mixed(t)
	for _, src := range []string{
		`1 in fleet.data.tags`,    // int against a list of strings
		`"a" in fleet.data.label`, // a string is not a list
		`"a" in fleet.ok`,
	} {
		if got, err := e.LowerExpr(src); err == nil {
			t.Errorf("%s: want a refusal, lowered to %q", src, got)
		}
	}
}

func TestLowerListAcceptsADynamicListAndRefusesAScalar(t *testing.T) {
	e := mixed(t)
	got, elem, err := e.LowerList("raw.data.jobs")
	if err != nil {
		t.Fatalf("LowerList: %v", err)
	}
	if got != `raw.data["jobs"].asArray` {
		t.Errorf("got %q", got)
	}
	if elem.Kind.String() != "any" {
		t.Errorf("element type = %v, want any", elem.Kind)
	}
	if _, _, err := e.LowerList("fleet.ok"); err == nil {
		t.Error("want a refusal: each: over a bool")
	}
	if _, _, err := e.LowerList("fleet.data.label"); err == nil {
		t.Error("want a refusal: each: over a string")
	}
}

// has() is answered at build time against a declared shape and at run time
// against a dynamic one; neither reaches the CEL runtime.
func TestLowerHasIsConstantOnAShapeAndAnExistenceCheckOnDynamicData(t *testing.T) {
	e := mixed(t)
	got, err := e.LowerExpr("has(fleet.data.count)")
	if err != nil {
		t.Fatalf("LowerExpr: %v", err)
	}
	if got != "true" {
		t.Errorf("got %q, want true", got)
	}
	got, err = e.LowerExpr("has(raw.data.count)")
	if err != nil {
		t.Fatalf("LowerExpr: %v", err)
	}
	if got != `raw.data.has("count")` {
		t.Errorf("got %q", got)
	}
	if _, err := e.LowerExpr("has(fleet.data.nope)"); err == nil {
		t.Error("has() of a field a declared shape lacks must still be an error")
	}
}

func TestLowerLiterals(t *testing.T) {
	e := mixed(t)
	cases := []struct{ cel, want string }{
		{"3", "3"},
		{"3u", "3"},
		{"9223372036854775807u", "9223372036854775807"},
		{"1.5", "1.5"},
		{"string(1.0)", "JSONValue(1.0).asString"},
		{"string(raw.ok ? 1.0 : -2.0)", "JSONValue((raw.ok ? 1.0 : -2.0)).asString"},
		{"1e6", "1000000.0"},
		{"true", "true"},
		{`"x"`, `"x"`},
		// swiftc refuses a raw control character in its source.
		{`"\u001b[0m\x7f\t"`, `"\u{1B}[0m\u{7F}\t"`},
	}
	for _, c := range cases {
		got, err := e.LowerExpr(c.cel)
		if err != nil {
			t.Errorf("%s: %v", c.cel, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.cel, got, c.want)
		}
	}
	for _, src := range []string{"null", `b"x"`, "9223372036854775808u in raw.data.ids"} {
		if got, err := e.LowerExpr(src); err == nil {
			t.Errorf("%s: want a refusal, lowered to %q", src, got)
		}
	}
}
