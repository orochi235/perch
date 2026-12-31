// Package shape infers a watch's shape declaration from one sample run, so the
// optional typing that normally goes unused because authoring it is a chore
// costs one command instead.
package shape

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/orochi235/perch/v2/internal/spec"
)

// plainKey is the shape of a JSON key that can be written bare in YAML. Anything
// else is quoted, so a key holding a colon or a leading digit still parses, and
// perch build can then reject it against the line it came from.
var plainKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// resolved are the bare words yaml.v3 takes as something other than a string,
// so a key spelled one of them is not the key it looks like: null: reads as a
// null key, not as the key "null". The YAML 1.1 y/n/on/off forms are left
// alone: yaml.v3 does not resolve them, and n is an ordinary field name.
var resolved = map[string]bool{
	"null": true, "Null": true, "NULL": true,
	"true": true, "True": true, "TRUE": true,
	"false": true, "False": true, "FALSE": true,
}

func yamlKey(name string) string {
	if plainKey.MatchString(name) && !resolved[name] {
		return name
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range name {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		// Not c-printable: the C0 controls, DEL, and the C1 range. NEL (0x85) is
		// c-printable but is a line break, and falls in the same range.
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			fmt.Fprintf(&b, `\x%02x`, r)
		// The other two line breaks, then the two noncharacters c-printable
		// stops short of.
		case r == 0x2028 || r == 0x2029 || r == 0xfffe || r == 0xffff:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Infer reads one JSON document and renders the YAML body of a shape: block.
func Infer(doc []byte) (string, error) { return InferAll([][]byte{doc}) }

// InferAll unions several samples. One healthy sample omits every field that
// only appears when something is wrong, which is disproportionately what a
// widget branches on, so more samples make a better declaration.
func InferAll(docs [][]byte) (string, error) {
	t, err := inferType(docs)
	if err != nil {
		return "", err
	}
	return render(t), nil
}

// observed is what the samples showed at one position. It is a spec.Type still
// being decided: settle turns it into one after every sample is merged.
type observed struct {
	kind   spec.TypeKind
	fields []observedField // TypeObject, in document order
	elem   *observed       // TypeList; nil while every list seen was empty
	// inexact is set once a number was an int no double holds exactly, however
	// it was written.
	inexact bool
}

type observedField struct {
	name   string
	sample int // the first to have it, counted from 0
	seen   *observed
}

// sampleOrder says which sample a number in an error means.
const sampleOrder = "samples count every --from, then every --sample"

// inSample is an error about sample i, counted from 0, which it names where there
// are others.
func inSample(i int, docs [][]byte, err error) error {
	if len(docs) == 1 {
		return err
	}
	return fmt.Errorf("sample %d: %w; %s", i+1, err, sampleOrder)
}

func inferType(docs [][]byte) (*spec.Type, error) {
	if len(docs) == 0 {
		return nil, fmt.Errorf("need at least one sample")
	}
	var t *observed
	var first string
	for i, doc := range docs {
		one, err := parseDocument(doc, i)
		if err != nil {
			return nil, inSample(i, docs, err)
		}
		// Below the root a disagreement widens to any. At the root that would
		// throw away every other sample's fields, so say which sample differs.
		root := rootName(one.kind)
		if i == 0 {
			first = root
		}
		if root != first {
			return nil, fmt.Errorf("sample %d printed %s, but sample 1 printed %s; %s", i+1, root, first, sampleOrder)
		}
		t = unify(t, one)
	}
	if t.kind == spec.TypeAny {
		return nil, fmt.Errorf("a sample that is only null says nothing about the shape")
	}
	settled, err := settle(t)
	var long *longKey
	if errors.As(err, &long) {
		err = inSample(long.sample, docs, err)
	}
	return settled, err
}

// longKey is a key too long to print, and the sample it was first seen in.
type longKey struct {
	key    string
	sample int
}

func (l *longKey) Error() string {
	return fmt.Sprintf("key %s… is too long for a shape field; YAML keys stop at 1024 characters", clip(l.key, 32))
}

// rootName says what a whole sample was. Int and double share a name because
// they widen to double, and any is what parse makes of a null.
func rootName(k spec.TypeKind) string {
	switch k {
	case spec.TypeObject:
		return "an object"
	case spec.TypeList:
		return "a list"
	case spec.TypeInt, spec.TypeDouble:
		return "a number"
	case spec.TypeAny:
		return "null"
	}
	return "a " + k.String()
}

// settle decides the type of each position. It runs after every sample is
// merged, because each of these depends on all of them:
//
// A list no sample put anything in has any for its elements. Until then they are
// unknown, which any observed element decides, where any would widen it.
//
// A number seen as both int and double is a double, unless one of the ints would
// change on the way through: an epoch in nanoseconds would show other digits. So
// would one written 1760000000000000001.0, which is a double here on its own. The
// app reads any as whichever the number is.
//
// A key too long to print is refused, here rather than where it is read because
// a key under a position that widened to any is never printed.
func settle(o *observed) (*spec.Type, error) {
	t := &spec.Type{Kind: o.kind}
	switch o.kind {
	case spec.TypeDouble:
		if o.inexact {
			t.Kind = spec.TypeAny
		}
	case spec.TypeObject:
		for _, f := range o.fields {
			// A shape: block is written in YAML's simple-key form, which tops out
			// at 1024 characters, quotes and escapes included. Rendering a longer
			// key emits a block that does not parse back.
			if key := yamlKey(f.name); utf8.RuneCountInString(key) > 1024 {
				return nil, &longKey{key, f.sample}
			}
			ft, err := settle(f.seen)
			if err != nil {
				return nil, err
			}
			t.Fields = append(t.Fields, spec.Field{Name: f.name, Type: ft})
		}
	case spec.TypeList:
		if o.elem == nil {
			t.Elem = &spec.Type{Kind: spec.TypeAny}
			return t, nil
		}
		elem, err := settle(o.elem)
		if err != nil {
			return nil, err
		}
		t.Elem = elem
	}
	return t, nil
}

// render writes the YAML body of a shape: block, whatever its root is. An object
// with no fields is written {} rather than as nothing at all: a command whose
// result set is empty still has to yield a block that parses.
func render(t *spec.Type) string {
	var b strings.Builder
	switch {
	case t.Kind == spec.TypeList && !flowable(t):
		writeElement(&b, t.Elem, 0)
		return b.String()
	case t.Kind != spec.TypeObject || len(t.Fields) == 0:
		return flow(t) + "\n"
	}
	for _, f := range t.Fields {
		writeField(&b, f, 0)
	}
	return b.String()
}

// readable returns the JSON text of a sample, refusing what the built app's
// decoder refuses and Go's quietly repairs: bytes that are not UTF-8, and \u
// escapes naming half a surrogate pair. It drops one leading byte order mark,
// which Go refuses and the app skips.
//
// A UTF-16 mark stands in for the charset an http watch reads in the response's
// headers, which a saved body has lost. Without one, text that is not UTF-8 stays
// refused: nothing in it says what it is.
func readable(doc []byte) ([]byte, error) {
	doc, err := fromUTF16(doc)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(doc); {
		r, size := utf8.DecodeRune(doc[i:])
		if r == utf8.RuneError && size == 1 {
			return nil, fmt.Errorf("the sample is not UTF-8: byte 0x%02x at offset %d", doc[i], i)
		}
		i += size
	}
	doc = bytes.TrimPrefix(doc, []byte("\ufeff"))
	for i := 0; i < len(doc); i++ {
		if doc[i] != '\\' {
			continue
		}
		r, ok := unicodeEscape(doc[i:])
		if !ok {
			i++ // the escaped character, which may be a backslash itself
			continue
		}
		if utf16.IsSurrogate(r) {
			low, _ := unicodeEscape(doc[i+6:])
			if utf16.DecodeRune(r, low) == utf8.RuneError {
				return nil, fmt.Errorf("the sample has %s, which is half of a surrogate pair", doc[i:i+6])
			}
			i += 6
		}
		i += 5
	}
	return doc, nil
}

// fromUTF16 is a document that starts with a UTF-16 byte order mark, as UTF-8 and
// without the mark. It returns any other as it is.
func fromUTF16(doc []byte) ([]byte, error) {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(doc, []byte{0xff, 0xfe}):
		order = binary.LittleEndian
	case bytes.HasPrefix(doc, []byte{0xfe, 0xff}):
		order = binary.BigEndian
	default:
		return doc, nil
	}
	if len(doc)%2 != 0 {
		return nil, fmt.Errorf("the sample is UTF-16 by its byte order mark, but ends halfway through a character: it is %d bytes long", len(doc))
	}
	out := make([]byte, 0, len(doc))
	for i := 2; i < len(doc); i += 2 {
		r := rune(order.Uint16(doc[i:]))
		if utf16.IsSurrogate(r) {
			low := rune(0)
			if i+2 < len(doc) {
				low = rune(order.Uint16(doc[i+2:]))
			}
			pair := utf16.DecodeRune(r, low)
			if pair == utf8.RuneError {
				return nil, fmt.Errorf("the sample is not UTF-16, though it has the byte order mark: 0x%04x at offset %d is half of a surrogate pair", r, i)
			}
			r = pair
			i += 2
		}
		out = utf8.AppendRune(out, r)
	}
	return out, nil
}

// unicodeEscape reads the \uXXXX that b starts with.
func unicodeEscape(b []byte) (rune, bool) {
	if len(b) < 6 || b[0] != '\\' || b[1] != 'u' {
		return 0, false
	}
	v, err := strconv.ParseUint(string(b[2:6]), 16, 16)
	return rune(v), err == nil
}

// parseDocument reads sample i.
func parseDocument(doc []byte, i int) (*observed, error) {
	doc, err := readable(doc)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	t, err := parse(dec, i, 0)
	if endsEarly(err) {
		if len(bytes.Trim(doc, " \t\r\n")) == 0 {
			return nil, fmt.Errorf("the sample is empty")
		}
		return nil, fmt.Errorf("the sample ends before its JSON is complete")
	}
	if err != nil {
		return nil, err
	}
	// Not dec.Token(): it reports trailing bytes that are not valid JSON as an
	// error, which reads as "no more tokens" and lets them through.
	// Not bytes.TrimSpace either: it drops a form feed, which the app's own
	// decoder refuses.
	if rest := bytes.Trim(doc[dec.InputOffset():], " \t\r\n"); len(rest) > 0 {
		return nil, fmt.Errorf("trailing content after the JSON document: %q", clip(string(rest), 40))
	}
	return t, nil
}

// endsEarly reports whether err is one Go's decoder gives a document that stops
// short: an EOF, or between two tokens a syntax error known only by its text.
func endsEarly(err error) bool {
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		return syntax.Error() == "unexpected end of JSON input"
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

// maxDepth is how many lists and objects deep the built app reads: Foundation's
// JSONDecoder refuses a whole document that nests any further. Go's token reader
// has no limit of its own.
const maxDepth = 512

// parse reads one value of a sample, which depth lists and objects enclose.
func parse(dec *json.Decoder, sample, depth int) (*observed, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		if depth == maxDepth {
			return nil, fmt.Errorf("the sample nests lists and objects more than %d deep, which the built app cannot read", maxDepth)
		}
		switch v {
		case '{':
			return parseObject(dec, sample, depth+1)
		case '[':
			return parseArray(dec, sample, depth+1)
		}
		return nil, fmt.Errorf("unexpected %v", v)
	case string:
		return &observed{kind: spec.TypeString}, nil
	case bool:
		return &observed{kind: spec.TypeBool}, nil
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return &observed{kind: spec.TypeInt, inexact: !doubleHolds(n)}, nil
		}
		n, ok := wholeNumber(v.String())
		return &observed{kind: spec.TypeDouble, inexact: ok && !doubleHolds(n)}, nil
	case nil:
		return &observed{kind: spec.TypeAny}, nil
	}
	return nil, fmt.Errorf("unexpected JSON token %v", tok)
}

// wholeNumber reads a number written with a point or an exponent whose value is
// nonetheless an int, as 1760000000000000001.0 is. The app's decoder reads such a
// number as that int, except where the nearest double is 2^63 or more: there it
// has only the double, so there are no digits to keep and this reports false.
func wholeNumber(s string) (int64, bool) {
	s, negative := strings.CutPrefix(s, "-")
	exp := 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		// An exponent past 32 bits is no int whatever the digits before it.
		e, err := strconv.ParseInt(s[i+1:], 10, 32)
		if err != nil {
			return 0, false
		}
		s, exp = s[:i], int(e)
	}
	whole, frac, _ := strings.Cut(s, ".")
	exp -= len(frac)
	digits := strings.TrimLeft(whole+frac, "0")
	if digits == "" {
		return 0, true
	}
	trimmed := strings.TrimRight(digits, "0")
	exp += len(digits) - len(trimmed)
	// An int64 has at most 19 digits, which also bounds the zeros written here.
	if exp < 0 || len(trimmed)+exp > 19 {
		return 0, false
	}
	n, err := strconv.ParseInt(trimmed+strings.Repeat("0", exp), 10, 64)
	if negative {
		n = -n
	}
	if err != nil || float64(n) >= 1<<63 {
		return 0, false
	}
	return n, true
}

