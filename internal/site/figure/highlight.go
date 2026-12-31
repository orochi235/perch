package figure

import (
	"errors"
	"html"
	"io"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// HighlightYAML colors a menubar.yaml the way the docs read it: keys, strings,
// the values YAML gives meaning to, and comments. The YAML parser says where each
// scalar starts, what it is, what it says, and how far in a block one has to be;
// the scanner here follows that to where one ends, and colors what lies between
// them, the punctuation and comments the parser does not report. Where src does
// not parse the scanner has only its own guesses. It is hand-written because
// the alternative is a syntax-highlighting library.
func HighlightYAML(src string) string {
	scalars, err := classify(src)
	h := highlighter{parent: -1, scalars: scalars, parsed: err == nil}
	for i, line := range strings.Split(src, "\n") {
		if i > 0 {
			h.out.WriteByte('\n')
		}
		h.row = i
		line, cr := strings.CutSuffix(line, "\r")
		h.line(line)
		if cr {
			h.out.WriteByte('\r')
		}
	}
	return h.out.String()
}

// place is where a scalar starts: its line and the byte it starts at, from 0.
type place struct{ row, at int }

// scalar is what the parser says of one.
type scalar struct {
	class  string
	style  yaml.Style
	text   string // what it says, its line breaks folded where it is plain
	parent int    // the column of the block mapping or sequence holding it, or -1
}

// classify parses src and gives each scalar by where it starts, or by where its
// anchor or tag does. A fence need not be a whole menubar.yaml, so src may not
// parse.
func classify(src string) (map[place]scalar, error) {
	lines := strings.Split(src, "\n")
	scalars := map[place]scalar{}
	var walk func(n *yaml.Node, as role, parent int)
	walk = func(n *yaml.Node, as role, parent int) {
		if len(n.Content) > 0 && n.Kind != yaml.DocumentNode && n.Style&yaml.FlowStyle == 0 {
			parent = blockColumn(n, lines)
		}
		for i, c := range n.Content {
			walk(c, childRole(n, i, as), parent)
		}
		written := n.Value != "" || n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0
		// A value left out is a null placed at whatever comes next.
		if n.Kind != yaml.ScalarNode || !written || n.Line > len(lines) {
			return
		}
		scalars[place{n.Line - 1, byteAt(lines[n.Line-1], n.Column-1)}] = scalar{class(n, as), n.Style, n.Value, parent}
	}
	for dec := yaml.NewDecoder(strings.NewReader(src)); ; {
		var doc yaml.Node
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			return scalars, nil
		} else if err != nil {
			return nil, err
		}
		walk(&doc, value, -1)
	}
}

// blockColumn is the column the entries of a block mapping or sequence start
// at. The parser places one with an anchor or tag there instead, which can be on
// the line above, so its first entry says: from the dash or question mark ahead
// of it, if it has one.
func blockColumn(n *yaml.Node, lines []string) int {
	if n.Anchor == "" && n.Style&yaml.TaggedStyle == 0 {
		return n.Column - 1
	}
	first := n.Content[0]
	if first.Line > len(lines) {
		return n.Column - 1
	}
	line := lines[first.Line-1]
	before := strings.TrimRight(line[:byteAt(line, first.Column-1)], " \t")
	if strings.HasSuffix(before, "-") || strings.HasSuffix(before, "?") {
		return len(before) - 1
	}
	return first.Column - 1
}

// role is what a node is to the one holding it.
type role int

const (
	value role = iota
	key
	menu // a list of menu items, or a template's mapping of them
	item // an entry of a menu
)

// childRole is the role of n's ith child, where n's own is as. A fence can hold
// a menu's items alone, so a list that is the whole document is one.
func childRole(n *yaml.Node, i int, as role) role {
	switch {
	case n.Kind == yaml.DocumentNode && n.Content[i].Kind == yaml.SequenceNode:
		return menu
	case n.Kind == yaml.MappingNode && i%2 == 0:
		return key
	case n.Kind == yaml.MappingNode && (as == menu || n.Content[i-1].Value == "menu"):
		return menu
	case n.Kind == yaml.SequenceNode && as == menu:
		return item
	}
	return value
}

// class is the CSS class a scalar is colored with, or "" for plain text.
func class(n *yaml.Node, as role) string {
	switch {
	case as == key:
		return "k"
	case n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0:
		return "s"
	case as == item && n.Value == "separator":
		return "n"
	}
	switch n.Tag {
	case "!!int", "!!float", "!!bool", "!!null":
		return "n"
	}
	return ""
}

// byteAt is the byte offset of s's nth character.
func byteAt(s string, n int) int {
	at := 0
	for ; n > 0 && at < len(s); n-- {
		_, size := utf8.DecodeRuneInString(s[at:])
		at += size
	}
	return at
}

