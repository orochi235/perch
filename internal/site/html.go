package site

import (
	"bytes"
	"iter"
	"net/url"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// htmlReader reads HTML as a browser does, whole or in the pieces that markdown
// leaves it in. It holds what one piece leaves open for the next.
type htmlReader struct {
	templates int // how many <template>s are open, whose contents are in no page
}

// htmlPiece is one tag, comment or run of text.
type htmlPiece struct {
	text  string // as written
	tag   string // the element it opens, or "" where it opens none on the page
	attrs []html.Attribute
}

// pieces is everything in src, in order.
func (r *htmlReader) pieces(src []byte) iter.Seq[htmlPiece] {
	return func(yield func(htmlPiece) bool) {
		read := 0
		for z := html.NewTokenizer(bytes.NewReader(src)); ; {
			kind := z.Next()
			if kind == html.ErrorToken {
				// Reading from memory, the only error is the end, which can
				// come inside a tag.
				if read < len(src) {
					yield(htmlPiece{text: string(src[read:])})
				}
				return
			}
			piece := htmlPiece{text: string(z.Raw())}
			read += len(piece.text)
			switch kind {
			case html.StartTagToken, html.SelfClosingTagToken:
				token := z.Token()
				if r.templates == 0 {
					piece.tag, piece.attrs = token.Data, token.Attr
				}
				if token.Data == "template" {
					r.templates++
				}
			case html.EndTagToken:
				if name, _ := z.TagName(); string(name) == "template" {
					r.templates = max(r.templates-1, 0)
				}
			}
			if !yield(piece) {
				return
			}
		}
	}
}

// targets is every name a link can reach the piece's element by: its id, and
// the name of an <a>.
func (p htmlPiece) targets() []string {
	var names []string
	for _, a := range p.attrs {
		if a.Val != "" && (a.Key == "id" || a.Key == "name" && p.tag == "a") {
			names = append(names, a.Val)
		}
	}
	return names
}

// attrPattern is an attribute in a start tag as written, and its value with any
// quotes.
var attrPattern = regexp.MustCompile(`([^\s/>][^\s/>=]*)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]*))?`)

// withURLs is the piece as written but for the URLs in its attributes, each
// replaced with what change makes of it.
func (p htmlPiece) withURLs(change func(attr, url string) (string, error)) (string, error) {
	var out strings.Builder
	done := 0
	var written [][]int // where each attribute is; found once one changes
	for i, a := range p.attrs {
		val, err := mapURLs(a, func(url string) (string, error) { return change(a.Key, url) })
		if err != nil {
			return "", err
		}
		if val == a.Val {
			continue
		}
		if written == nil {
			name := 1 + len(p.tag) // past the <
			written = attrPattern.FindAllStringSubmatchIndex(p.text[name:], -1)
			for _, at := range written {
				for j := range at {
					at[j] += name
				}
			}
		}
		at := written[i]
		out.WriteString(p.text[done:at[4]] + `"` + html.EscapeString(val) + `"`)
		done = at[5]
	}
	return out.String() + p.text[done:], nil
}

// mapURLs is an attribute's value with each URL it holds replaced with what
// change makes of it. It alone says which attributes hold URLs.
func mapURLs(a html.Attribute, change func(url string) (string, error)) (string, error) {
	switch a.Key {
	case "href", "src", "poster":
		url := strings.TrimSpace(a.Val)
		if url == "" {
			return a.Val, nil
		}
		to, err := change(url)
		if to == url {
			to = a.Val
		}
		return to, err
	case "srcset":
		return mapSrcset(a.Val, change)
	}
	return a.Val, nil
}

// mapSrcset is mapURLs for a srcset: images, each with a size that may follow
// it. A comma ends one only after a space or at the end of its URL, since a URL
// can hold commas.
func mapSrcset(srcset string, change func(url string) (string, error)) (string, error) {
	const space = " \t\r\n\f"
	var out strings.Builder
	for {
		rest := strings.TrimLeft(srcset, ","+space)
		out.WriteString(srcset[:len(srcset)-len(rest)])
		if rest == "" {
			return out.String(), nil
		}
		end := strings.IndexAny(rest, space)
		if end < 0 {
			end = len(rest)
		}
		url := strings.TrimRight(rest[:end], ",")
		to, err := change(url)
		if err != nil {
			return "", err
		}
		next := len(url)
		if next == end { // its size is next
			if comma := strings.IndexByte(rest[end:], ','); comma >= 0 {
				next += comma
			} else {
				next = len(rest)
			}
		}
		out.WriteString(to + rest[len(url):next])
		srcset = rest[next:]
	}
}

// rawHTML is the HTML an author wrote at n, if that is what n is.
func rawHTML(n ast.Node, src []byte) ([]byte, bool) {
	switch n := n.(type) {
	case *ast.RawHTML:
		return n.Segments.Value(src), true
	case *ast.HTMLBlock:
		body := n.Lines().Value(src)
		if n.HasClosure() {
			body = append(body, n.ClosureLine.Value(src)...)
		}
		return body, true
	}
	return nil, false
}

// rawNode stands where raw HTML was, once its links are rewritten.
type rawNode struct {
	ast.BaseInline
	html string
}

var kindRawNode = ast.NewNodeKind("PerchRawHTML")

func (n *rawNode) Kind() ast.NodeKind { return kindRawNode }

func (n *rawNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// rawRenderer writes the HTML each rawNode holds.
type rawRenderer struct{}

func (rawRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindRawNode, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(n.(*rawNode).html)
		}
		return ast.WalkContinue, nil
	})
}

// fragment is a link's fragment as written, and the :~: directive that may
// follow it, which gives the browser text to find and is no part of the name.
func fragment(u *url.URL) (name, directive string) {
	name = u.EscapedFragment()
	if i := strings.Index(name, ":~:"); i >= 0 {
		return name[:i], name[i:]
	}
	return name, ""
}

// lands is whether a browser finds the place on a page that u's fragment names,
// by the rule of https://html.spec.whatwg.org/#find-the-indicated-part-of-the-document.
// targets are the page's own.
func lands(u *url.URL, targets map[string]bool) bool {
	written, _ := fragment(u)
	name, _ := url.PathUnescape(written)
	return written == "" || targets[written] || targets[name] || strings.EqualFold(name, "top")
}
