package celswift

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	celast "cel.dev/cel-go/common/ast"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// LowerTemplate lowers text containing {{ }} holes to a Swift String
// expression. Literal text is escaped; each hole becomes an interpolation.
func (e *Env) LowerTemplate(src string) (string, error) {
	return e.lowerTemplate(src, func(_, _, lowered string) string { return lowered })
}

// LowerURL is LowerTemplate for an open: target: a hole that is query alone,
// however it is parenthesized or commented, is percent-encoded behind a URL's
// scheme, so the typed text arrives as one query parameter. A target without a
// scheme is a path, which Act.open takes literally.
func (e *Env) LowerURL(src string) (string, error) {
	start, _, _ := strings.Cut(src, "{{")
	first := true
	return e.lowerTemplate(src, func(expr, before, lowered string) string {
		literal := first
		first = false
		switch {
		case !e.isQuery(expr):
			return lowered
		case urlScheme.MatchString(start):
			return "Act.urlQuery(" + lowered + ")"
		case literal || !schemeStart.MatchString(start):
			return lowered
		}
		// An earlier hole may give the scheme, so the running app decides.
		return "Act.urlQuery(" + lowered + `, after: "` + before + `")`
	})
}

// urlScheme is text that starts with a URL's scheme, schemeStart is text that
// what follows could still complete to one, and schemeEnd is a character that
// ends a scheme's name or rules one out.
var (
	urlScheme   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	schemeStart = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*)?$`)
	schemeEnd   = regexp.MustCompile(`[^A-Za-z0-9+.-]`)
)

// schemeLead is the start of a template, as the inside of a Swift string literal,
// up to the first literal character no scheme's name can hold: nothing past it
// changes whether the text starts with a scheme. A hole goes in unwrapped, or
// each query's wrapper would repeat every one before it.
type schemeLead struct {
	b       strings.Builder
	settled bool
}

func (l *schemeLead) literal(text string) {
	if l.settled {
		return
	}
	if at := schemeEnd.FindStringIndex(text); at != nil {
		text = text[:at[1]]
		l.settled = true
	}
	l.b.WriteString(escapeInterpolated(text))
}

func (l *schemeLead) hole(lowered string) {
	if !l.settled {
		l.b.WriteString(`\(` + lowered + `)`)
	}
}

// isQuery is whether expr is the typed text itself, not something made from it.
func (e *Env) isQuery(expr string) bool {
	if _, ok := e.Query(); !ok {
		return false
	}
	x, err := node.ParseCEL(expr)
	return err == nil && x.Kind() == celast.IdentKind && x.AsIdent() == "query"
}

// LowerJSON is LowerTemplate for a post: body. The body is JSON perch wrote, so
// every hole sits inside a JSON string. Each string is decoded before its holes
// are read: the expressions in it were written in YAML, not in JSON's escaping.
//
// keys is a Swift [[String]] of the keys of each object with a hole in one, or
// "" without any: two of those keys may come out the same in the running app.
func (e *Env) LowerJSON(src string) (body, keys string, err error) {
	type object struct {
		keys []string
		hole bool
	}
	var open []object
	var holed []string
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(src); {
		if src[i] != '"' {
			switch src[i] {
			case '{':
				open = append(open, object{})
			case '}':
				if len(open) == 0 {
					return "", "", fmt.Errorf("%q: not a JSON document", src)
				}
				last := open[len(open)-1]
				open = open[:len(open)-1]
				if last.hole {
					holed = append(holed, "["+strings.Join(last.keys, ", ")+"]")
				}
			}
			b.WriteString(escapeInterpolated(src[i : i+1]))
			i++
			continue
		}
		end := jsonStringEnd(src, i)
		var text string
		if end < 0 || json.Unmarshal([]byte(src[i:end]), &text) != nil {
			return "", "", fmt.Errorf("%q: not a JSON document", src)
		}
		inner, err := e.templateBody(text, jsonText, func(_, _, lowered string) string { return "Act.jsonEscaped(" + lowered + ")" })
		if err != nil {
			return "", "", err
		}
		// The body is compact, so only a key has a colon right behind it.
		if len(open) > 0 && strings.HasPrefix(src[end:], ":") {
			key, err := e.LowerTemplate(text)
			if err != nil {
				return "", "", err
			}
			in := &open[len(open)-1]
			in.keys = append(in.keys, key)
			in.hole = in.hole || node.HasHole(text)
		}
		b.WriteString(`\"` + inner + `\"`)
		i = end
	}
	b.WriteByte('"')
	if len(holed) > 0 {
		keys = "[" + strings.Join(holed, ", ") + "]"
	}
	return b.String(), keys, nil
}

// jsonStringEnd is the offset just past the JSON string opening at s[i], or -1.
func jsonStringEnd(s string, i int) int {
	for j := i + 1; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '"':
			return j + 1
		}
	}
	return -1
}

// jsonText is s as the inside of a JSON string, left readable: no \u003c for <.
func jsonText(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	out := strings.TrimSuffix(b.String(), "\n")
	return out[1 : len(out)-1]
}

func (e *Env) lowerTemplate(src string, wrap func(expr, before, lowered string) string) (string, error) {
	inner, err := e.templateBody(src, func(s string) string { return s }, wrap)
	if err != nil {
		return "", err
	}
	return `"` + inner + `"`, nil
}

// templateBody is the inside of the Swift string literal for src: lit prepares
// literal text before it is escaped for Swift, and wrap encloses each hole, given
// as much of the target up to it as settles whether that starts with a scheme.
func (e *Env) templateBody(src string, lit func(string) string, wrap func(expr, before, lowered string) string) (string, error) {
	var b strings.Builder
	var fixed run
	var lead schemeLead
	rest := src
	for {
		before, after, found := strings.Cut(rest, "{{")
		b.WriteString(escapeInterpolated(lit(before)))
		fixed.text += escapeInterpolated(before)
		lead.literal(before)
		if !found {
			e.read(fixed)
			break
		}
		end := node.HoleEnd(after)
		if end < 0 {
			return "", fmt.Errorf("%q: unclosed {{", src)
		}
		expr, tail := strings.TrimSpace(after[:end]), after[end+2:]
		if expr == "" {
			return "", fmt.Errorf("%q: empty {{ }}", src)
		}
		lowered, err := e.LowerText(expr)
		if err != nil {
			return "", err
		}
		b.WriteString(`\(` + wrap(expr, lead.b.String(), lowered) + `)`)
		lead.hole(lowered)
		if err := e.readHole(&fixed, expr, lowered); err != nil {
			return "", err
		}
		rest = tail
	}
	return b.String(), nil
}

// escapeInterpolated escapes literal text for a Swift interpolated string
// literal. The backslash case must come first, and \( is what makes an
// interpolation, so a literal one has to be escaped too.
func escapeInterpolated(s string) string { return swiftEscapes.Replace(s) }

var swiftEscapes = newSwiftEscapes()

// newSwiftEscapes covers every ASCII control character: swiftc refuses a source
// file holding one raw, even inside a string literal.
func newSwiftEscapes() *strings.Replacer {
	pairs := []string{`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`, "\r", `\r`}
	for c := rune(0); c <= 0x7f; c++ {
		if unicode.IsControl(c) && !strings.ContainsRune("\n\t\r", c) {
			pairs = append(pairs, string(c), fmt.Sprintf(`\u{%X}`, c))
		}
	}
	return strings.NewReplacer(pairs...)
}