// highlighter carries what a line leaves open for the next: a scalar's text
// runs on until its own rule ends it, and nothing in it is structure.
type highlighter struct {
	out     strings.Builder
	scalars map[place]scalar // each scalar, where src parsed
	parsed  bool
	row     int     // the line being colored
	marked  *scalar // the one an anchor or tag was just read for
	parent  int     // the column of what holds the current value
	flow    int     // how many { and [ are open
	quote   byte    // the quote an unfinished string opened with, or 0
	quoting string  // the class of that string, or of the plain scalar
	plain   bool    // whether a plain scalar may go on
	rest    string  // what is still to come of it, where src parsed
	block   bool    // whether a | or > scalar is open
	indent  int     // the open block scalar's indentation, or 0 until its first line
}

// guess is the class of a word in YAML that does not parse as a whole: a key
// where a colon says so, and otherwise what the word is by itself.
func guess(word string, key bool) string {
	switch {
	case key:
		return "k"
	case word == "separator":
		return "n"
	}
	scalars, _ := classify(word)
	if alone := scalars[place{}]; alone.text == word {
		return alone.class
	}
	return ""
}

func (h *highlighter) line(s string) {
	start := len(s) - len(strings.TrimLeft(s, " "))
	blank := strings.TrimSpace(s) == ""
	if h.block {
		if !blank && h.indent == 0 {
			h.indent = max(start, h.parent+1, 1)
		}
		if blank || start >= h.indent {
			h.text(s)
			return
		}
		h.block = false
	}
	switch {
	case h.quote != 0:
		h.tokens(s, h.quoted(s, 0, 0))
	case blank:
		h.text(s)
	case h.parsed && h.plain:
		start = len(s) - len(strings.TrimLeft(s, " \t"))
		h.text(s[:start])
		h.tokens(s, h.known(s, start))
	case h.parsed:
		h.text(s[:start])
		h.tokens(s, start)
	default:
		h.text(s[:start])
		h.guessLine(s, start)
	}
}

// guessLine colors a line of YAML that does not parse, from its first character.
func (h *highlighter) guessLine(s string, start int) {
	if h.plain {
		h.plain = false
		end, key := plainEnd(s, start, h.flow > 0)
		if !key && s[start] != '#' && (h.flow > 0 || start > h.parent) {
			h.text(s[start:end])
			h.plain = strings.TrimSpace(s[end:]) == ""
			h.tokens(s, end)
			return
		}
	}
	if h.flow == 0 {
		if start == 0 && (s == "---" || s == "...") {
			h.span("p", s)
			h.parent = -1
			return
		}
		for start < len(s) && s[start] == '-' && endsToken(s, start+1) {
			h.span("p", "-")
			h.parent = start
			next := start + 1
			for next < len(s) && isSpace(s[next]) {
				next++
			}
			h.text(s[start+1 : next])
			start = next
		}
	}
	h.tokens(s, start)
}

// tokens colors a line from i, where a token may start.
func (h *highlighter) tokens(s string, i int) {
	last := i // where the last scalar began, which a colon makes a key
	for i < len(s) {
		if isSpace(s[i]) {
			h.text(s[i : i+1])
			i++
			continue
		}
		if s[i] == '&' || s[i] == '!' || s[i] == '*' {
			// An anchor or tag comes before the value it marks.
			end := i
			for end < len(s) && !isSpace(s[end]) && !(h.flow > 0 && isFlow(s[end])) {
				end++
			}
			if marked, ok := h.scalars[place{h.row, i}]; ok {
				h.marked = &marked
			}
			h.text(s[i:end])
			i = end
			continue
		}
		if h.parsed {
			i = h.token(s, i)
			continue
		}
		i = h.guessToken(s, i, &last)
	}
}

// token colors the token at i, and returns where the line goes on. What the
// parser reports no scalar at is a comment or punctuation.
func (h *highlighter) token(s string, i int) int {
	found, ok := h.scalars[place{h.row, i}]
	switch {
	case ok:
	case s[i] == '#':
		h.span("c", s[i:])
		return len(s)
	case i == 0 && s[i] == '%':
		h.text(s) // a directive to the parser
		return len(s)
	case i == 0 && (strings.HasPrefix(s, "---") || strings.HasPrefix(s, "...")) && endsToken(s, 3):
		h.span("p", s[:3])
		return 3
	case strings.IndexByte("{}[],", s[i]) >= 0, strings.IndexByte("-?:", s[i]) >= 0 && endsToken(s, i+1),
		s[i] == ':' && h.marked == nil: // as in {"a":1}
		switch s[i] {
		case '{', '[':
			h.flow++
		case '}', ']':
			h.flow--
		}
		h.span("p", s[i:i+1])
		return i + 1
	case h.marked != nil:
		found = *h.marked
	default: // the rest of a scalar whose lines the parser counts otherwise
		end, _ := plainEnd(s, i, h.flow > 0)
		h.text(s[i:end])
		return end
	}
	h.marked = nil
	switch {
	case found.style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0:
		h.quote, h.quoting = s[i], found.class
		return h.quoted(s, i, i+1)
	case found.style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		h.parent = found.parent
		return h.header(s, i)
	}
	h.quoting, h.rest = found.class, found.text
	return h.known(s, i)
}

