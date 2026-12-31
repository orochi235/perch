package site

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// A fenced block is drawn here rather than by goldmark: code is highlighted, a
// preview is run, and `help <command>` is the CLI's own usage. It stands in the
// page's tree as a blockNode, which renders as its HTML. The HTML cannot go
// into the markdown instead: a markdown HTML block ends at the first blank
// line, and code has blank lines in it.
type block struct {
	kind   blockKind
	text   string // what the fence holds, or the command to quote help for
	lang   string // of a codeBlock
	line   int
	states []stateFence // of a specBlock
	html   string
}

type blockKind int

const (
	codeBlock blockKind = iota
	specBlock           // a whole menubar.yaml
	helpBlock
)

type stateFence struct {
	name string
	body string
	line int
}

// where is the block's place in its source, for an error to name.
func (b *block) where(p *Page) string { return fmt.Sprintf("%s:%d", p.Source, b.line) }

// where is the state's own place in its source.
func (f stateFence) where(p *Page) string { return fmt.Sprintf("%s:%d", p.Source, f.line) }

// shown is the block's text as a page sets it, without its last line's end.
func (b *block) shown() string { return strings.TrimSuffix(b.text, "\n") }

// takeFences replaces every fenced block in doc, parsed from src, with a
// blockNode. A yaml fence directly followed by state fences is one block: the
// file, and what it builds. first is the line of the source file src starts on.
func takeFences(doc ast.Node, src []byte, first int) []*block {
	var fences []*ast.FencedCodeBlock
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if f, ok := n.(*ast.FencedCodeBlock); ok && entering {
			fences = append(fences, f)
		}
		return ast.WalkContinue, nil
	})

	// The line below each fence's opening one. Fences are visited in order, so
	// the count carries on from the last.
	at, line := 0, first+1
	below := func(f *ast.FencedCodeBlock) int {
		line += bytes.Count(src[at:f.Pos()], []byte("\n"))
		at = f.Pos()
		return line
	}

	var blocks []*block
	for _, f := range fences {
		if f.Parent() == nil {
			continue // a state, taken with the file above it
		}
		info, body := fenceText(f, src)
		b := &block{text: body, line: below(f)}
		kind, rest := splitInfo(info)
		switch {
		case kind == "yaml" && rest == "":
			b.kind = specBlock
			for {
				state, ok := f.NextSibling().(*ast.FencedCodeBlock)
				if !ok {
					break
				}
				info, body := fenceText(state, src)
				kind, name := splitInfo(info)
				if kind != "state" {
					break
				}
				b.states = append(b.states, stateFence{name: name, body: body, line: below(state)})
				state.Parent().RemoveChild(state.Parent(), state)
			}
		case kind == "state", kind == "yaml" && rest == "template":
			// Nothing to preview: a state fence with no file above it, or a
			// template, which is not a menubar.yaml. Both stay code.
			b.lang = "yaml"
		case kind == "help" && rest != "":
			b.kind, b.text = helpBlock, rest
		default:
			b.lang = info
		}
		blocks = append(blocks, b)
		f.Parent().ReplaceChild(f.Parent(), f, &blockNode{block: b})
	}
	return blocks
}

// fenceText is a fence's info string, and what is inside it, whole: the last
// line's end is part of a YAML block scalar there.
func fenceText(f *ast.FencedCodeBlock, src []byte) (info, body string) {
	if f.Info != nil {
		info = string(f.Info.Segment.Value(src))
	}
	return info, string(f.Lines().Value(src))
}

// splitInfo separates a fence's first word, which says what it holds, from what
// follows it.
func splitInfo(info string) (kind, rest string) {
	kind, rest, _ = strings.Cut(strings.ReplaceAll(info, "\t", " "), " ")
	return kind, strings.TrimSpace(rest)
}

// blockNode is a fenced block's place in a page's tree.
type blockNode struct {
	ast.BaseBlock
	block *block
}

var kindBlockNode = ast.NewNodeKind("PerchBlock")

func (n *blockNode) Kind() ast.NodeKind { return kindBlockNode }

func (n *blockNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// blockRenderer writes the HTML each block was given.
type blockRenderer struct{}

func (blockRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindBlockNode, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(n.(*blockNode).block.html + "\n")
		}
		return ast.WalkContinue, nil
	})
}
