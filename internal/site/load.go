package site

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/orochi235/perch/v2/internal/files"
)

// Site is every page, loaded and split, before anything is rendered.
type Site struct {
	Root     string
	Sections []*Section
	pages    []*Page
	anchors  map[string][]target // "docs/schema.md#icon-assets" -> where that heading is
	images   []string            // repo paths of the images pages show
	icons    []files.File        // the artwork previews draw, dark variants included, as render read it
	perchBin string              // built once, for the usage text the commands page quotes
	perchDir string              // holds perchBin, until clean
}

// anchor is a place on a page a link can name.
type anchor struct {
	id   string // in the page's HTML
	name string // what a link calls it: id, less the number a repeated name is given
}

// target is where a link to an anchor goes.
type target struct {
	page *Page
	id   string
}

// Load reads every page named in the nav, splitting docs/schema.md into the
// pages that quote from it.
func Load(root string) (*Site, error) {
	s := &Site{Root: root, Sections: nav(), anchors: map[string][]target{}}
	if err := checkNav(s.Sections); err != nil {
		return nil, err
	}
	sources := map[string]*document{}

	for _, section := range s.Sections {
		for _, p := range section.Pages {
			p.Section = section.Title
			doc, ok := sources[p.Source]
			if !ok {
				body, err := os.ReadFile(filepath.Join(root, p.Source))
				if err != nil {
					return nil, err
				}
				doc = readDocument(body)
				sources[p.Source] = doc
			}
			if err := p.parseFrom(doc); err != nil {
				return nil, err
			}
			if err := checkSubs(p); err != nil {
				return nil, err
			}
			s.pages = append(s.pages, p)
		}
	}
	s.index()
	return s, s.checkSchemaIsPublished(sources["docs/schema.md"])
}

// index records where a link to each anchor goes. A name leads to the first
// anchor with it on each page; a numbered id, to the one that has it.
func (s *Site) index() {
	for _, p := range s.pages {
		for _, a := range p.anchors {
			key := p.Source + "#" + a.name
			if at := s.anchors[key]; len(at) == 0 || at[len(at)-1].page != p {
				s.anchors[key] = append(at, target{p, a.id})
			}
		}
	}
	for _, p := range s.pages {
		for _, a := range p.anchors {
			if a.id != a.name {
				s.anchors[p.Source+"#"+a.id] = []target{{p, a.id}}
			}
		}
	}
}

// checkNav fails the build when two entries share a URL, where the later page
// would be written over the earlier, or publish the same markdown, where a link
// to it could mean either.
func checkNav(sections []*Section) error {
	type part struct{ source, schema string }
	files, parts := map[string]*Page{}, map[part]*Page{}
	for _, section := range sections {
		for _, p := range section.Pages {
			file := path.Join("/", p.URL, "index.html")[1:]
			if first, ok := files[file]; ok {
				return fmt.Errorf("nav.go gives %q and %q one page, %s; change the URL of one", first.Title, p.Title, file)
			}
			files[file] = p
			from := part{p.Source, p.Schema}
			if first, ok := parts[from]; ok {
				return fmt.Errorf("nav.go lists %s twice, as %q and %q; drop one", p.publishes(), first.Title, p.Title)
			}
			parts[from] = p
		}
	}
	return nil
}

// publishes is the markdown p is made from, for an error to name.
func (p *Page) publishes() string {
	switch p.Schema {
	case "":
		return p.Source
	case introSection:
		return "the start of " + p.Source
	}
	return p.Source + "#" + p.Schema
}

// checkSubs fails the build when a sidebar entry names a heading its page does
// not have, since a link to a missing fragment still loads the page.
func checkSubs(p *Page) error {
	for _, sub := range p.Sub {
		if !slices.ContainsFunc(p.anchors, func(a anchor) bool { return a.id == sub.Anchor }) {
			return fmt.Errorf("nav.go lists %q under %s, but that page has no heading #%s", sub.Title, p.URL, sub.Anchor)
		}
	}
	return nil
}

// document is one source file, and the `##` sections it can be split at.
type document struct {
	text     []byte
	headings map[int]anchor     // each heading, by its offset
	refs     []parser.Reference // its link definitions, which every section may use
	sections []docSection
}

// docSection is where a section starts, at its own heading.
type docSection struct {
	slug  string
	start int // offset in the document
	line  int
}

