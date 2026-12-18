package site

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Site is every page, loaded and split, before anything is rendered.
type Site struct {
	Root     string
	Sections []*Section
	pages    []*Page
	anchors  map[string]*Page // "docs/schema.md#icon-assets" -> the page holding it
	images   []string         // repo paths of the images pages show
	perchBin string           // built once, for the usage text the commands page quotes
	perchDir string           // holds perchBin, until clean
}

// Load reads every page named in the nav, splitting docs/schema.md into the
// pages that quote from it.
func Load(root string) (*Site, error) {
	s := &Site{Root: root, Sections: nav(), anchors: map[string]*Page{}}
	sources := map[string]string{}

	for _, section := range s.Sections {
		for _, p := range section.Pages {
			p.Section = section.Title
			src, ok := sources[p.Source]
			if !ok {
				body, err := os.ReadFile(filepath.Join(root, p.Source))
				if err != nil {
					return nil, err
				}
				src = string(body)
				sources[p.Source] = src
			}
			body, line, err := s.bodyFor(p, src)
			if err != nil {
				return nil, err
			}
			p.markdown, p.blocks = extractFences(body, line)
			p.anchors = headings(p.markdown)
			if err := checkSubs(p); err != nil {
				return nil, err
			}
			for _, a := range p.anchors {
				s.anchors[p.Source+"#"+a] = p
			}
			s.pages = append(s.pages, p)
		}
	}
	return s, s.checkSchemaIsPublished(sources["docs/schema.md"])
}

// checkSubs fails the build when a sidebar entry names a heading its page does
// not have, since a link to a missing fragment still loads the page.
func checkSubs(p *Page) error {
	for _, sub := range p.Sub {
		if !slices.Contains(p.anchors, sub.Anchor) {
			return fmt.Errorf("nav.go lists %q under %s, but that page has no heading #%s", sub.Title, p.URL, sub.Anchor)
		}
	}
	return nil
}

// bodyFor is the markdown a page publishes, and the line of its source that
// markdown starts on.
func (s *Site) bodyFor(p *Page, src string) (string, int, error) {
	if p.Schema == "" {
		return src, 1, nil
	}
	section, line, ok := schemaSection(src, p.Schema)
	if !ok {
		return "", 0, fmt.Errorf("%s has no section %q, which %s publishes", p.Source, p.Schema, p.URL)
	}
	return section, line, nil
}

// schemaSection returns one `##` section of schema.md as its own page, with its
// headings promoted so the page starts at a first-level heading, and the
// line of schema.md it starts on.
func schemaSection(src, slug string) (string, int, bool) {
	lines := strings.Split(src, "\n")
	starts := sectionStarts(lines)
	if slug == introSection {
		if len(starts) == 0 {
			return src, 1, true
		}
		return strings.Join(lines[:starts[0]], "\n"), 1, true
	}
	for n, start := range starts {
		if sectionSlug(lines[start]) != slug {
			continue
		}
		end := len(lines)
		if n+1 < len(starts) {
			end = starts[n+1]
		}
		return promote(lines[start:end]), start + 1, true
	}
	return "", 0, false
}

// sectionStarts is every line that opens a `##` section. A fenced line that
// looks like one is a comment in an example.
func sectionStarts(lines []string) []int {
	var out []int
	fenced := inFence(lines)
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") && !fenced[i] {
			out = append(out, i)
		}
	}
	return out
}

func sectionSlug(heading string) string { return anchor(strings.TrimPrefix(heading, "## ")) }

// promote lifts every heading by one level, since the section's own heading is
// now the page's title and nothing may skip a level under it.
func promote(lines []string) string {
	out := make([]string, len(lines))
	fenced := inFence(lines)
	for i, line := range lines {
		if strings.HasPrefix(line, "##") && !fenced[i] {
			out[i] = strings.TrimPrefix(line, "#")
			continue
		}
		out[i] = line
	}
	return strings.Join(out, "\n")
}

// inFence marks the lines that are a fenced block, its fences included.
func inFence(lines []string) []bool {
	out := make([]bool, len(lines))
	for i := 0; i < len(lines); i++ {
		f, ok := fenceAt(lines[i])
		if !ok {
			continue
		}
		end := f.end(lines, i)
		for ; i < len(lines) && i <= end; i++ {
			out[i] = true
		}
		i--
	}
	return out
}

// checkSchemaIsPublished fails the build when schema.md grows a section the nav
// does not carry: the alternative is reference that silently never appears.
func (s *Site) checkSchemaIsPublished(src string) error {
	if src == "" {
		return nil
	}
	published := map[string]bool{}
	for _, p := range s.pages {
		if p.Schema != "" {
			published[p.Schema] = true
		}
	}
	lines := strings.Split(src, "\n")
	for _, start := range sectionStarts(lines) {
		if slug := sectionSlug(lines[start]); !published[slug] {
			return fmt.Errorf("docs/schema.md has a section %q that no page publishes; add it to internal/site/nav.go", slug)
		}
	}
	return nil
}

var headingLine = regexp.MustCompile(`(?m)^#{1,4} +(.+)$`)

func headings(md string) []string {
	var out []string
	lines := strings.Split(md, "\n")
	fenced := inFence(lines)
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		if m := headingLine.FindStringSubmatch(line); m != nil {
			out = append(out, anchor(m[1]))
		}
	}
	return out
}

// anchor is goldmark's heading id for the same text, which is what a link
// written against GitHub's rendering also lands on.
func anchor(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}