// doubleHolds reports whether n survives a round trip through a double. The top
// of the range rounds up to 2^63, which does not convert back to an int64.
func doubleHolds(n int64) bool {
	f := float64(n)
	return f < 1<<63 && int64(f) == n
}

// parseObject reads the fields of an object that is itself depth deep.
func parseObject(dec *json.Decoder, sample, depth int) (*observed, error) {
	t := &observed{kind: spec.TypeObject}
	seen := map[string]bool{}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, ok := key.(string)
		if !ok {
			return nil, fmt.Errorf("object key is not a string")
		}
		ft, err := parse(dec, sample, depth)
		if err != nil {
			return nil, err
		}
		// JSON allows a key twice, and the app's decoder keeps the first. A field
		// only a later one has would build and then always show its zero value.
		if seen[name] {
			continue
		}
		seen[name] = true
		t.fields = append(t.fields, observedField{name: name, sample: sample, seen: ft})
	}
	_, err := dec.Token() // closing }
	return t, err
}

// parseArray leaves elem nil for an empty list, which says nothing about its
// elements; settle fills in what is still nil once every sample is merged.
func parseArray(dec *json.Decoder, sample, depth int) (*observed, error) {
	var elem *observed
	for dec.More() {
		et, err := parse(dec, sample, depth)
		if err != nil {
			return nil, err
		}
		elem = unify(elem, et)
	}
	if _, err := dec.Token(); err != nil { // closing ]
		return nil, err
	}
	return &observed{kind: spec.TypeList, elem: elem}, nil
}