// span is part of a document, and the line it starts on.
type span struct{ start, end, line int }

// readDocument finds the sections in the tree goldmark reads, so a line that
// only looks like a heading, in an example or a comment, starts none. It gives
// every heading the id GitHub does, reading the file whole: a repeated name is
// numbered on from the last.
func readDocument(src []byte) *document {
	ctx := parser.NewContext()
	tree := md.Parser().Parse(text.NewReader(src), parser.WithContext(ctx))
	doc := &document{text: src, refs: ctx.References(), headings: map[int]anchor{}}
	given := map[string]int{} // the last number each id was repeated with
	for h := range headings(tree) {
		name := slug(h, src)
		id := name
		for n, taken := given[id]; taken; _, taken = given[id] {
			n++
			given[name] = n
			id = fmt.Sprintf("%s-%d", name, n)
		}
		given[id] = 0
		doc.headings[h.Pos()] = anchor{id: id, name: name}
	}
	at, line := 0, 1
	for n := tree.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok || h.Level != 2 {
			continue
		}
		start := bytes.LastIndexByte(src[:h.Pos()], '\n') + 1
		line += bytes.Count(src[at:start], []byte("\n"))
		at = start
		doc.sections = append(doc.sections, docSection{slug: doc.headings[h.Pos()].name, start: start, line: line})
	}
	return doc
}

// section finds one section, or what comes before the first.
func (d *document) section(slug string) (span, bool) {
	start, line := 0, 1
	next := 0 // the section after the one wanted
	if slug != introSection {
		n := slices.IndexFunc(d.sections, func(s docSection) bool { return s.slug == slug })
		if n < 0 {
			return span{}, false
		}
		start, line, next = d.sections[n].start, d.sections[n].line, n+1
	}
	end := len(d.text)
	if next < len(d.sections) {
		end = d.sections[next].start
	}
	return span{start, end, line}, true
}

// parseFrom reads the part of doc that p publishes: all of it, or one section
// as a page of its own.
func (p *Page) parseFrom(doc *document) error {
	if p.Schema == "" {
		p.parse(doc, span{0, len(doc.text), 1})
		return nil
	}
	part, ok := doc.section(p.Schema)
	if !ok {
		return fmt.Errorf("%s has no section %q, which %s publishes", p.Source, p.Schema, p.URL)
	}
	p.parse(doc, part)
	if p.Schema != introSection {
		p.promote()
	}
	return nil
}

// checkSchemaIsPublished fails the build when schema.md grows a section the nav
// does not carry, or cannot tell from another: the alternative is reference
// that silently never appears.
func (s *Site) checkSchemaIsPublished(doc *document) error {
	if doc == nil {
		return nil
	}
	published := map[string]bool{}
	for _, p := range s.pages {
		if p.Schema != "" {
			published[p.Schema] = true
		}
	}
	lines := map[string]int{} // where each slug's section starts
	for _, section := range doc.sections {
		if first, ok := lines[section.slug]; ok {
			return fmt.Errorf("docs/schema.md has two sections %q, on lines %d and %d; rename one, so internal/site/nav.go can say which it means",
				section.slug, first, section.line)
		}
		lines[section.slug] = section.line
		if !published[section.slug] {
			return fmt.Errorf("docs/schema.md has a section %q that no page publishes; add it to internal/site/nav.go", section.slug)
		}
	}
	return nil
}

// slug is the id GitHub gives a heading before it numbers a repeated one, which
// is what a link written for a reader there names it by. nav.go names a
// schema.md section by it too.
func slug(h *ast.Heading, src []byte) string {
	var b strings.Builder
	for _, r := range strings.ToLower(headingText(h, src)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || unicode.In(r, unicode.L, unicode.M, unicode.Nd, unicode.Nl, unicode.Pc):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// headingText is what a heading says once drawn, with a space for a line break.
func headingText(h *ast.Heading, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(h, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Image:
			return ast.WalkSkipChildren, nil // its text is only an alternative
		case *ast.AutoLink:
			b.Write(n.Label(src))
		case *ast.Text:
			if value := n.Value(src); n.IsRaw() {
				b.Write(value)
			} else {
				b.WriteString(unescape(value))
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.ReplaceAll(b.String(), "\n", " ") // inside a code span
}
