package celswift

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

func TestLowerTemplateNoHoles(t *testing.T) {
	got, err := runWatch(t).LowerTemplate("Restart server")
	if err != nil {
		t.Fatalf("LowerTemplate: %v", err)
	}
	if got != `"Restart server"` {
		t.Errorf("got %q", got)
	}
}

func TestLowerTemplateInterpolatesHoles(t *testing.T) {
	got, err := shaped(t).LowerTemplate("{{fleet.data.count}} nodes · {{fleet.data.jobs.size()}} running")
	if err != nil {
		t.Fatalf("LowerTemplate: %v", err)
	}
	want := `"\(String(fleet.data.count)) nodes · \(String(fleet.data.jobs.count)) running"`
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestLowerTemplateKeepsStringHolesUncast(t *testing.T) {
	got, err := shaped(t).LowerTemplate("job {{fleet.data.label}}")
	if err != nil {
		t.Fatalf("LowerTemplate: %v", err)
	}
	if got != `"job \(fleet.data.label)"` {
		t.Errorf("got %q", got)
	}
}

func TestLowerTemplateEscapesLiteralText(t *testing.T) {
	got, err := runWatch(t).LowerTemplate(`say "hi" \ now`)
	if err != nil {
		t.Fatalf("LowerTemplate: %v", err)
	}
	if got != `"say \"hi\" \\ now"` {
		t.Errorf("got %q", got)
	}
}

// A field name between backticks may hold a //, which opens no comment there.
func TestLowerTemplateReadsAnEscapedFieldName(t *testing.T) {
	for src, want := range map[string]string{
		"{{fleet.data.`api//v1`.contains('}}')}}!": `"\(String(fleet.data["api//v1"].includes(JSONValue("}}"))))!"`,
		"{{fleet.data.`api/v1`}}!":                 `"\(fleet.data["api/v1"].asString)!"`,
	} {
		if got, err := runWatch(t).LowerTemplate(src); err != nil || got != want {
			t.Errorf("%s: got %s, %v, want %s", src, got, err, want)
		}
	}
	// A backtick that opens no name hides nothing behind it.
	if _, err := runWatch(t).LowerTemplate("{{fleet.` }} {{fleet.ok}}"); err == nil || strings.Contains(err.Error(), "unclosed") {
		t.Errorf("a stray backtick: err = %v, want CEL's own", err)
	}
}

func TestLowerTemplateRejectsUnclosedHole(t *testing.T) {
	_, err := runWatch(t).LowerTemplate("{{fleet.ok")
	if err == nil {
		t.Fatal("want an error for an unclosed {{, got nil")
	}
}

func TestLowerTemplateReportsExpressionErrors(t *testing.T) {
	_, err := shaped(t).LowerTemplate("count: {{fleet.data.jbos.size()}}")
	if err == nil {
		t.Fatal("want the hole's expression error to surface, got nil")
	}
	if !contains(err.Error(), "jbos") {
		t.Errorf("error = %q, want it to name the bad field", err)
	}
}

func TestLowerTemplateEmptyHoleIsAnError(t *testing.T) {
	_, err := runWatch(t).LowerTemplate("x{{}}y")
	if err == nil {
		t.Fatal("want an error for an empty hole, got nil")
	}
}

func TestLowerURLEncodesOnlyABareQueryHole(t *testing.T) {
	e := shaped(t).WithQuery("query1")
	for src, want := range map[string]string{
		"https://x/?q={{query}}&n={{fleet.data.label}}": `"https://x/?q=\(Act.urlQuery(query1))&n=\(fleet.data.label)"`,
		"https://x/?q={{(query)}}":                      `"https://x/?q=\(Act.urlQuery(query1))"`,
		"https://x/?q={{ ((query)) // typed }}":         `"https://x/?q=\(Act.urlQuery(query1))"`,
		"file:///tmp/{{query}}":                         `"file:///tmp/\(Act.urlQuery(query1))"`,
		"~/Documents/{{query}}":                         `"~/Documents/\(query1)"`,
		"/tmp/{{fleet.data.label}}:{{query}}":           `"/tmp/\(fleet.data.label):\(query1)"`,
		"{{query}}":                                     `"\(query1)"`,
		"{{fleet.data.label}}/s?q={{query}}":            `"\(fleet.data.label)/s?q=\(Act.urlQuery(query1, after: "\(fleet.data.label)/"))"`,
		"{{fleet.data.label}}{{query}}/{{query}}":       `"\(fleet.data.label)\(Act.urlQuery(query1, after: "\(fleet.data.label)"))/\(Act.urlQuery(query1, after: "\(fleet.data.label)\(query1)/"))"`,
		"https://x/?q={{string(query)}}":                `"https://x/?q=\(query1)"`,
	} {
		got, err := e.LowerURL(src)
		if err != nil {
			t.Fatalf("LowerURL: %v", err)
		}
		if got != want {
			t.Errorf("%s\n got %q\nwant %q", src, got, want)
		}
	}
}

// Each query behind a hole tests the text before it for a scheme, which must not
// hold the tests of the queries before that one.
func TestLowerURLGrowsWithItsQueriesNotTheirPowers(t *testing.T) {
	src := "{{fleet.data.label}}/s?" + strings.Repeat("&k={{query}}", 20)
	got, err := shaped(t).WithQuery("query1").LowerURL(src)
	if err != nil {
		t.Fatalf("LowerURL: %v", err)
	}
	if len(got) > 20*len(src) {
		t.Errorf("a %d-byte target lowered to %d bytes", len(src), len(got))
	}
}

func TestLowerURLWithoutAQueryIsLowerTemplate(t *testing.T) {
	a, _ := shaped(t).LowerURL("https://x/{{fleet.data.label}}")
	b, _ := shaped(t).LowerTemplate("https://x/{{fleet.data.label}}")
	if a != b {
		t.Errorf("LowerURL %q, LowerTemplate %q", a, b)
	}
}

func TestQueryIsAStringInRunArgs(t *testing.T) {
	got, err := runWatch(t).WithQuery("query1").LowerTemplate("{{query}}")
	if err != nil || got != `"\(query1)"` {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestLowerJSONEscapesEveryHole(t *testing.T) {
	got, keys, err := shaped(t).WithQuery("query1").LowerJSON(`{"q":"{{query}}","n":"{{fleet.data.label}}"}`)
	if err != nil {
		t.Fatalf("LowerJSON: %v", err)
	}
	want := `"{\"q\":\"\(Act.jsonEscaped(query1))\",\"n\":\"\(Act.jsonEscaped(fleet.data.label))\"}"`
	if got != want || keys != "" {
		t.Errorf("\n got %q, keys %q\nwant %q and no keys", got, keys, want)
	}
}

func TestLowerJSONListsTheKeysOfObjectsWithAHoleInOne(t *testing.T) {
	e := shaped(t).WithQuery("query1")
	for src, want := range map[string]string{
		`{"limit":10,"{{query}}":20}`:                                    `[["limit", "\(query1)"]]`,
		`{"a":{"x":"{{query}}"},"b":[{"{{query}}":"y:","z":1},{"z":2}]}`: `[["\(query1)", "z"]]`,
		`{"{{query}}":{"n-{{query}}":1}}`:                                `[["n-\(query1)"], ["\(query1)"]]`,
		`["{{query}}",":"]`:                                              ``,
	} {
		if _, got, err := e.LowerJSON(src); err != nil || got != want {
			t.Errorf("%s\n got %q, %v\nwant %q", src, got, err, want)
		}
	}
}

// A }} inside a CEL string literal is text in the string, not the hole's end,
// and a quote inside a comment opens no string.
func TestLowerTemplateSkipsClosersInsideStrings(t *testing.T) {
	for src, want := range map[string]string{
		`{{"a}}b"}}`:                               `"\("a}}b")"`,
		`{{'}}'}} x`:                               `"\("}}") x"`,
		`{{"q\"}}"}}`:                              `"\("q\"}}")"`,
		`{{r"\}}"}}`:                               `"\("\\}}")"`,
		`{{"""a"}}b"""}}`:                          `"\("a\"}}b")"`,
		"{{fleet.ok // watch's health\n}} x":       `"\(String(fleet.ok)) x"`,
		"{{fleet.ok // watch's health}} x":         `"\(String(fleet.ok)) x"`,
		"{{// \"why\n'a//b}}c' // }}":              `"\("a//b}}c")"`,
		`{{fleet.out.contains("}}") ? "y" : "n"}}`: `"\((fleet.out.includes("}}") ? "y" : "n"))"`,
	} {
		got, err := runWatch(t).LowerTemplate(src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n got %s\nwant %s", src, got, want)
		}
	}
	if _, err := runWatch(t).LowerTemplate(`{{"a}}`); err == nil {
		t.Error(`{{"a}} lowered; its string never closes, so neither does the hole`)
	}
}

// A post: body arrives as JSON, so a hole's quotes and operators are JSON-escaped
// until the string holding them is decoded.
func TestLowerJSONReadsHolesAsWritten(t *testing.T) {
	got, _, err := runWatch(t).LowerJSON(`{"m":"{{fleet.ok ? \"up\" : \"down\"}}","h":"{{fleet.code < 2 && fleet.ok}} <\n"}`)
	if err != nil {
		t.Fatalf("LowerJSON: %v", err)
	}
	want := `"{\"m\":\"\(Act.jsonEscaped((fleet.ok ? "up" : "down")))\",\"h\":\"\(Act.jsonEscaped(String(((fleet.code < 2) && fleet.ok)))) <\\n\"}"`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

// What a field's action reads besides the typed text tells its rows apart: the
// text around a hole, both arms of a choice, and what the typed text is held to.
func TestReadsIsWhatAnActionTakesBesideQuery(t *testing.T) {
	for src, want := range map[string]string{
		"plain {{query}}":      ``,
		"{{fleet.data.label}}": `"\(fleet.data.label)"`,
		"a{{fleet.data.label}}-{{fleet.data.count}}b{{query}}c{{fleet.ok}}": `"a\(fleet.data.label)-\(String(fleet.data.count))b", "c\(String(fleet.ok))"`,
		"{{query == 'x' ? 'all' : fleet.data.label}}":                       `fleet.data.label`,
		"{{fleet.ok && query.startsWith(fleet.data.label)}}":                `String(fleet.ok), (fleet.ok ? fleet.data.label : "")`,
		"{{size(query) > fleet.data.count}}":                                `String(fleet.data.count)`,
		"{{query in fleet.data.tags}}":                                      `String(reflecting: fleet.data.tags)`,
		"{{fleet.data.jobs[size(query)].id}}":                               `String(reflecting: fleet.data.jobs)`,
	} {
		e := shaped(t).WithQuery("q")
		_, err := e.LowerTemplate(src)
		got := strings.Join(e.Reads(), ", ")
		if err != nil {
			got = "error"
		}
		if got != want {
			t.Errorf("%s reads\n %s\nwant\n %s", src, got, want)
		}
	}
	e := shaped(t).WithQuery("q")
	if _, _, err := e.LowerJSON(`{"{{fleet.data.label}}":"{{query}}","n":["{{fleet.data.count}}"]}`); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(e.Reads(), ", "), `"\(fleet.data.label)", "\(String(fleet.data.count))"`; got != want {
		t.Errorf("the body reads %s, want %s", got, want)
	}
}

// The same of a row of an each:, whose fields are read through it.
func TestReadsOfARowAreEachLargestPartWithoutQuery(t *testing.T) {
	row := obj(field("a", spec.TypeString), field("b", spec.TypeString), field("n", spec.TypeInt), field("any", spec.TypeAny),
		spec.Field{Name: "tags", Type: &spec.Type{Kind: spec.TypeList, Elem: &spec.Type{Kind: spec.TypeString}}})
	for src, want := range map[string]string{
		"{{it.a}}{{query}}{{it.a}}":                  `"\(it1.a)"`,
		"{{query.size() > 5 ? it.a : it.b}}":         `it1.a, it1.b`,
		"{{it.n > 2 && query == it.a ? 'x' : it.b}}": `String((it1.n > 2)), ((it1.n > 2) ? it1.a : ""), it1.b`,
		// No text reaches the arm a condition without query rules out.
		"{{it.n > 2 ? (query == it.a ? 'x' : 'y') : it.b}}":        `String((it1.n > 2)), ((it1.n > 2) ? it1.a : ""), ((it1.n > 2) ? "" : it1.b)`,
		"{{it.any ? query : it.a}}":                                `String(it1.any.asBool), (it1.any.asBool ? "" : it1.a)`,
		"{{it.n > 2 ? (it.any ? it.a : query) : it.b}}":            `String((it1.n > 2)), ((it1.n > 2) ? String(it1.any.asBool) : ""), ((it1.n > 2) ? (it1.any.asBool ? it1.a : "") : ""), ((it1.n > 2) ? "" : it1.b)`,
		"{{query == it.a || it.n > 2}}":                            `String((it1.n > 2)), ((it1.n > 2) ? "" : it1.a)`,
		"{{it.n > 2 && query != '' && query == it.a && it.n < 9}}": `String(((it1.n > 2) && (it1.n < 9))), (((it1.n > 2) && (it1.n < 9)) ? it1.a : "")`,
		"{{query in it.tags}}":                                     `String(reflecting: it1.tags)`,
		"{{it.any[query].name}}":                                   `String(reflecting: it1.any)`,
		"{{it.a.startsWith(query)}}":                               `it1.a`,
	} {
		e := (&Env{}).WithEach(row, "it1").WithQuery("query2")
		if _, err := e.LowerTemplate(src); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := strings.Join(e.Reads(), ", "); got != want {
			t.Errorf("%s reads %s, want %s", src, got, want)
		}
	}
}
