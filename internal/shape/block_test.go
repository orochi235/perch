package shape

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// A list whose element does not fit on one line has to be written as a block
// sequence; flow style would have to nest a mapping inside a mapping inline.
func TestInferBlockSequenceForANestedElement(t *testing.T) {
	got, err := Infer([]byte(`{"xs": [{"a": {"b": 1}, "c": 2}]}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "xs:\n  -\n    a: {b: int}\n    c: int\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestInferNestsListsInsideLists(t *testing.T) {
	got, err := Infer([]byte(`{"grid": [[{"a": {"b": 1}}]]}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "grid:\n  -\n    -\n      a: {b: int}\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

// A field seen as both an int and a double is a double, not any: widening to
// any would cost the author every arithmetic comparison on it.
func TestInferWidensIntAndDoubleToDouble(t *testing.T) {
	for _, doc := range []string{
		`{"xs": [1, 1.5]}`,
		`{"xs": [1.5, 1]}`,
	} {
		got, err := Infer([]byte(doc))
		if err != nil {
			t.Fatalf("Infer(%s): %v", doc, err)
		}
		if got != "xs: [double]\n" {
			t.Errorf("%s: got %q, want double", doc, got)
		}
	}
}

// Past 2^53 a double skips ints, so an id or an epoch in nanoseconds would come
// out as another number. any keeps its digits. Every order has to agree.
func TestInferDoesNotRoundAnObservedInt(t *testing.T) {
	const big = "1760000000000000001"
	for _, c := range []struct {
		nums []string
		want string
	}{
		{[]string{"1", "0.5", big}, "any"},
		{[]string{"1", big, "0.5"}, "any"},
		{[]string{"0.5", "1", big}, "any"},
		{[]string{"0.5", big, "1"}, "any"},
		{[]string{big, "1", "0.5"}, "any"},
		{[]string{big, "0.5", "1"}, "any"},
		{[]string{big, "1"}, "int"},
		{[]string{"9007199254740992", "1.5"}, "double"},
		{[]string{"9007199254740993", "1.5"}, "any"},
		{[]string{"9223372036854775807", "1.5"}, "any"},
		{[]string{"-9223372036854775808", "1.5"}, "double"},
		// The same rule for an int written as a decimal.
		{[]string{big + ".0"}, "any"},
		{[]string{"-" + big + ".00"}, "any"},
		{[]string{big + "e0"}, "any"},
		{[]string{"1.760000000000000001E+18"}, "any"},
		{[]string{big + "00e-2"}, "any"},
		{[]string{big + ".0", "1"}, "any"},
		{[]string{"0.5", big + ".0"}, "any"},
		{[]string{"9223372036854775295.0"}, "any"},
		{[]string{"-9223372036854775807.0"}, "any"},
		{[]string{"9007199254740992.0"}, "double"},
		{[]string{"1.0", "1e3", "0.0", "0e5"}, "double"},
		{[]string{big + ".5"}, "double"},
		// The app has only a double for these, so any would keep nothing.
		{[]string{"9223372036854775296.0"}, "double"},
		{[]string{"9223372036854775808.0"}, "double"},
		{[]string{"1e999999999", "1e99999999999999999999"}, "double"},
	} {
		var across, objects [][]byte
		for _, n := range c.nums {
			across = append(across, []byte(`{"n": `+n+`}`))
			objects = append(objects, []byte(`{"n": [{"at": `+n+`}]}`))
		}
		list := [][]byte{[]byte(`{"n": [` + strings.Join(c.nums, ", ") + `]}`)}
		for _, in := range []struct {
			docs [][]byte
			want string
		}{
			{across, "n: " + c.want + "\n"},
			{list, "n: [" + c.want + "]\n"},
			{objects, "n: [{at: " + c.want + "}]\n"},
		} {
			got, err := InferAll(in.docs)
			if err != nil || got != in.want {
				t.Errorf("%q\n got %q, %v\nwant %q", in.docs, got, err, in.want)
			}
		}
	}
}

// null carries no type, and a field that is sometimes null is exactly the one a
// widget branches on, so it must widen rather than take the other sample's type.
func TestInferTreatsNullAsAny(t *testing.T) {
	got, err := InferAll([][]byte{
		[]byte(`{"err": null}`),
		[]byte(`{"err": "boom"}`),
	})
	if err != nil {
		t.Fatalf("InferAll: %v", err)
	}
	if got != "err: any\n" {
		t.Errorf("got %q, want any", got)
	}
}

func TestInferUnifiesNestedListElements(t *testing.T) {
	got, err := Infer([]byte(`{"xs": [[1], [1.5]]}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "xs: [[double]]\n" {
		t.Errorf("got %q", got)
	}
}

// Two documents in one sample is a stream, not a document; taking the first and
// ignoring the rest would infer a shape from part of the output.
func TestInferRejectsTrailingContent(t *testing.T) {
	for _, doc := range []string{`{"a": 1} {"b": 2}`, `{"a": 1} trailing`, `{"a": 1}]`} {
		if got, err := Infer([]byte(doc)); err == nil {
			t.Errorf("%s: want an error, inferred %q", doc, got)
		}
	}
}

func TestInferRejectsTruncatedJSON(t *testing.T) {
	const cut, empty = "the sample ends before its JSON is complete", "the sample is empty"
	for doc, want := range map[string]string{
		`{`: cut, `{"a"`: cut, `{"a":`: cut, `{"a": 1`: cut, `{"a": 1,`: cut, `{"a": [1,`: cut,
		`[`: cut, `[1`: cut, `"x`: cut, `tru`: cut, ``: empty, " \n": empty,
	} {
		if got, err := Infer([]byte(doc)); err == nil || err.Error() != want {
			t.Errorf("%q: got %q, %v, want %s", doc, got, err, want)
		}
	}
}

// Every way a sample can be refused has to say which of several it was.
func TestInferNamesTheSampleItCannotRead(t *testing.T) {
	good := `{"a": 1}`
	for _, c := range []struct {
		docs []string
		want string
	}{
		{[]string{good, `{"a": [1,`}, "sample 2: the sample ends"},
		{[]string{`{"a": [1,`, good}, "sample 1: the sample ends"},
		{[]string{good, good, ``}, "sample 3: the sample is empty"},
		{[]string{good, `{"a": x}`}, "sample 2: invalid character"},
		{[]string{good, "\"\xe9\""}, "sample 2: the sample is not UTF-8"},
		{[]string{good, `{} {}`}, "sample 2: trailing content"},
	} {
		var docs [][]byte
		for _, d := range c.docs {
			docs = append(docs, []byte(d))
		}
		got, err := InferAll(docs)
		if err == nil || !strings.HasPrefix(err.Error(), c.want) || !strings.Contains(err.Error(), "every --from, then every --sample") {
			t.Errorf("%q: got %q, %v, want %s", c.docs, got, err, c.want)
		}
	}
}

// A key is refused only once every sample is merged, and still has to be traced
// to the first of them that has it.
func TestInferNamesTheSampleWithAKeyTooLong(t *testing.T) {
	long := `{"` + strings.Repeat("k", 1100) + `": 1}`
	for name, c := range map[string]struct {
		docs []string
		want string
	}{
		"the second":              {[]string{`{"a": 1}`, long}, "sample 2: key "},
		"the first":               {[]string{long, `{"a": 1}`}, "sample 1: key "},
		"both":                    {[]string{long, long}, "sample 1: key "},
		"in an object they share": {[]string{`{"a": {"b": 1}}`, `{"a": ` + long + `}`}, "sample 2: key "},
		"in a list":               {[]string{`{"a": []}`, `{"a": [{"b": 1}, ` + long + `]}`}, "sample 2: key "},
		"alone":                   {[]string{long}, "key "},
	} {
		var docs [][]byte
		for _, d := range c.docs {
			docs = append(docs, []byte(d))
		}
		_, err := InferAll(docs)
		if err == nil || !strings.HasPrefix(err.Error(), c.want) || strings.Contains(err.Error(), sampleOrder) != (len(docs) > 1) {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
	// One that is not printed is no trouble.
	if got, err := InferAll([][]byte{[]byte(`{"a": null}`), []byte(`{"a": ` + long + `}`)}); err != nil || got != "a: any\n" {
		t.Errorf("under a position that is any: %q, %v", got, err)
	}
}

// shape: any says no more than leaving the shape out, so samples that are all
// null have nothing to declare.
func TestInferRejectsSamplesThatAreOnlyNull(t *testing.T) {
	for _, docs := range [][][]byte{{[]byte(`null`)}, {[]byte(`null`), []byte(`null`)}} {
		if got, err := InferAll(docs); err == nil {
			t.Errorf("%q: want an error, inferred %q", docs, got)
		}
	}
}

// Samples whose roots differ cannot share a shape, and the author needs to know
// which file to look at.
func TestInferNamesTheSampleWhoseRootDiffers(t *testing.T) {
	object, list, null := []byte(`{"a": 1}`), []byte(`[1]`), []byte(`null`)
	for _, c := range []struct {
		docs [][]byte
		want string
	}{
		{[][]byte{object, list}, "sample 2 printed a list, but sample 1 printed an object"},
		{[][]byte{list, object}, "sample 2 printed an object, but sample 1 printed a list"},
		{[][]byte{object, object, null}, "sample 3 printed null, but sample 1 printed an object"},
		{[][]byte{null, object}, "sample 2 printed an object, but sample 1 printed null"},
	} {
		got, err := InferAll(c.docs)
		if err == nil {
			t.Errorf("%q: want an error, inferred %q", c.docs, got)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q\n got %v\nwant %s", c.docs, err, c.want)
		}
	}
	got, err := InferAll([][]byte{[]byte(`1`), []byte(`1.5`)})
	if err != nil || got != "double\n" {
		t.Errorf("an int and a double: got %q, %v, want double", got, err)
	}
}

// Whitespace around the document is what a command's own trailing newline looks
// like, so it cannot be an error.
func TestInferIgnoresSurroundingWhitespace(t *testing.T) {
	got, err := Infer([]byte("\n\t {\"a\": 1}  \n\n"))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "a: int\n" {
		t.Errorf("got %q", got)
	}
}

// YAML refuses a raw control character even inside quotes, so a command that
// prints one in a key must still yield a block that parses.
func TestInferEscapesControlCharactersInKeys(t *testing.T) {
	got, err := Infer([]byte("{\"a\u007fb\": 1, \"c\u0085d\": 2}"))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := "\"a\\x7fb\": int\n\"c\\x85d\": int\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	var into map[string]string
	if err := yaml.Unmarshal([]byte(got), &into); err != nil {
		t.Fatalf("the escaped block is not valid YAML: %v", err)
	}
	if _, ok := into["a\u007fb"]; !ok {
		t.Errorf("the key did not survive escaping: %q", into)
	}
	// It parses, so perch build can refuse it against the line it came from.
	if _, err := reparse(t, got); err == nil {
		t.Error("want perch build to refuse a control character in a field name")
	}
}

// Past 1024 characters YAML needs the explicit ? key form, which a shape: block
// is not written in. Refusing names the key; emitting it would produce a block
// that fails to parse several lines away from the cause.
func TestInferRejectsAKeyTooLongForYAML(t *testing.T) {
	long := strings.Repeat("k", 1025)
	if got, err := Infer([]byte(`{"` + long + `": 1}`)); err == nil {
		t.Errorf("want an error, inferred %q", got)
	}
	if _, err := Infer([]byte(`{"` + strings.Repeat("k", 1024) + `": 1}`)); err != nil {
		t.Errorf("a 1024-character key is still usable: %v", err)
	}
}

// YAML counts characters, not bytes, and counts the quotes.
func TestInferMeasuresAKeyInCharacters(t *testing.T) {
	for _, n := range []int{400, 1022} {
		key := strings.Repeat("\u952e", n)
		got, err := Infer([]byte(`{"` + key + `": 1}`))
		if err != nil {
			t.Errorf("a %d-character key: %v", n, err)
			continue
		}
		var into map[string]string
		if err := yaml.Unmarshal([]byte(got), &into); err != nil {
			t.Errorf("a %d-character key is not valid YAML: %v", n, err)
		} else if into[key] != "int" {
			t.Errorf("a %d-character key did not survive: %q", n, into)
		}
	}
	if got, err := Infer([]byte(`{"` + strings.Repeat("\u952e", 1023) + `": 1}`)); err == nil {
		t.Errorf("1025 characters with the quotes: want an error, inferred %q", got)
	}
}

// A key under a position that widened to any is never printed, so its length
// cannot matter.
func TestInferIgnoresALongKeyTheMergeDrops(t *testing.T) {
	long := []byte(`{"details": {"` + strings.Repeat("k", 1025) + `": 1}}`)
	null := []byte(`{"details": null}`)
	for _, docs := range [][][]byte{{long, null}, {null, long}} {
		got, err := InferAll(docs)
		if err != nil || got != "details: any\n" {
			t.Errorf("got %q, %v, want details: any", got, err)
		}
	}
}

// A command whose result set is empty prints {}, and the block it produces has
// to be one an author can paste.
func TestInferWritesAnEmptyObjectAsBraces(t *testing.T) {
	got, err := Infer([]byte(`{}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if got != "{}\n" {
		t.Errorf("got %q, want {}", got)
	}
	if _, err := reparse(t, got); err != nil {
		t.Errorf("the empty block does not parse back: %v", err)
	}
}

// Every escape class, because one that comes out wrong makes the whole block
// unparseable rather than just the line it is on.
func TestInferKeyEscapes(t *testing.T) {
	cases := []struct{ key, want string }{
		{"plain", "plain"},
		{"_a1", "_a1"},
		{"content-type", `"content-type"`},
		{"1leading", `"1leading"`},
		{"", `""`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
		{"tab\there", `"tab\there"`},
		{"nl\nhere", `"nl\nhere"`},
		{"cr\rhere", `"cr\rhere"`},
		{"nul\x00here", `"nul\x00here"`},
		{"del\u007f", `"del\x7f"`},
		{"c1\u009f", `"c1\x9f"`},
		{"noncharacter\ufffe", `"noncharacter\ufffe"`},
		{"line\u2028sep", `"line\u2028sep"`},
		{"para\u2029sep", `"para\u2029sep"`},
		{"nel\u0085here", `"nel\x85here"`},
		{"emoji \U0001F600", "\"emoji \U0001F600\""},
	}
	for _, c := range cases {
		if got := yamlKey(c.key); got != c.want {
			t.Errorf("yamlKey(%q)\n got %s\nwant %s", c.key, got, c.want)
		}
	}
	// All of them together still have to parse back to the keys they came from.
	var b strings.Builder
	for _, c := range cases {
		b.WriteString(c.want + ": int\n")
	}
	var into map[string]string
	if err := yaml.Unmarshal([]byte(b.String()), &into); err != nil {
		t.Fatalf("escaped keys are not valid YAML: %v", err)
	}
	for _, c := range cases {
		if _, ok := into[c.key]; !ok {
			t.Errorf("key %q did not survive: %q", c.key, into)
		}
	}
}

// JSON allows a key twice, and the app's JSONDecoder keeps the first. The later
// ones say nothing about what the app reads, but still have to be JSON.
func TestInferKeepsTheFirstOfARepeatedKey(t *testing.T) {
	cases := []struct{ doc, want string }{
		{`{"a": 1, "a": 2}`, "a: int\n"},
		{`{"a": 1, "a": "x"}`, "a: int\n"},
		{`{"a": null, "a": "x"}`, "a: any\n"},
		{`{"a": 1, "b": 2, "\u0061": 1.5}`, "a: int\nb: int\n"},
		{`{"config": {"debug": false}, "config": {"port": 8080}}`, "config: {debug: bool}\n"},
		{`[{"a": {"x": 1}}, {"a": {"y": 2}, "a": {"z": 3}}]`, "-\n  a: {x: int, y: int}\n"},
	}
	for _, c := range cases {
		got, err := Infer([]byte(c.doc))
		if err != nil {
			t.Errorf("%s: %v", c.doc, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.doc, got, c.want)
		}
	}
	if got, err := Infer([]byte(`{"a": 1, "a": [1,,2]}`)); err == nil {
		t.Errorf("a repeated key with a malformed value: want an error, inferred %q", got)
	}
}

// A name perch build refuses is still printed, bare or quoted as the key
// requires, so the refusal lands on the line the author is looking at rather
// than on a field that silently went missing.
func TestInferPrintsNamesPerchBuildWillRefuse(t *testing.T) {
	for _, c := range []struct{ doc, want string }{
		{`{"_": 1}`, "_: int\n"},
		{`{"package": 1}`, "package: int\n"},
		{`{"in": 1}`, "in: int\n"},
		{`{"content-type": 1}`, `"content-type": int` + "\n"},
	} {
		got, err := Infer([]byte(c.doc))
		if err != nil {
			t.Errorf("%s: %v", c.doc, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.doc, got, c.want)
		}
		if _, err := reparse(t, got); err == nil {
			t.Errorf("%s: perch build accepted a name it should refuse", c.doc)
		}
	}
}

// null: is a null key, not the key "null", so a shape written that way says
// something other than what was inferred. The 1.1 forms are left bare, which is
// what keeps a field called n from being quoted.
func TestInferQuotesKeysYAMLWouldResolve(t *testing.T) {
	got, err := Infer([]byte(`{"null": 1, "TRUE": 2, "False": 3, "n": 4, "yes": 5, "nullish": 6}`))
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	want := `"null": int` + "\n" + `"TRUE": int` + "\n" + `"False": int` + "\nn: int\nyes: int\nnullish: int\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	var into map[string]string
	if err := yaml.Unmarshal([]byte(got), &into); err != nil {
		t.Fatalf("not valid YAML: %v", err)
	}
	for _, key := range []string{"null", "TRUE", "False", "n", "yes", "nullish"} {
		if _, ok := into[key]; !ok {
			t.Errorf("key %q did not come back as a string key: %v", key, into)
		}
	}
}