// known colors a plain scalar from i, as far as this line has what is still to
// come of it, and returns where the line goes on.
func (h *highlighter) known(s string, i int) int {
	end := i + len(h.rest)
	h.plain = false
	if !strings.HasPrefix(s[i:], h.rest) {
		// The parser folds a line break into a space, and the blank lines
		// after it into breaks.
		end = i + len(strings.TrimRight(s[i:], " \t"))
		if rest, ok := strings.CutPrefix(h.rest, s[i:end]); ok {
			h.plain, h.rest = true, strings.TrimLeft(rest, " \n")
		}
	}
	h.colored(h.quoting, s[i:end])
	return end
}

// header colors the | or > at i that a block scalar opens with, and returns
// where the line goes on.
func (h *highlighter) header(s string, i int) int {
	end := i
	h.block, h.indent = true, 0
	for ; end < len(s) && !isSpace(s[end]); end++ {
		if s[end] >= '1' && s[end] <= '9' {
			h.indent = max(h.parent, 0) + int(s[end]-'0')
		}
	}
	h.text(s[i:end])
	return end
}

// guessToken is token where src does not parse. last is where the last scalar
// began.
func (h *highlighter) guessToken(s string, i int, last *int) int {
	c := s[i]
	switch {
	case c == '#' && (i == 0 || isSpace(s[i-1]) || isFlow(s[i-1])):
		h.span("c", s[i:])
		return len(s)
	case c == '"' || c == '\'':
		*last = i
		h.quote, h.quoting = c, "s"
		return h.quoted(s, i, i+1)
	case c == '{' || c == '[':
		h.flow++
		h.span("p", s[i:i+1])
		return i + 1
	case h.flow > 0 && (c == '}' || c == ']' || c == ','):
		if c != ',' {
			h.flow--
		}
		h.span("p", s[i:i+1])
		return i + 1
	case c == ':' && (endsToken(s, i+1) || h.flow > 0 && i > 0 && strings.IndexByte(`"'}]`, s[i-1]) >= 0):
		if h.flow == 0 {
			h.parent = *last
		}
		h.span("p", ":")
		return i + 1
	case h.flow == 0 && (c == '|' || c == '>'):
		return h.header(s, i)
	}
	*last = i
	end, key := plainEnd(s, i, h.flow > 0)
	h.colored(guess(s[i:end], key), s[i:end])
	h.plain = !key && strings.TrimSpace(s[end:]) == ""
	return end
}

// quoted colors the open string from start, looking for its close from i, and
// returns where the line goes on.
func (h *highlighter) quoted(s string, start, i int) int {
	for ; i < len(s); i++ {
		switch {
		case h.quote == '"' && s[i] == '\\':
			i++
		case s[i] != h.quote:
		case h.quote == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++ // '' is an apostrophe
		default:
			h.quote = 0
			h.span(h.quoting, s[start:i+1])
			return i + 1
		}
	}
	h.span(h.quoting, s[start:])
	return len(s)
}

// plainEnd is where the unquoted scalar at start ends on its line, less the
// space after it, and whether a colon there makes it a key.
func plainEnd(s string, start int, flow bool) (end int, key bool) {
	i := start
	for ; i < len(s); i++ {
		if s[i] == ':' && endsToken(s, i+1) { // not one inside a URL or a host:port
			key = true
			break
		}
		if s[i] == '#' && i > start && isSpace(s[i-1]) || flow && isFlow(s[i]) {
			break
		}
	}
	return start + len(strings.TrimRight(s[start:i], " \t")), key
}

func endsToken(s string, i int) bool { return i == len(s) || isSpace(s[i]) }

func isSpace(c byte) bool { return c == ' ' || c == '\t' }

func isFlow(c byte) bool { return strings.IndexByte("{}[],", c) >= 0 }

func (h *highlighter) text(s string) { h.out.WriteString(html.EscapeString(s)) }

// colored is s in a class, or as it is where the class is "".
func (h *highlighter) colored(class, s string) {
	if class == "" {
		h.text(s)
		return
	}
	h.span(class, s)
}

func (h *highlighter) span(class, text string) {
	h.out.WriteString(`<span class="` + class + `">` + html.EscapeString(text) + `</span>`)
}
