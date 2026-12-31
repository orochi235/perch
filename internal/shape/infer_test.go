package shape

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/orochi235/perch/v2/internal/spec"
	"gopkg.in/yaml.v3"
)

func TestInferScalars(t *testing.T) {
	got, err := Infer([]byte(`{"n": 3, "d": 1.5, "s": "x", "b": true}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "n: int\nd: double\ns: string\nb: bool\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestInferKeepsDocumentOrder(t *testing.T) {
	got, err := Infer([]byte(`{"z": 1, "a": 2, "m": 3}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "z: int\na: int\nm: int\n" {
		t.Errorf("got %q, want the order the command printed", got)
	}
}

// The design doc's own example, from what `onto top --once --json` would print.
func TestInferListOfObjectsUsesFlowStyle(t *testing.T) {
	got, err := Infer([]byte(`{
	  "nodes": [{"name": "studio", "up": true}],
	  "jobs": [{"id": "j1", "node": "studio", "cmd": "build"}]
	}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "nodes: [{name: string, up: bool}]\n" +
		"jobs: [{id: string, node: string, cmd: string}]\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestInferUnifiesDisagreeingElementsAsAny(t *testing.T) {
	got, err := Infer([]byte(`{"xs": [{"a": 1}, {"a": "one"}]}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "xs: [{a: any}]\n" {
		t.Errorf("got %q, want the disagreeing field widened to any", got)
	}
}

func TestInferUnionsFieldsAcrossElements(t *testing.T) {
	got, err := Infer([]byte(`{"xs": [{"a": 1}, {"b": "two"}]}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "xs: [{a: int, b: string}]\n" {
		t.Errorf("got %q, want fields from every element", got)
	}
}

func TestInferEmptyListIsAny(t *testing.T) {
	got, err := Infer([]byte(`{"xs": []}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "xs: [any]\n" {
		t.Errorf("got %q", got)
	}
}

// An idle sample's empty list says nothing about its elements, so it must not
// erase what a busy sample showed, in either order or at any depth.
func TestInferEmptyListYieldsToObservedElements(t *testing.T) {
	for _, tc := range []struct {
		docs []string
		want string
	}{
		{[]string{`{"jobs": []}`, `{"jobs": [{"id": "j1"}]}`}, "jobs: [{id: string}]\n"},
		{[]string{`{"jobs": [{"id": "j1"}]}`, `{"jobs": []}`}, "jobs: [{id: string}]\n"},
		{[]string{`{"grid": [[], [1]]}`}, "grid: [[int]]\n"},
		{[]string{`{"xs": [{"tags": []}, {"tags": ["a"]}]}`}, "xs:\n  -\n    tags: [string]\n"},
		{[]string{`{"xs": []}`, `{"xs": []}`}, "xs: [any]\n"},
		{[]string{`{"xs": []}`, `{"xs": [1]}`, `{"xs": ["a"]}`}, "xs: [any]\n"},
		{[]string{`{"xs": [null]}`, `{"xs": [1]}`}, "xs: [any]\n"},
	} {
		var docs [][]byte
		for _, d := range tc.docs {
			docs = append(docs, []byte(d))
		}
		got, err := InferAll(docs)
		if err != nil {
			t.Fatalf("InferAll(%q): %v", tc.docs, err)
		}
		if got != tc.want {
			t.Errorf("%q\n got %q\nwant %q", tc.docs, got, tc.want)
		}
	}
}

func TestInferNestedObjectUsesBlockStyle(t *testing.T) {
	got, err := Infer([]byte(`{"a": {"b": {"c": 1}}}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "a:\n  b: {c: int}\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

// A watch's data can be a list or a scalar, and shape: takes either.
func TestInferWritesAListOrScalarRoot(t *testing.T) {
	for doc, want := range map[string]string{
		`[{"id": "j1"}]`:    "[{id: string}]\n",
		`[[1], [2.5]]`:      "[[double]]\n",
		`[]`:                "[any]\n",
		`[{"a": {"b": 1}}]`: "-\n  a: {b: int}\n",
		`3`:                 "int\n",
		`"x"`:               "string\n",
		`true`:              "bool\n",
	} {
		got, err := Infer([]byte(doc))
		if err != nil {
			t.Errorf("%s: %v", doc, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n got %q\nwant %q", doc, got, want)
		}
	}
}

func TestInferRejectsInvalidJSON(t *testing.T) {
	if _, err := Infer([]byte(`not json`)); err == nil {
		t.Fatal("want an error for invalid JSON, got nil")
	}
}

func TestInferAllowsOnlyJSONWhitespaceAfterTheDocument(t *testing.T) {
	if _, err := Infer([]byte("{\"count\": 2} \t\r\n")); err != nil {
		t.Fatalf("JSON whitespace after the document: %v", err)
	}
	if _, err := Infer([]byte("{\"count\": 2}\n\f")); err == nil {
		t.Fatal("want an error for a form feed after the document, got nil")
	}
}

// Go's decoder and the one in the built app part ways on these, and it is the
// app that has to read what the watch prints.
func TestInferReadsTheTextTheAppReads(t *testing.T) {
	const bom = "\ufeff"
	for _, doc := range []string{
		bom + `{"a": "x"}`,
		bom + "{\"a\": \"x\"}\r\n",
		`{"a": "\ud83d\ude00"}`,
		`{"a": "\uD83D\uDE00\u00e9"}`,
		`{"a": "\\ud83d"}`,
		`{"a": "\ufffd"}`,
		"{\"a\": \"\ufffd\"}",
	} {
		if got, err := Infer([]byte(doc)); err != nil || got != "a: string\n" {
			t.Errorf("%q: got %q, %v", doc, got, err)
		}
	}
	for _, c := range []struct{ doc, want string }{
		{bom + bom + `{"a": 1}`, "invalid character"},
		{"{\"a\": \"Andr\xe9\"}", "byte 0xe9 at offset 11"},
		{`{"a": "\ud83d"}`, `\ud83d`},
		{`{"a": "\ude00"}`, `\ude00`},
		{`{"a": "\ud83dx\ude00"}`, `\ud83d`},
		{`{"a": "\ud83d\ud83d\ude00"}`, `\ud83d`},
		{`{"a": "\\\ud83d"}`, `\ud83d`},
		{`{"\ud83d": 1}`, `\ud83d`},
	} {
		got, err := Infer([]byte(c.doc))
		if err == nil {
			t.Errorf("%q: want an error, inferred %q", c.doc, got)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: got %v, want it to mention %s", c.doc, err, c.want)
		}
	}
}

// The app reads such a body by the charset its response names, and a saved one has
// only the mark to say it.
func TestInferReadsUTF16WithAByteOrderMark(t *testing.T) {
	encode := func(order binary.AppendByteOrder, units ...uint16) []byte {
		out := order.AppendUint16(nil, 0xfeff)
		for _, u := range units {
			out = order.AppendUint16(out, u)
		}
		return out
	}
	doc := `{"é😀": 1, "b": ["x😀"]}`
	want, err := Infer([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range []binary.AppendByteOrder{binary.LittleEndian, binary.BigEndian} {
		body := encode(order, utf16.Encode([]rune(doc))...)
		if got, err := Infer(body); err != nil || got != want {
			t.Errorf("%v: got %q, %v, want %q", order, got, err, want)
		}
		if _, err := Infer(body[:len(body)-1]); err == nil || !strings.Contains(err.Error(), "ends halfway") {
			t.Errorf("%v: cut short: %v", order, err)
		}
		for _, units := range [][]uint16{{'"', 0xd83d, '"'}, {'"', 0xde00, '"'}, {'"', 0xd83d}} {
			if _, err := InferAll([][]byte{[]byte(`"x"`), encode(order, units...)}); err == nil || !strings.HasPrefix(err.Error(), "sample 2: ") || !strings.Contains(err.Error(), "half of a surrogate pair") {
				t.Errorf("%v: %x: %v", order, units, err)
			}
		}
	}
}

// An inferred shape is only useful if perch can read it back.
func TestInferredShapeParsesBackAsASpec(t *testing.T) {
	for _, doc := range []string{
		`{"nodes": [{"name": "studio", "up": true}], "jobs": [{"id": "j1", "cmd": "b"}]}`,
		`{"a": {"b": {"c": 1}}, "d": 1.5, "e": []}`,
		`{"xs": [{"a": 1}, {"b": "two"}]}`,
	} {
		body, err := Infer([]byte(doc))
		if err != nil {
			t.Fatalf("Infer(%s): %v", doc, err)
		}
		indented := "      " + strings.ReplaceAll(strings.TrimRight(body, "\n"), "\n", "\n      ")
		yaml := "app: {name: a, id: b, icon: circle, interval: 1s}\n" +
			"watch:\n  w:\n    run: [x]\n    json: true\n    shape:\n" + indented + "\n" +
			"menu: [{text: Quit, quit: true}]\n"
		s, err := spec.Parse([]byte(yaml))
		if err != nil {
			t.Errorf("inferred shape does not parse back:\n%s\n%v", yaml, err)
			continue
		}
		if s.Watches[0].Shape == nil {
			t.Errorf("shape was dropped for %s", doc)
		}
	}
}

// One healthy sample misses exactly the fields a widget most needs: the
// failure-path ones, omitted when nothing is wrong.
func TestInferAllUnionsFieldsAcrossSamples(t *testing.T) {
	got, err := InferAll([][]byte{
		[]byte(`{"jobs": [{"id": "j1"}]}`),
		[]byte(`{"jobs": [{"id": "j2", "error": "boom"}], "pruned": 3}`),
	})
	if err != nil {
		t.Fatalf("InferAll: %v", err)
	}
	want := "jobs: [{id: string, error: string}]\npruned: int\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestInferAllWidensDisagreementAcrossSamples(t *testing.T) {
	got, err := InferAll([][]byte{
		[]byte(`{"n": 1}`),
		[]byte(`{"n": "one"}`),
	})
	if err != nil {
		t.Fatalf("InferAll: %v", err)
	}
	if got != "n: any\n" {
		t.Errorf("got %q, want the field widened to any", got)
	}
}

func TestInferAllNeedsAtLeastOneSample(t *testing.T) {
	if _, err := InferAll(nil); err == nil {
		t.Fatal("want an error for no samples, got nil")
	}
}

// A key perch cannot use as an identifier still has to come out as valid YAML,
// so perch build reports it against the line the author is looking at.
func TestInferQuotesKeysThatAreNotIdentifiers(t *testing.T) {
	got, err := Infer([]byte(`{"content-type": "json", "a: b": 1, "": 2, "ok": true}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "\"content-type\": string\n\"a: b\": int\n\"\": int\nok: bool\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	var into map[string]any
	if err := yaml.Unmarshal([]byte(got), &into); err != nil {
		t.Fatalf("inferred shape is not valid YAML: %v", err)
	}
}
