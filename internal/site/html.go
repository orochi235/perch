package site

import (
	"bytes"
	"iter"
	"net/url"
	"strings"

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
