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
	"github.com/yuin/goldmark/util"

	"github.com/orochi235/perch/v2/internal/site/figure"
)

const repo = "https://github.com/orochi235/perch"

func (s *Site) renderMarkdown(p *Page) error {
	md := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(&links{site: s, page: p}, 100)),
		),
		goldmark.WithRendererOptions(gohtml.WithUnsafe()),
	)
	var out bytes.Buffer
	if err := md.Convert([]byte(p.markdown), &out); err != nil {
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

// links sends every relative link somewhere that exists on the site, and
// everything else to the file on GitHub. An image is published with the page.
type links struct {
	site *Site
	page *Page
}

func (t *links) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			n.Destination = []byte(t.site.rewrite(t.page, string(n.Destination)))
		case *ast.Image:
			n.Destination = []byte(t.site.publishImage(t.page, string(n.Destination)))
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