// unify widens two observations of the same position into one. A nil one is no
// observation, and yields to the other.
// Objects union their fields; anything else that disagrees becomes any.
func unify(a, b *observed) *observed {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.kind == spec.TypeAny || b.kind == spec.TypeAny:
		return &observed{kind: spec.TypeAny}
	case a.kind == spec.TypeObject && b.kind == spec.TypeObject:
		return unifyObjects(a, b)
	case a.kind == spec.TypeList && b.kind == spec.TypeList:
		return &observed{kind: spec.TypeList, elem: unify(a.elem, b.elem)}
	case a.kind == b.kind:
		if b.inexact {
			return b
		}
		return a
	case isNumber(a.kind) && isNumber(b.kind):
		return &observed{kind: spec.TypeDouble, inexact: a.inexact || b.inexact}
	}
	return &observed{kind: spec.TypeAny}
}

func isNumber(k spec.TypeKind) bool { return k == spec.TypeInt || k == spec.TypeDouble }

func unifyObjects(a, b *observed) *observed {
	out := &observed{kind: spec.TypeObject}
	seen := map[string]int{}
	for _, f := range a.fields {
		seen[f.name] = len(out.fields)
		out.fields = append(out.fields, f)
	}
	for _, f := range b.fields {
		if i, ok := seen[f.name]; ok {
			out.fields[i].seen = unify(out.fields[i].seen, f.seen)
			continue
		}
		out.fields = append(out.fields, f)
	}
	return out
}

