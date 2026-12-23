package celswift

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

// Every refusal here would otherwise emit Swift that does not compile, which
// reports the author's mistake against generated source they did not write.
func TestLowerRefusesIllTypedOperands(t *testing.T) {
	e := mixed(t)
	cases := []struct{ cel, want string }{
		{"!fleet.data.count", "want a bool"},
		{"fleet.data.count && fleet.ok", "want a bool"},
		{"fleet.ok && fleet.data.count", "want a bool"},
		{"fleet.data.count || fleet.ok", "want a bool"},
		{"fleet.data.count ? 1 : 0", "want a bool"},
		{`fleet.ok ? 1 : "x"`, "same type"},
		{"fleet.data.jobs[fleet.data.label]", "index must be an int"},
		{"fleet.data.label[0]", "cannot index"},
		{"fleet.ok[0]", "cannot index"},
		{"fleet.ok.size()", "size() needs a list or a string"},
		{"string(fleet.data.jobs)", "no text form"},
		{"fleet.data.label.startsWith(fleet.data.jobs)", "works on strings"},
		{`raw.code.startsWith("0")`, "works on strings, not an int; string() converts one"},
		{"raw.out.contains(true)", "works on strings, not a bool"},
		{"fleet.ok.field", "cannot select"},
		{"fleet.ok > true", "not bools"},
		{"raw.data.up <= fleet.ok", "not bools"},
		{"fleet.ok ? fleet.data.jobs : fleet.data.tags", "a list of object {id} and a list of string"},
		{"fleet.data.jobs[0] in raw.data.xs", "single value"},
		{"fleet.data.tags in raw.data.xs", "single value"},
		{"raw.data.xs[true]", "int or a string"},
		{"raw.data.xs[1.5]", "int or a string"},
	}
	for _, c := range cases {
		got, err := e.LowerExpr(c.cel)
		if err == nil {
			t.Errorf("%s: want a refusal, lowered to %q", c.cel, got)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %q, want it to mention %q", c.cel, err, c.want)
		}
	}
}

// cel-go parses an even run of ! or - to its bare operand, which would let a
// wrong operand type through.
func TestLowerReadsARunOfNegationsAsNestedOnes(t *testing.T) {
	e := mixed(t)
	for _, c := range []struct{ run, nested string }{
		{"!!fleet.ok", "!(!fleet.ok)"},
		{"!!raw.data.x", "!(!raw.data.x)"},
		{"! // why\n !fleet.ok // !!", "!(!fleet.ok)"},
		{"!!!!fleet.ok", "!(!fleet.ok)"},
		{"!!fleet.data.count", "!(!fleet.data.count)"},
		{"!!-3", "!(!-3)"},
		{"--fleet.data.count", "-(-fleet.data.count)"},
		{"--3", "-(-3)"},
		{"!!fleet.ok && !!raw.data.xs[0].y == !fleet.ok", "!(!fleet.ok) && !(!raw.data.xs[0].y) == !fleet.ok"},
		{"!!(fleet.ok || !!raw.data.x) ? 1 : 2", "!(!(fleet.ok || !(!raw.data.x))) ? 1 : 2"},
		{`!!fleet.data.label.contains("é)!!--") || fleet.ok`, `!(!fleet.data.label.contains("é)!!--")) || fleet.ok`},
	} {
		got, gotErr := e.LowerExpr(c.run)
		want, wantErr := e.LowerExpr(c.nested)
		if got != want || (gotErr == nil) != (wantErr == nil) {
			t.Errorf("%s\n got %q, %v\nwant %q, %v", c.run, got, gotErr, want, wantErr)
		}
	}
	if got, err := e.LowerExpr("!!raw.data.x"); err != nil || got != `!(!(raw.data["x"].asBool))` {
		t.Errorf("!!raw.data.x lowered to %q, %v; want a Bool", got, err)
	}
	if _, err := e.LowerText("!!fleet.data.count"); err == nil || !strings.Contains(err.Error(), `"!!fleet.data.count": want a bool`) {
		t.Errorf("!!fleet.data.count: error = %v, want it to quote the source and want a bool", err)
	}
}

// CEL accepts these spellings; perch's lowering must reject them rather than
// index past the end of an argument list.
func TestLowerRefusesWrongArity(t *testing.T) {
	e := mixed(t)
	for _, src := range []string{
		"size()",
		"size(fleet.data.jobs, 1)",
		"fleet.data.jobs.size(1)",
		"string()",
		"string(1, 2)",
		"startsWith(fleet.data.label, \"x\")",
		"contains(fleet.data.label, \"x\")",
		"fleet.data.label.startsWith()",
		`fleet.data.label.startsWith("a", "b")`,
	} {
		if got, err := e.LowerExpr(src); err == nil {
			t.Errorf("%s: want a refusal, lowered to %q", src, got)
		}
	}
}

// An unlowerable expression must name the construct the way the author wrote
// it, not the way CEL spells the operator internally.
func TestLowerRefusalNamesTheConstructNotCELsSpelling(t *testing.T) {
	_, err := mixed(t).LowerExpr("fleet.data.count + 1")
	if err == nil {
		t.Fatal("want a refusal")
	}
	if strings.Contains(err.Error(), "_+_") {
		t.Errorf("error leaks CEL's operator spelling: %q", err)
	}
	if !strings.Contains(err.Error(), "does not implement +") {
		t.Errorf("error = %q, want it to name +", err)
	}
}

func TestLowerNamesTheBoundWatchesWhenANameIsUnknown(t *testing.T) {
	_, err := mixed(t).LowerExpr("nope.ok")
	if err == nil {
		t.Fatal("want a refusal")
	}
	for _, name := range []string{"raw", "fleet"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error = %q, want it to list %q as bound", err, name)
		}
	}
}

// With nothing bound there is no list to offer, and saying "bound here:" with
// an empty list reads as a bug in perch.
func TestLowerSaysNoWatchesAreDeclaredWhenNoneAre(t *testing.T) {
	e := env(t, `
app: {name: a, id: b, icon: circle, interval: 1s}
menu: [{text: Quit, quit: true}]
`)
	_, err := e.LowerExpr("fleet.ok")
	if err == nil {
		t.Fatal("want a refusal")
	}
	if !strings.Contains(err.Error(), "no watches are declared") {
		t.Errorf("error = %q, want it to say no watches are declared", err)
	}
}

func TestLowerRefusesSyntaxCELItselfRejects(t *testing.T) {
	e := mixed(t)
	for _, src := range []string{"", "fleet.", "((", `"unterminated`} {
		if got, err := e.LowerExpr(src); err == nil {
			t.Errorf("%q: want a refusal, lowered to %q", src, got)
		}
	}
}

func TestQueryOutsideAFieldSaysWhereItIsBound(t *testing.T) {
	_, err := runWatch(t).LowerTemplate("{{query}}")
	if err == nil || !strings.Contains(err.Error(), "only in a field: item's action") {
		t.Errorf("err = %v", err)
	}
}

func TestAFieldInATemplateStillSaysATemplateSeesOnlySelf(t *testing.T) {
	e := ForUse(spec.Use{Name: "d"}, "d").WithQuery("query1")
	if _, err := e.LowerTemplate("{{query}}"); err != nil {
		t.Errorf("a field inside a template cannot see query: %v", err)
	}
	if _, err := e.LowerTemplate("{{fleet.ok}}"); err == nil || !strings.Contains(err.Error(), "a template sees only self") {
		t.Errorf("err = %v", err)
	}
}
