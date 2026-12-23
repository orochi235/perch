package site

import (
	"bytes"
	"fmt"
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
	if err := s.rewriteLinks(p); err != nil {
		return err
	}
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
func (s *Site) rewriteLinks(p *Page) error {
	return ast.Walk(p.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			dest, err := s.rewrite(p, string(n.Destination))
			if err != nil {
				return ast.WalkStop, err
			}
			n.Destination = []byte(dest)
		case *ast.Image:
			n.Destination = []byte(s.publishImage(p, string(n.Destination)))
		}
		return ast.WalkContinue, nil
	})
}

// rewrite resolves one link written for a reader of the markdown. An anchor
// into a schema.md section that is now its own page is the case that matters:
// the text is unchanged and the target moved. A heading the linking page has
// itself wins over the same one on another page of its source; one that only
// several other pages have is an error, since the link could mean any of them.
func (s *Site) rewrite(p *Page, dest string) (string, error) {
	u, ok := relativeLink(dest)
	if !ok {
		return dest, nil
	}
	source, frag := p.Source, u.Fragment
	if u.Path != "" {
		source = filepath.ToSlash(filepath.Join(filepath.Dir(p.Source), u.Path))
	}
	fragment := (&url.URL{Fragment: frag}).String()

	targets := s.anchors[source+"#"+frag]
	switch {
	case slices.Contains(targets, p):
		return fragment, nil
	case len(targets) == 1:
		return p.linkTo(targets[0]) + fragment, nil
	case len(targets) > 1:
		var urls []string
		for _, t := range targets {
			urls = append(urls, t.URL)
		}
		return "", fmt.Errorf("%s links to %s, a heading on several pages: %s; rename one, so the link can say which it means",
			p.Source, dest, strings.Join(urls, ", "))
	case u.Path == "":
		return dest, nil
	}
	if target := s.pageFor(source); target != nil {
		return p.linkTo(target) + fragment, nil
	}
	return repo + "/blob/main/" + (&url.URL{Path: source, RawQuery: u.RawQuery, Fragment: frag}).String(), nil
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
