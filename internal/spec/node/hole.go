package node

import "strings"

// HasHole reports whether s holds a whole {{ }} hole.
func HasHole(s string) bool {
	_, after, found := strings.Cut(s, "{{")
	return found && HoleEnd(after) >= 0
}

// SoleHole is the expression in s when s is one {{ }} hole and nothing else.
func SoleHole(s string) (expr string, ok bool) {
	after, found := strings.CutPrefix(strings.TrimSpace(s), "{{")
	if !found {
		return "", false
	}
	end := HoleEnd(after)
	if end < 0 || end+2 != len(after) {
		return "", false
	}
	expr = strings.TrimSpace(after[:end])
	return expr, expr != ""
}

// FillHoles is s with each whole {{ }} hole replaced by with.
func FillHoles(s, with string) string {
	var b strings.Builder
	for {
		before, after, found := strings.Cut(s, "{{")
		end := -1
		if found {
			end = HoleEnd(after)
		}
		if end < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(before + with)
		s = after[end+2:]
	}
}

// HoleEnd is the offset of the }} that closes a hole, skipping any inside a CEL
// string literal: "a}}b" is one string, not the end of the hole. A quote in a
// // comment opens no string, but a }} there still closes, so that
// {{w.ok // note}} is a whole hole. -1 if none.
func HoleEnd(s string) int {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\'':
			raw := i > 0 && (s[i-1] == 'r' || s[i-1] == 'R')
			end := stringEnd(s, i, raw)
			if end < 0 {
				return -1
			}
			i = end - 1
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i+1 < len(s) && s[i+1] != '\n' && !strings.HasPrefix(s[i+1:], "}}") {
				i++
			}
		case c == '}' && i+1 < len(s) && s[i+1] == '}':
			return i
		}
	}
	return -1
}

// stringEnd is the offset just past the CEL string literal opening at s[i],
// single or triple quoted, or -1 if it never closes. A raw string has no escapes.
func stringEnd(s string, i int, raw bool) int {
	q := s[i : i+1]
	if strings.HasPrefix(s[i:], q+q+q) {
		q = q + q + q
	}
	for j := i + len(q); j < len(s); j++ {
		if !raw && s[j] == '\\' {
			j++
			continue
		}
		if strings.HasPrefix(s[j:], q) {
			return j + len(q)
		}
	}
	return -1
}
