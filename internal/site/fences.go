package site

import (
	"fmt"
	"strings"
)

// A fenced block leaves the markdown before goldmark sees it, replaced by a
// comment the renderer swaps back for HTML. Code is highlighted here rather
// than by a library, a preview is run, and `help <command>` is the CLI's own
// usage. Rendering them as HTML in place is not an option: a markdown HTML
// block ends at the first blank line, and code has blank lines in it.
type block struct {
	id     int
	lang   string
	code   string
	help   string
	yaml   string
	line   int
	states []stateFence
	html   string
}

type stateFence struct {
	name string
	body string
	line int
}

func (b *block) placeholder() string { return fmt.Sprintf("<!--perch-block-%d-->", b.id) }

// where is the block's place in its source, for an error to name.
func (b *block) where(p *Page) string { return fmt.Sprintf("%s:%d", p.Source, b.line) }

// where is the state's own place in its source.
func (f stateFence) where(p *Page) string { return fmt.Sprintf("%s:%d", p.Source, f.line) }

// extractFences rewrites src with every fenced block replaced by a placeholder.
// A yaml fence directly followed by state fences is one block: the file, and
// what it builds. first is the line of the source file src starts on.
func extractFences(src string, first int) (string, []*block) {
	lines := strings.Split(src, "\n")
	var out []string
	var blocks []*block

	for i := 0; i < len(lines); i++ {
		f, ok := fenceAt(lines[i])
		if !ok {
			out = append(out, lines[i])
			continue
		}
		body, end := f.body(lines, i)
		b := &block{id: len(blocks), line: first + i + 1}
		kind, rest := splitInfo(f.info)
		switch {
		case kind == "yaml" && rest == "":
			b.yaml = body
			end = collectStates(lines, end, first, b)
		case kind == "state", kind == "yaml" && rest == "template":
			// Nothing to preview: a state fence with no file above it, or a
			// template, which is not a menubar.yaml. Both stay code.
			b.lang, b.code = "yaml", body
		case kind == "help" && rest != "":
			b.help = rest
		default:
			b.lang, b.code = f.info, body
		}
		blocks = append(blocks, b)
		out = append(out, strings.Repeat(" ", f.indent)+b.placeholder())
		i = end
	}
	return strings.Join(out, "\n"), blocks
}

// collectStates takes the state fences following a yaml fence, across blank
// lines but nothing else. first is the source line lines starts on.
func collectStates(lines []string, from, first int, b *block) int {
	end := from
	for i := from + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		f, ok := fenceAt(lines[i])
		kind, name := splitInfo(f.info)
		if !ok || kind != "state" {
			return end
		}
		body, stop := f.body(lines, i)
		b.states = append(b.states, stateFence{name: name, body: body, line: first + i + 1})
		i, end = stop, stop
	}
	return end
}

// splitInfo separates a fence's first word, which says what it holds, from what
// follows it.
func splitInfo(info string) (kind, rest string) {
	kind, rest, _ = strings.Cut(strings.ReplaceAll(info, "\t", " "), " ")
	return kind, strings.TrimSpace(rest)
}

// fence is the line that opens a fenced block.
type fence struct {
	indent int
	mark   byte // '`' or '~'
	length int
	info   string
}

// fenceAt reads a line as a markdown parser outside any fence would: up to
// three spaces, then three or more of one mark.
func fenceAt(line string) (fence, bool) {
	indent, mark, length := fenceRun(line)
	if length < 3 {
		return fence{}, false
	}
	info := strings.TrimSpace(line[indent+length:])
	if mark == '`' && strings.Contains(info, "`") {
		return fence{}, false // a code span, on a line of its own
	}
	return fence{indent: indent, mark: mark, length: length, info: info}, true
}

// closes reports whether line ends the fence: its own mark, at least as long as
// it opened, and nothing after. A shorter run is part of what the fence shows.
func (f fence) closes(line string) bool {
	indent, mark, length := fenceRun(line)
	return mark == f.mark && length >= f.length && strings.TrimSpace(line[indent+length:]) == ""
}

// fenceRun measures the run of one fence mark a line starts with; length is 0
// when there is none, or when it is indented far enough to be code.
func fenceRun(line string) (indent int, mark byte, length int) {
	rest := strings.TrimLeft(line, " ")
	indent = len(line) - len(rest)
	if indent > 3 || rest == "" || rest[0] != '`' && rest[0] != '~' {
		return 0, 0, 0
	}
	return indent, rest[0], len(rest) - len(strings.TrimLeft(rest, rest[:1]))
}

// end is the line the fence opening at start closes on. One left open runs to
// the end of the page, as it does in markdown.
func (f fence) end(lines []string, start int) int {
	for i := start + 1; i < len(lines); i++ {
		if f.closes(lines[i]) {
			return i
		}
	}
	return len(lines)
}

// body returns what is inside the fence opening at start, less the fence's own
// indent, and the line it closes on.
func (f fence) body(lines []string, start int) (string, int) {
	end := f.end(lines, start)
	inside := make([]string, 0, end-start)
	for _, line := range lines[start+1 : end] {
		own := len(line) - len(strings.TrimLeft(line, " "))
		inside = append(inside, line[min(own, f.indent):])
	}
	return strings.Join(inside, "\n"), end
}
