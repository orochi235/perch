package site

import (
	"bytes"
	"html"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gohtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"

	"github.com/orochi235/perch/v2/internal/site/figure"
)

const repo = "https://github.com/orochi235/perch"

var md = goldmark.New(
	goldmark.WithExtensions(extension.Table),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(gohtml.WithUnsafe()),
)

// parse reads the markdown p publishes, which starts on line first of its
// source. The anchors come from the tree that is rendered, so a link resolved
// against them lands on an id the page has.
func (p *Page) parse(src string, first int) {
	body, blocks := extractFences(src, first)
	p.markdown, p.blocks = []byte(body), blocks
	p.doc = md.Parser().Parse(text.NewReader(p.markdown))
	p.anchors = nil
	_ = ast.Walk(p.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			if id, ok := h.AttributeString("id"); ok {
				p.anchors = append(p.anchors, string(id.([]byte)))
			}
		}
		return ast.WalkContinue, nil
	})
}

func (s *Site) renderMarkdown(p *Page) error {
	s.rewriteLinks(p)
	var out bytes.Buffer
	if err := md.Renderer().Render(&out, p.markdown, p.doc); err != nil {
		return err
	}
	// A table can be wider than a phone, so it scrolls in a box of its own.
	rendered := strings.NewReplacer("<table>", `<div class="table"><table>`, "</table>", "</table></div>").Replace(out.String())
	for _, b := range p.blocks {
		rendered = strings.Replace(rendered, b.placeholder(), b.html, 1)
	}
	p.html = rendered
	return nil
}

// rewriteLinks sends every relative link somewhere that exists on the site, and
// everything else to the file on GitHub. An image is published with the page.
func (s *Site) rewriteLinks(p *Page) {
	_ = ast.Walk(p.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			n.Destination = []byte(s.rewrite(p, string(n.Destination)))
		case *ast.Image:
			n.Destination = []byte(s.publishImage(p, string(n.Destination)))
		}
		return ast.WalkContinue, nil
	})
}

// rewrite resolves one link written for a reader of the markdown. An anchor
// into a schema.md section that is now its own page is the case that matters:
// the text is unchanged and the target moved.
func (s *Site) rewrite(p *Page, dest string) string {
	u, ok := relativeLink(dest)
	if !ok {
		return dest
	}
	path, frag := u.Path, u.Fragment

	if path == "" {
		if target, ok := s.anchors[p.Source+"#"+frag]; ok && target != p {
			return p.linkTo(target) + "#" + frag
		}
		return dest
	}

	source := filepath.ToSlash(filepath.Join(filepath.Dir(p.Source), path))
	if frag != "" {
		if target, ok := s.anchors[source+"#"+frag]; ok {
			return p.linkTo(target) + "#" + frag
		}
	}
	if target := s.pageFor(source); target != nil {
		return p.linkTo(target) + (&url.URL{Fragment: frag}).String()
	}
	return repo + "/blob/main/" + (&url.URL{Path: source, RawQuery: u.RawQuery, Fragment: frag}).String()
}

// publishImage queues the file an image shows for writeAssets to copy, at its
// path in the repo, and returns where the page finds it.
func (s *Site) publishImage(p *Page, dest string) string {
	u, ok := relativeLink(dest)
	if !ok {
		return dest
	}
	source := filepath.ToSlash(filepath.Join(filepath.Dir(p.Source), u.Path))
	if !filepath.IsLocal(source) {
		return dest // outside the repo: checkLinks names it
	}
	if !slices.Contains(s.images, source) {
		s.images = append(s.images, source)
	}
	return p.root() + (&url.URL{Path: source}).EscapedPath()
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
