package site

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"iter"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gohtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/orochi235/perch/v2/internal/site/figure"
)

const repo = "https://github.com/orochi235/perch"

var md = goldmark.New(
	goldmark.WithExtensions(extension.Table),
	goldmark.WithRendererOptions(gohtml.WithUnsafe(), renderer.WithNodeRenderers(
		util.Prioritized(blockRenderer{}, 100),
		util.Prioritized(rawRenderer{}, 100),
		util.Prioritized(tableRenderer{}, 100), // ahead of the extension's own, at 500
	)),
)

// tableRenderer sets a table in a box of its own, since it can be wider than a
// phone and has to scroll.
type tableRenderer struct{}

func (tableRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(extast.KindTable, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<div class="table"><table>` + "\n")
		} else {
			_, _ = w.WriteString("</table></div>\n")
		}
		return ast.WalkContinue, nil
	})
}

// parse reads the markdown p publishes, which is part of doc. Its headings keep
// the ids they have in the whole of doc.
func (p *Page) parse(doc *document, part span) {
	ctx := parser.NewContext()
	for _, ref := range doc.refs {
		ctx.AddReference(ref)
	}
	p.markdown = doc.text[part.start:part.end]
	p.doc = md.Parser().Parse(text.NewReader(p.markdown), parser.WithContext(ctx))
	p.blocks = takeFences(p.doc, p.markdown, part.line)
	p.anchors = nil
	for h := range headings(p.doc) {
		if a := doc.headings[part.start+h.Pos()]; a.id != "" {
			h.SetAttributeString("id", []byte(a.id))
			p.anchors = append(p.anchors, a)
		}
	}
	var html htmlReader
	_ = ast.Walk(p.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if raw, ok := rawHTML(n, p.markdown); ok && entering {
			for piece := range html.pieces(raw) {
				for _, name := range piece.targets() {
					p.anchors = append(p.anchors, anchor{id: name, name: name})
				}
			}
		}
		return ast.WalkContinue, nil
	})
}

// promote lifts every heading by one level, for a page that is one section of
// its source: the section's own heading is now the page's title, and nothing
// may skip a level under it.
func (p *Page) promote() {
	for h := range headings(p.doc) {
		h.Level = max(h.Level-1, 1)
	}
}

// headings is every heading in doc, in order.
func headings(doc ast.Node) iter.Seq[*ast.Heading] {
	return func(yield func(*ast.Heading) bool) {
		_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if h, ok := n.(*ast.Heading); ok && entering && !yield(h) {
				return ast.WalkStop, nil
			}
			return ast.WalkContinue, nil
		})
	}
}

func (s *Site) renderMarkdown(p *Page) error {
	if err := s.rewriteLinks(p); err != nil {
		return err
	}
	var out bytes.Buffer
	if err := md.Renderer().Render(&out, p.markdown, p.doc); err != nil {
		return err
	}
	p.html = out.String()
	return nil
}

// rewriteLinks sends every relative link somewhere that exists on the site, and
// everything else to the file on GitHub, which has to be there. An image is published with the page.
// Links and images written as raw HTML go the same way.
func (s *Site) rewriteLinks(p *Page) error {
	var html htmlReader
	changed := map[ast.Node]*rawNode{} // replaced after the walk, which they would end
	err := ast.Walk(p.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			dest, err := s.rewrite(p, unescape(n.Destination))
			if err != nil {
				return ast.WalkStop, err
			}
			n.Destination = destination(dest)
		case *ast.Image:
			n.Destination = destination(s.publishImage(p, unescape(n.Destination)))
		case *ast.RawHTML, *ast.HTMLBlock:
			raw, _ := rawHTML(n, p.markdown)
			var out strings.Builder
			for piece := range html.pieces(raw) {
				text, err := piece.withURLs(func(attr, url string) (string, error) {
					if attr == "href" {
						return s.rewrite(p, url)
					}
					return s.publishImage(p, url), nil
				})
				if err != nil {
					return ast.WalkStop, err
				}
				out.WriteString(text)
			}
			if out.String() != string(raw) {
				changed[n] = &rawNode{html: out.String()}
			}
		}
		return ast.WalkContinue, nil
	})
	for n, to := range changed {
		n.Parent().ReplaceChild(n.Parent(), n, to)
	}
	return err
}

// unescape is what markdown source says once its backslashes and character
// references are read, which goldmark leaves for its renderer to do.
func unescape(markdown []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(markdown))))
}

// destination is a URL as a link in goldmark's tree holds one: escaped, so the
// renderer's own unescape gives it back.
func destination(url string) []byte {
	return []byte(strings.NewReplacer("&", "&amp;", `\`, "%5C").Replace(url))
}

// rewrite resolves one link written for a reader of the markdown. An anchor
// into a schema.md section that is now its own page is the case that matters:
// the text is unchanged and the target moved. A heading the linking page has
// itself wins over the same one on another page of its source; one that only
// several other pages have is an error, since the link could mean any of them. A
// heading's numbered id, which GitHub gives a repeated name, is never in doubt.
func (s *Site) rewrite(p *Page, dest string) (string, error) {
	u, ok := relativeLink(dest)
	if !ok || strings.HasPrefix(u.Path, "/") {
		return dest, nil // off the site, or for checkLinks to name
	}
	written, directive := fragment(u)
	frag, _ := url.PathUnescape(written)
	source := p.Source
	if u.Path != "" {
		source = filepath.ToSlash(filepath.Join(filepath.Dir(p.Source), u.Path))
	}

	targets := s.anchors[source+"#"+frag]
	own := slices.IndexFunc(targets, func(t target) bool { return t.page == p })
	switch {
	case own >= 0:
		return moved(pointedAt(u, targets[own].id, directive), ""), nil
	case len(targets) == 1:
		return moved(pointedAt(u, targets[0].id, directive), p.linkTo(targets[0].page)), nil
	case len(targets) > 1:
		var urls []string
		for _, t := range targets {
			urls = append(urls, t.page.URL)
		}
		return "", fmt.Errorf("%s links to %s, a heading on several pages: %s; rename one, so the link can say which it means",
			p.Source, dest, strings.Join(urls, ", "))
	case u.Path == "":
		return dest, nil
	}
	if target := s.pageFor(source); target != nil {
		return moved(u, p.linkTo(target)), nil
	}
	if !inRepo(s.Root, source) {
		return "", fmt.Errorf("%s links to %s, but the repo has no %s", p.Source, dest, source)
	}
	return repo + "/blob/main/" + moved(u, source), nil
}

// inRepo is whether root holds a file or directory at a slash-separated path,
// written in the case it has: GitHub minds case where this volume may not.
func inRepo(root, source string) bool {
	if !filepath.IsLocal(source) {
		return false
	}
	if source == "." {
		return true
	}
	dir := root
	for _, name := range strings.Split(source, "/") {
		entries, err := os.ReadDir(dir)
		if err != nil || !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name }) {
			return false
		}
		dir = filepath.Join(dir, name)
	}
	return true
}

// publishImage queues the file an image shows for writeAssets to copy, at its
// path in the repo, and returns where the page finds it.
func (s *Site) publishImage(p *Page, dest string) string {
	u, ok := relativeLink(dest)
	if !ok || strings.HasPrefix(u.Path, "/") {
		return dest // off the site, or for checkLinks to name
	}
	source := filepath.ToSlash(filepath.Join(filepath.Dir(p.Source), u.Path))
	if !filepath.IsLocal(source) {
		return dest // outside the repo: checkLinks names it
	}
	if !slices.Contains(s.images, source) {
		s.images = append(s.images, source)
	}
	return moved(u, p.root()+source)
}

// pointedAt is u with the fragment that names id, and a directive after it.
func pointedAt(u *url.URL, id, directive string) *url.URL {
	to := *u
	to.RawFragment = (&url.URL{Fragment: id}).EscapedFragment() + directive
	to.Fragment, _ = url.PathUnescape(to.RawFragment)
	return &to
}

// moved is the relative link u with its path, written unescaped, now path. Its
// query and fragment are the author's, and stay.
func moved(u *url.URL, path string) string {
	to := *u
	to.Path, to.RawPath = path, ""
	return to.String()
}

// relativeLink reads a link as a URL, its path decoded, or reports that it
// names another host or scheme.
func relativeLink(link string) (*url.URL, bool) {
	u, err := url.Parse(link)
	if err != nil {
		// Not a URL, so a path to nothing, which checkLinks then names.
		return &url.URL{Path: link}, true
	}
	return u, u.Scheme == "" && u.Host == ""
}

// pageFor is the page a whole file reads as: for schema.md, the one holding
// everything above its first section.
func (s *Site) pageFor(source string) *Page {
	for _, p := range s.pages {
		if p.Source != source {
			continue
		}
		if p.Schema == "" || p.Schema == introSection {
			return p
		}
	}
	return nil
}

func codeHTML(lang, code string) string {
	if lang == "yaml" {
		return `<pre><code class="yaml">` + figure.HighlightYAML(code) + `</code></pre>`
	}
	class := ""
	if lang != "" {
		class = ` class="` + html.EscapeString(lang) + `"`
	}
	return `<pre><code` + class + `>` + html.EscapeString(code) + `</code></pre>`
}
