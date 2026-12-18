package figure

import (
	"html"
	"strings"
)

// HighlightYAML colors a menubar.yaml the way the docs read it: keys, strings,
// the values YAML gives meaning to, and comments. It is hand-written because
// the alternative is a syntax-highlighting library, and this file's grammar is
// the subset perch accepts.
func HighlightYAML(src string) string {
	h := highlighter{parent: -1}
	for i, line := range strings.Split(src, "\n") {
		if i > 0 {
			h.out.WriteByte('\n')
		}
		h.line(line)
	}
	return h.out.String()
}

// highlighter carries what a line leaves open for the next: a scalar's text
// runs on until its own rule ends it, and nothing in it is structure.
type highlighter struct {
	out    strings.Builder
	parent int  // the column of the key or dash the current value belongs to
	flow   int  // how many { and [ are open
	quote  byte // the quote an unfinished string opened with, or 0
	plain  bool // whether a plain scalar may go on
	block  bool // whether a | or > scalar is open
	indent int  // the open block scalar's indentation, or 0 until its first line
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
			h.plain = end == len(s)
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
			h.quote = c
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
			h.text(s[i:end])
			i = end
		default:
			token = i
			end, key := plainEnd(s, i, h.flow > 0)
			word := s[i:end]
			switch {
			case key:
				h.span("k", word)
			case literals[word] || isNumber(word):
				h.span("n", word)
			default:
				h.text(word)
			}
			h.plain = !key && end == len(s)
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
			h.span("s", s[start:i+1])
			return i + 1
		}
	}
	h.span("s", s[start:])
	return len(s)
}

var literals = map[string]bool{"true": true, "false": true, "null": true, "separator": true}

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

func isNumber(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if (r < '0' || r > '9') && r != '.' && r != '-' {
			return false
		}
	}
	return true
}

func (h *highlighter) text(s string) { h.out.WriteString(html.EscapeString(s)) }

func (h *highlighter) span(class, text string) {
	h.out.WriteString(`<span class="` + class + `">` + html.EscapeString(text) + `</span>`)
}
