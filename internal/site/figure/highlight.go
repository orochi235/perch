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
// the values YAML gives meaning to, and comments. The YAML parser says what each
// scalar is; the scanner here only finds where one ends, and the punctuation and
// comments the parser does not report. It is hand-written because the
// alternative is a syntax-highlighting library.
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

// classify parses src and gives the class each scalar is colored with, by where
// it starts, or by where its anchor or tag does. A fence need not be a whole
// menubar.yaml, so src may not parse.
func classify(src string) (map[place]string, error) {
	lines := strings.Split(src, "\n")
	scalars := map[place]string{}
	var walk func(n *yaml.Node, as role)
	walk = func(n *yaml.Node, as role) {
		for i, c := range n.Content {
			walk(c, childRole(n, i, as))
		}
		quoted := n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0
		// A value left out is a null placed at whatever comes next.
		if n.Kind != yaml.ScalarNode || n.Value == "" && !quoted || n.Line > len(lines) {
			return
		}
		scalars[place{n.Line - 1, byteAt(lines[n.Line-1], n.Column-1)}] = class(n, as, quoted)
	}
	for dec := yaml.NewDecoder(strings.NewReader(src)); ; {
		var doc yaml.Node
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			return scalars, nil
		} else if err != nil {
			return nil, err
		}
		walk(&doc, value)
	}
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
func class(n *yaml.Node, as role, quoted bool) string {
	switch {
	case as == key:
		return "k"
	case quoted:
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
	scalars map[place]string // the class of each scalar, where src parsed
	parsed  bool
	row     int    // the line being colored
	marked  string // the class of the scalar an anchor or tag was just read for
	parent  int    // the column of the key or dash the current value belongs to
	flow    int    // how many { and [ are open
	quote   byte   // the quote an unfinished string opened with, or 0
	quoting string // the class of that string
	plain   bool   // whether a plain scalar may go on
	block   bool   // whether a | or > scalar is open
	indent  int    // the open block scalar's indentation, or 0 until its first line
}

// class is the class of the scalar starting at i, or otherwise's answer where
// src did not parse.
func (h *highlighter) class(i int, otherwise func() string) string {
	if !h.parsed {
		return otherwise()
	}
	class, ok := h.scalars[place{h.row, i}]
	if !ok {
		class = h.marked
	}
	h.marked = ""
	return class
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
	alone, _ := classify(word)
	return alone[place{}]
}

func (h *highlighter) line(s string) {
	start := len(s) - len(strings.TrimLeft(s, " "))
	blank := strings.TrimSpace(s) == ""
	if h.block {
		if !blank && h.indent == 0 {
			h.indent = max(start, h.parent+1)
		}
		if blank || start >= h.indent {
			h.text(s)
			return
		}
		h.block = false
	}
	if h.quote != 0 {
		h.value(s, h.quoted(s, 0, 0))
		return
	}
	if blank {
		h.text(s)
		return
	}
	h.text(s[:start])
	if h.plain {
		h.plain = false
		end, key := plainEnd(s, start, h.flow > 0)
		if !key && s[start] != '#' && (h.flow > 0 || start > h.parent) {
			h.text(s[start:end])
			h.plain = strings.TrimSpace(s[end:]) == ""
			h.value(s, end)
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
	h.value(s, start)
}

// value colors a line from i, where a token may start.
func (h *highlighter) value(s string, i int) {
	token := i // where the last scalar began, which a colon makes a key
	for i < len(s) {
		c := s[i]
		switch {
		case isSpace(c):
			h.text(s[i : i+1])
			i++
		case c == '#' && (i == 0 || isSpace(s[i-1])):
			h.span("c", s[i:])
			return
		case c == '"' || c == '\'':
			token = i
			h.quote, h.quoting = c, h.class(i, func() string { return "s" })
			i = h.quoted(s, i, i+1)
		case c == '{' || c == '[':
			h.flow++
			h.span("p", s[i:i+1])
			i++
		case h.flow > 0 && (c == '}' || c == ']' || c == ','):
			if c != ',' {
				h.flow--
			}
			h.span("p", s[i:i+1])
			i++
		case c == ':' && (endsKey(s, i, h.flow > 0) || h.flow > 0 && i > 0 && strings.IndexByte(`"'}]`, s[i-1]) >= 0):
			if h.flow == 0 {
				h.parent = token
			}
			h.span("p", ":")
			i++
		case h.flow == 0 && (c == '|' || c == '>'):
			end := i
			h.block, h.indent = true, 0
			for ; end < len(s) && !isSpace(s[end]); end++ {
				if s[end] >= '1' && s[end] <= '9' {
					h.indent = max(h.parent, 0) + int(s[end]-'0')
				}
			}
			h.text(s[i:end])
			i = end
		case c == '&' || c == '!' || c == '*':
			// An anchor or tag comes before the value it marks.
			end := i
			for end < len(s) && !isSpace(s[end]) && !(h.flow > 0 && isFlow(s[end])) {
				end++
			}
			if class, ok := h.scalars[place{h.row, i}]; ok {
				h.marked = class
			}
			h.text(s[i:end])
			i = end
		default:
			token = i
			end, key := plainEnd(s, i, h.flow > 0)
			word := s[i:end]
			if class := h.class(i, func() string { return guess(word, key) }); class != "" {
				h.span(class, word)
			} else {
				h.text(word)
			}
			h.plain = !key && strings.TrimSpace(s[end:]) == ""
			i = end
		}
	}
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
		if s[i] == ':' && endsKey(s, i, flow) {
			key = true
			break
		}
		if s[i] == '#' && i > start && isSpace(s[i-1]) || flow && isFlow(s[i]) {
			break
		}
	}
	return start + len(strings.TrimRight(s[start:i], " \t")), key
}

// endsKey is whether the colon at i is the one after a key, not one inside a
// URL or a host:port.
func endsKey(s string, i int, flow bool) bool {
	return endsToken(s, i+1) || flow && isFlow(s[i+1])
}

func endsToken(s string, i int) bool { return i == len(s) || isSpace(s[i]) }

func isSpace(c byte) bool { return c == ' ' || c == '\t' }

func isFlow(c byte) bool { return strings.IndexByte("{}[],", c) >= 0 }

func (h *highlighter) text(s string) { h.out.WriteString(html.EscapeString(s)) }

func (h *highlighter) span(class, text string) {
	h.out.WriteString(`<span class="` + class + `">` + html.EscapeString(text) + `</span>`)
}