// flowable reports whether a type fits on one line, which is how the design
// doc's own example is written.
func flowable(t *spec.Type) bool {
	switch t.Kind {
	case spec.TypeObject:
		for _, f := range t.Fields {
			if f.Type.Kind == spec.TypeObject || f.Type.Kind == spec.TypeList {
				return false
			}
		}
		return true
	case spec.TypeList:
		return flowable(t.Elem)
	}
	return true
}

func flow(t *spec.Type) string {
	switch t.Kind {
	case spec.TypeObject:
		parts := make([]string, 0, len(t.Fields))
		for _, f := range t.Fields {
			parts = append(parts, yamlKey(f.Name)+": "+flow(f.Type))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case spec.TypeList:
		return "[" + flow(t.Elem) + "]"
	}
	return t.Kind.String()
}

func writeField(b *strings.Builder, f spec.Field, indent int) {
	pad := strings.Repeat(" ", indent)
	if flowable(f.Type) {
		fmt.Fprintf(b, "%s%s: %s\n", pad, yamlKey(f.Name), flow(f.Type))
		return
	}
	switch f.Type.Kind {
	case spec.TypeObject:
		fmt.Fprintf(b, "%s%s:\n", pad, yamlKey(f.Name))
		for _, sub := range f.Type.Fields {
			writeField(b, sub, indent+2)
		}
	case spec.TypeList:
		fmt.Fprintf(b, "%s%s:\n", pad, yamlKey(f.Name))
		writeElement(b, f.Type.Elem, indent+2)
	}
}

func writeElement(b *strings.Builder, t *spec.Type, indent int) {
	pad := strings.Repeat(" ", indent)
	if flowable(t) {
		fmt.Fprintf(b, "%s- %s\n", pad, flow(t))
		return
	}
	fmt.Fprintf(b, "%s-\n", pad)
	switch t.Kind {
	case spec.TypeObject:
		for _, f := range t.Fields {
			writeField(b, f, indent+2)
		}
	case spec.TypeList:
		writeElement(b, t.Elem, indent+2)
	}
}

// clip shortens a string for a diagnostic without splitting a rune, which would
// put a broken character in the message.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
