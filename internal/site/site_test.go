package site

import (
	"context"
	"errors"
	"html"
	"image"
	"image/png"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/preview"
)

// root is the repo, since the site is built out of its docs/ rather than out of
// anything a test could invent.
const root = "../.."

// Building replaces the output directory whole, so -o docs would delete the
// markdown the site is made from.
func TestBuildRefusesToReplaceAnythingButASite(t *testing.T) {
	repo := t.TempDir()
	page := filepath.Join(repo, "docs", "guide", "overview.md")
	if err := os.MkdirAll(filepath.Dir(page), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, []byte("# Overview\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{repo, filepath.Join(repo, "docs"), filepath.Join(repo, "docs", "guide")} {
		if _, err := Build(t.Context(), repo, out); err == nil || !strings.Contains(err.Error(), "not a built site") {
			t.Errorf("Build into %s: err = %v, want it refused", out, err)
		}
	}
	if _, err := os.Stat(page); err != nil {
		t.Errorf("the source is gone: %v", err)
	}
}

// A server may be reading the last good site from out.
func TestAFailedLinkCheckLeavesTheLastSite(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "_site")
	front := filepath.Join(out, "index.html")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(front, []byte("good"), 0o644); err != nil {
		t.Fatal(err)
	}
	checkout := t.TempDir()
	s := pageOf("[gone](#gone)\n")
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.publish(t.Context(), checkout, output{out, out}); err == nil || !strings.Contains(err.Error(), "#gone") {
		t.Errorf("publish = %v, want the broken link named", err)
	}
	if body, err := os.ReadFile(front); err != nil || string(body) != "good" {
		t.Errorf("the last site's front page is %q, %v", body, err)
	}
	if left, _ := os.ReadDir(parent); len(left) != 1 {
		t.Errorf("the failed build is left beside out: %v", left)
	}
}

// linkedPreviews is a parent holding releases/current, a link to previews/today
// elsewhere in it, as a deploy leaves them.
func linkedPreviews(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"releases", "previews/today"} {
		if err := os.MkdirAll(filepath.Join(parent, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../previews/today", filepath.Join(parent, "releases", "current")); err != nil {
		t.Fatal(err)
	}
	return parent
}

func TestResolveOutputFindsTheDirectoryTheSystemWould(t *testing.T) {
	parent := linkedPreviews(t)
	t.Chdir(filepath.Join(parent, "releases", "current"))
	t.Setenv("PWD", filepath.Join(parent, "releases", "current")) // as a shell leaves it
	for said, want := range map[string]string{
		filepath.Join(parent, "releases") + "/current/../_site": "previews/_site",
		"../../releases/current":                                "releases/current", // the link is what is replaced
		".":                                                     "previews/today",
		"..":                                                    "previews",
		"../_site/":                                             "previews/_site",
		"new/deep/../_site":                                     "previews/today/new/_site",
	} {
		got, err := resolveOutput(said)
		if err != nil || got.dir != filepath.Join(parent, want) || got.said != said {
			t.Errorf("%s: resolved to %+v, %v; want %s", said, got, err, want)
		}
	}
}

// A build checks, replaces and serves one directory, the one the system finds
// at -o, whatever links the path goes through.
func TestTheOutputPathIsResolvedAsTheSystemDoes(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"here", "far/child"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "far/child"), filepath.Join(root, "here/link")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "here"))
	for out, want := range map[string]string{
		"_site":                    "here/_site",
		"_site/":                   "here/_site",
		"link/../preview":          "far/preview",
		root + "/here/link/../new": "far/new",
		"link/../no/such/preview":  "far/no/such/preview",
		"link":                     "here/link",
		"link/":                    "here/link",
		"link/.":                   "far/child",
		"link/..":                  "far",
		".":                        "here",
		"..":                       "",
	} {
		if got, err := resolveOutput(out); err != nil || got.dir != filepath.Join(root, want) {
			t.Errorf("resolveOutput(%q) = %q, %v; want %q", out, got.dir, err, filepath.Join(root, want))
		}
	}
}

func TestPublishReplacesOnlyTheDirectoryThatWasChecked(t *testing.T) {
	parent, checkout := linkedPreviews(t), t.TempDir()
	putSite(t, filepath.Join(parent, "releases", "_site"), "earlier")
	publishTo(t, checkout, filepath.Join(parent, "releases")+"/current/../_site")
	wantFile(t, filepath.Join(parent, "releases", "_site", "index.html"), "earlier")
	if _, err := os.Stat(filepath.Join(parent, "previews", "_site", marker)); err != nil {
		t.Errorf("the directory asked for has no site: %v", err)
	}
}

// Someone rebuilds from inside the last build.
func TestPublishReplacesTheDirectoryItRunsIn(t *testing.T) {
	for said, from := range map[string]string{".": "", "..": "guide"} {
		parent, checkout := t.TempDir(), t.TempDir()
		out := filepath.Join(parent, "_site")
		putSite(t, out, "old")
		putFile(t, filepath.Join(out, "guide", "index.html"), "old")
		t.Chdir(filepath.Join(out, from))
		publishTo(t, checkout, said)
		if body, err := os.ReadFile(filepath.Join(out, "index.html")); err != nil || string(body) == "old" {
			t.Errorf("-o %s: the front page is %q, %v", said, body, err)
		}
		if left, _ := os.ReadDir(parent); len(left) != 1 {
			t.Errorf("-o %s: the build left %v beside the site", said, left)
		}
	}
}

// publishTo puts a small site at the output said names.
func publishTo(t *testing.T, checkout, said string) {
	t.Helper()
	out, err := resolveOutput(said)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkReplaceable(out); err != nil {
		t.Fatal(err)
	}
	s := linkedSite()
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.publish(t.Context(), checkout, out); err != nil {
		t.Fatalf("-o %s: %v", said, err)
	}
}

func TestCheckReplaceableTakesAPreviousBuild(t *testing.T) {
	checkout, out := t.TempDir(), t.TempDir()
	s := pageOf("text\n")
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.write(checkout, out); err != nil {
		t.Fatal(err)
	}
	if err := checkReplaceable(output{out, out}); err != nil {
		t.Errorf("a built site: %v", err)
	}
}

// A site written by hand has the names any site has.
func TestCheckReplaceableRefusesAHandWrittenSite(t *testing.T) {
	out := t.TempDir()
	for _, name := range []string{"index.html", "site.css"} {
		if err := os.WriteFile(filepath.Join(out, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkReplaceable(output{out, out}); err == nil || !strings.Contains(err.Error(), "not a built site") {
		t.Errorf("checkReplaceable = %v, want it refused", err)
	}

	// A build restored into a folder named for its marker marks that folder alone.
	putSite(t, filepath.Join(out, marker), "restored")
	if err := checkReplaceable(output{out, out}); err == nil || !strings.Contains(err.Error(), "not a built site") {
		t.Errorf("with a directory named %s, checkReplaceable = %v, want it refused", marker, err)
	}
}

func TestAFileIsOneBlockWithTheStatesBelowIt(t *testing.T) {
	p := pageOf("text\n\n```yaml\napp: {}\n```\n\n```state healthy\nw: true\n```\n\n```state broken\nw: false\n```\n\nmore\n").pages[0]
	if len(p.blocks) != 1 {
		t.Fatalf("got %d blocks, want the file and its states as one", len(p.blocks))
	}
	if got := p.blocks[0].text; got != "app: {}\n" {
		t.Errorf("file is %q", got)
	}
	if states := p.blocks[0].states; len(states) != 2 || states[1].name != "broken" || states[1].body != "w: false\n" {
		t.Errorf("states are %+v", states)
	}
}

// Command output ends in a newline, and a block scalar is how a page writes one.
func TestAStateKeepsTheEndOfItsLastLine(t *testing.T) {
	p := pageOf("```yaml\n" + exampleApp + "watch: {w: {run: [w]}}\n```\n\n```state up\nw:\n  out: |\n    ready\n```\n").pages[0]
	b := p.blocks[0]
	sp, err := buildable(t.TempDir(), b.text)
	if err != nil {
		t.Fatal(err)
	}
	state, err := preview.ParseState("up", []byte(b.states[0].body), sp)
	if err != nil {
		t.Fatal(err)
	}
	if got := state.Watches["w"].Out; got == nil || *got != "ready\n" {
		t.Errorf("the watch reads %+v, want ready and its newline", state.Watches["w"])
	}
}

func TestAFileWithNoStatesBelowItHasNone(t *testing.T) {
	blocks := pageOf("```yaml\napp: {}\n```\n\ntext\n\n```state up\n```\n").pages[0].blocks
	if len(blocks) != 2 || len(blocks[0].states) != 0 {
		t.Fatalf("blocks are %+v", blocks)
	}
}

func TestATemplateIsShownAsCode(t *testing.T) {
	blocks := pageOf("```yaml template\nparams: {}\n```\n").pages[0].blocks
	if len(blocks) != 1 || blocks[0].kind != codeBlock || blocks[0].lang != "yaml" || blocks[0].text != "params: {}\n" {
		t.Fatalf("blocks are %+v, want one yaml code block and no preview", blocks)
	}
}

func TestOnlyAStateFenceIsAState(t *testing.T) {
	blocks := pageOf("```yaml\napp: {}\n```\n\n```statement\nselect 1\n```\n").pages[0].blocks
	if len(blocks) != 2 || len(blocks[0].states) != 0 || blocks[1].lang != "statement" || blocks[1].text != "select 1\n" {
		t.Fatalf("blocks are %+v, want the statement fence left as its own code", blocks)
	}
}

// A guide showing how to write a fence wraps it in a longer one, or in the
// other mark.
func TestAShorterFenceStaysInsideALongerOne(t *testing.T) {
	inner := "```yaml\napp: {}\n```\n\n```state up\n```"
	for _, mark := range []string{"````", "~~~"} {
		s := pageOf(mark + "markdown\n" + inner + "\n" + mark + "\n\nafter\n")
		if blocks := s.pages[0].blocks; len(blocks) != 1 || blocks[0].lang != "markdown" || blocks[0].text != inner+"\n" {
			t.Errorf("%s: blocks are %+v, want the sample whole", mark, blocks)
		}
		if html := rendered(t, s); !strings.Contains(html, "<p>after</p>") {
			t.Errorf("%s: the prose below is gone:\n%s", mark, html)
		}
	}
}

func TestAFenceStaysInItsListItem(t *testing.T) {
	for name, md := range map[string]string{
		"a bullet": "- item\n\n  ```sh\n  if x; then\n    y\n  ```\n",
		"a wide marker, whose content sits past three spaces": "10.  item\n\n     ```sh\n     if x; then\n       y\n     ```\n",
	} {
		s := pageOf(md)
		if blocks := s.pages[0].blocks; len(blocks) != 1 || blocks[0].text != "if x; then\n  y\n" {
			t.Errorf("%s: blocks are %+v", name, blocks)
		}
		if html := rendered(t, s); !strings.Contains(html, "</code></pre>\n</li>") {
			t.Errorf("%s: page is:\n%s", name, html)
		}
	}
}

// A block's HTML goes where its fence is, whatever else on the page reads like
// a mark for one.
func TestEachBlockIsDrawnInItsOwnPlace(t *testing.T) {
	html := rendered(t, pageOf("<!--perch-block-1-->\n\n```sh\n<table>\n```\n\nbetween\n\n```sh\nsecond\n```\n"))
	first, between, second := strings.Index(html, "&lt;table&gt;"), strings.Index(html, "between"), strings.Index(html, "second")
	if first < 0 || between < first || second < between || !strings.HasPrefix(html, "<!--perch-block-1-->") {
		t.Errorf("page is:\n%s", html)
	}
}

func TestTitleSetsABackquotedSpanAsCode(t *testing.T) {
	if got := string(titleHTML("`menu` & <more>")); got != "<code>menu</code> &amp; &lt;more&gt;" {
		t.Errorf("titleHTML is %q", got)
	}
	if got := plainTitle("`menubar.yaml`"); got != "menubar.yaml" {
		t.Errorf("plainTitle is %q", got)
	}
}

// A heading set as code still has to be the section its slug names.
func TestCheckSubsRefusesAHeadingThePageLacks(t *testing.T) {
	p := &Page{URL: "menubar/builtins/", anchors: []anchor{{id: "builtins"}, {id: "launchagents"}}, Sub: []Sub{{Title: "LaunchAgents", Anchor: "launchagents"}}}
	if err := checkSubs(p); err != nil {
		t.Errorf("a heading the page has: %v", err)
	}
	p.Sub[0].Anchor = "launch-agents"
	if err := checkSubs(p); err == nil {
		t.Error("a heading the page lacks was accepted")
	}
}

// sectionPage is the page a schema.md holding src publishes for slug.
func sectionPage(t *testing.T, src, slug string) *Site {
	t.Helper()
	p := &Page{Title: "Page", Source: "docs/schema.md", Schema: slug}
	if err := p.parseFrom(readDocument([]byte(src))); err != nil {
		t.Fatal(err)
	}
	return &Site{pages: []*Page{p}, anchors: map[string][]target{}}
}

func TestASectionIsFoundByACodeHeading(t *testing.T) {
	sectionPage(t, "# x\n\n## `watch`\n\nbody\n", "watch")
}

func TestASectionIsItsOwnPageWithHeadingsPromoted(t *testing.T) {
	src := "# menubar.yaml\n\nintro\n\n## watch\n\nbody\n\n### shape\n\ndeeper\n\nstatus\n------\n\nother\n"
	if part, _ := readDocument([]byte(src)).section("watch"); part.line != 5 {
		t.Errorf("the section starts on line %d, want 5, where schema.md has it", part.line)
	}
	html := rendered(t, sectionPage(t, src, "watch"))
	if !strings.HasPrefix(html, `<h1 id="watch">`) {
		t.Errorf("the section does not start at its own heading:\n%s", html)
	}
	if !strings.Contains(html, `<h2 id="shape">`) || strings.Contains(html, "status") {
		t.Errorf("section is:\n%s", html)
	}
	if html := rendered(t, sectionPage(t, src, "status")); !strings.HasPrefix(html, `<h1 id="status">`) {
		t.Errorf("the underlined section is:\n%s", html)
	}
	if html := rendered(t, sectionPage(t, src, introSection)); !strings.HasPrefix(html, `<h1 id="menubaryaml">`) || strings.Contains(html, "watch") {
		t.Errorf("intro is:\n%s", html)
	}
}

// Neither starts a section or a fence, so neither hides what follows it.
func TestAnExampleOrACommentHidesNoSection(t *testing.T) {
	for name, filler := range map[string]string{
		"an example": "```sh\n## Not a section\n```\n",
		"a comment":  "<!--\n```sh\n## Not a section\n-->\n",
	} {
		src := "intro\n\n" + filler + "\nstill intro\n\n## watch\n\n" + filler + "\nafter\n\n## status\n"
		var slugs []string
		for _, section := range readDocument([]byte(src)).sections {
			slugs = append(slugs, section.slug)
		}
		if got := strings.Join(slugs, " "); got != "watch status" {
			t.Errorf("%s: sections are %q", name, got)
			continue
		}
		if html := rendered(t, sectionPage(t, src, "watch")); !strings.Contains(html, "## Not a section") || !strings.Contains(html, "<p>after</p>") {
			t.Errorf("%s: section is:\n%s", name, html)
		}
	}
}

// A page names its section by slug, so a second one would never be published.
func TestEverySchemaSectionIsPublishedOnce(t *testing.T) {
	s := &Site{pages: []*Page{{Schema: introSection}, {Schema: "icons"}}}
	for src, want := range map[string]string{
		"intro\n\n## Icons\n\n### Icons\n":         "",
		"intro\n\n## Icons\n\n## Other\n":          `section "other" that no page publishes`,
		"intro\n\n## Icons\n\nold\n\n## `icons`\n": `two sections "icons", on lines 3 and 7`,
	} {
		err := s.checkSchemaIsPublished(readDocument([]byte(src)))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%q: err = %v, want %q", src, err, want)
		}
	}
}

// The later of two entries with one URL would be written over the earlier.
func TestNavEntriesShareNeitherAPageNorItsMarkdown(t *testing.T) {
	app := &Page{Title: "app", URL: "menubar/app/", Source: "docs/schema.md", Schema: "app"}
	for name, c := range map[string]struct {
		page *Page
		want string
	}{
		"another section":           {&Page{Title: "new", URL: "menubar/new/", Source: "docs/schema.md", Schema: "new"}, ""},
		"another file":              {&Page{Title: "new", URL: "new/", Source: "docs/new.md"}, ""},
		"one URL":                   {&Page{Title: "new", URL: "menubar/app/", Source: "docs/schema.md", Schema: "new"}, `"app" and "new" one page, menubar/app/index.html`},
		"one URL, written two ways": {&Page{Title: "new", URL: "menubar/app", Source: "docs/new.md"}, `"app" and "new" one page, menubar/app/index.html`},
		"one section":               {&Page{Title: "new", URL: "menubar/new/", Source: "docs/schema.md", Schema: "app"}, `docs/schema.md#app twice, as "app" and "new"`},
	} {
		err := checkNav([]*Section{{Pages: []*Page{app}}, {Pages: []*Page{c.page}}})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: checkNav = %v, want %q", name, err, c.want)
		}
	}
	guide := func(url string) *Page { return &Page{Title: "g" + url, URL: url, Source: "docs/guide/g.md"} }
	if err := checkNav([]*Section{{Pages: []*Page{guide("a/"), guide("b/")}}}); err == nil || !strings.Contains(err.Error(), "docs/guide/g.md twice") {
		t.Errorf("a file listed twice: checkNav = %v, want it refused", err)
	}
}

func TestASectionUsesALinkDefinedInAnother(t *testing.T) {
	src := "## watch\n\nSee [the site][home].\n\n## status\n\n[home]: https://example.com\n"
	if html := rendered(t, sectionPage(t, src, "watch")); !strings.Contains(html, `<a href="https://example.com">the site</a>`) {
		t.Errorf("section is:\n%s", html)
	}
}

// A link written for a reader of schema.md has to land on whichever page the
// section it names ended up on.
func TestLinksFollowASectionToItsPage(t *testing.T) {
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	from := s.pageFor("docs/schema.md")
	if from == nil {
		t.Fatal("schema.md publishes no page")
	}
	for link, want := range map[string]string{
		"#icon-assets": "../menubar/icons/#icon-assets",
		// Files the site does not publish are read on GitHub.
		"superpowers/specs/2026-09-05-perch-design.md": repo + "/blob/main/docs/superpowers/specs/2026-09-05-perch-design.md",
		"../README.md?plain=1#install":                 repo + "/blob/main/README.md?plain=1#install",
	} {
		if got, err := s.rewrite(from, link); err != nil || got != want {
			t.Errorf("%s resolves to %q, %v, want %q", link, got, err, want)
		}
	}
}

func TestAMovedLinkKeepsItsQueryAndFragment(t *testing.T) {
	guide := &Page{URL: "guide/", Source: "docs/guide.md"}
	install := &Page{URL: "guide/install/", Source: "docs/install.md"}
	checkout := t.TempDir()
	putFile(t, filepath.Join(checkout, "docs", "notes old.md"), "")
	s := &Site{Root: checkout, pages: []*Page{guide, install}, anchors: map[string][]target{
		"docs/guide.md#usage":     {{guide, "usage"}},
		"docs/install.md#signing": {{install, "signing"}},
	}}
	for link, want := range map[string]string{
		"?from=a#usage":                   "?from=a#usage",
		"guide.md?from=a#usage":           "?from=a#usage",
		"install.md?from=a&b=%20#signing": "../guide/install/?from=a&b=%20#signing",
		"install.md?from=a":               "../guide/install/?from=a",
		"notes%20old.md?plain=1#L3":       repo + "/blob/main/docs/notes%20old.md?plain=1#L3",
	} {
		if got, err := s.rewrite(guide, link); err != nil || got != want {
			t.Errorf("%s resolves to %q, %v, want %q", link, got, err, want)
		}
	}
	if got, want := s.publishImage(guide, "art/a%20b.svg?v=2#menu"), "../docs/art/a%20b.svg?v=2#menu"; got != want {
		t.Errorf("the image is at %q, want %q", got, want)
	}
	if len(s.images) != 1 || s.images[0] != "docs/art/a b.svg" {
		t.Errorf("published images are %q", s.images)
	}
}

// GitHub answers a link to nothing with a 404, which no later check sees.
func TestALinkToARepoFileNeedsTheFile(t *testing.T) {
	checkout := filepath.Join(t.TempDir(), "perch")
	putFile(t, filepath.Join(checkout, "shipped", "service.yaml"), "")
	putFile(t, filepath.Join(checkout, "..", "outside.md"), "")
	guide := &Page{URL: "guide/", Source: "docs/guide.md"}
	s := &Site{Root: checkout, pages: []*Page{guide}}
	for link, missing := range map[string]string{
		"../shipped/service.yaml": "",
		"../shipped/":             "",
		"..":                      "",
		"../shipped/servcie.yaml": "shipped/servcie.yaml",
		"../shipped/Service.yaml": "shipped/Service.yaml",
		"../Shipped/service.yaml": "Shipped/service.yaml",
		"../../outside.md":        "../outside.md",
	} {
		_, err := s.rewrite(guide, link)
		if missing == "" && err != nil || missing != "" && (err == nil || !strings.Contains(err.Error(), "docs/guide.md links to "+link+", but the repo has no "+missing)) {
			t.Errorf("%s: err = %v, want missing: %q", link, err, missing)
		}
	}
}

// Two sections of schema.md may each have a heading of the same name.
func TestALinkPrefersItsOwnPagesHeading(t *testing.T) {
	watch := &Page{URL: "menubar/watch/", Source: "docs/schema.md"}
	menu := &Page{URL: "menubar/menu/", Source: "docs/schema.md"}
	guide := &Page{URL: "guide/", Source: "docs/guide.md"}
	s := &Site{pages: []*Page{watch, menu, guide}, anchors: map[string][]target{"docs/schema.md#usage": {{watch, "usage"}, {menu, "usage-1"}}}}
	for _, link := range []string{"#usage", "schema.md#usage"} {
		if got, err := s.rewrite(watch, link); err != nil || got != "#usage" {
			t.Errorf("%s from watch resolves to %q, %v, want its own heading", link, got, err)
		}
	}
	_, err := s.rewrite(guide, "schema.md#usage")
	if err == nil || !strings.Contains(err.Error(), "menubar/watch/, menubar/menu/") {
		t.Errorf("a link to either heading: err = %v, want both pages named", err)
	}
}

// A fragment copied from GitHub has to work here, so the ids are GitHub's.
func TestAnchorsAreTheIdsThePageIsGiven(t *testing.T) {
	s := pageOf("Set below\n=========\n\n## a_b\n\n## Café *setup*!\n\n## See [the site](https://example.com) \\& `x_y`\n\nIn a\nrow\n---\n\n## Same\n\n## Same\n\n## Same-1\n\n```sh\n# not one\n```\n")
	if err := s.render(t.Context(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	p := s.pages[0]
	var ids []string
	for _, a := range p.anchors {
		ids = append(ids, a.id)
		if !strings.Contains(p.html, `id="`+a.id+`"`) {
			t.Errorf("no id %q in:\n%s", a.id, p.html)
		}
	}
	if got := strings.Join(ids, " "); got != "set-below a_b café-setup see-the-site--x_y in-a-row same same-1 same-1-1" {
		t.Errorf("anchors are %q", got)
	}
}

// GitHub numbers a name that repeats across the whole file, however the site
// splits it.
func TestARepeatedHeadingKeepsItsNumberOnItsOwnPage(t *testing.T) {
	doc := readDocument([]byte("## app\n\n### Usage\n\n## watch\n\n### Usage\n\n### Usage\n"))
	app := &Page{URL: "app/", Source: "docs/schema.md", Schema: "app"}
	watch := &Page{URL: "watch/", Source: "docs/schema.md", Schema: "watch"}
	guide := &Page{URL: "guide/", Source: "docs/guide.md"}
	for _, p := range []*Page{app, watch} {
		if err := p.parseFrom(doc); err != nil {
			t.Fatal(err)
		}
	}
	s := &Site{pages: []*Page{app, watch, guide}, anchors: map[string][]target{}}
	s.index()
	for _, c := range []struct {
		from *Page
		link string
		want string
	}{
		{guide, "schema.md#usage-1", "../watch/#usage-1"},
		{guide, "schema.md#usage-2", "../watch/#usage-2"},
		{app, "#usage-1", "../watch/#usage-1"},
		{app, "#usage", "#usage"},
		{app, "#usage-1:~:text=a%20b", "../watch/#usage-1:~:text=a%20b"},
		{watch, "#usage", "#usage-1"},
	} {
		if got, err := s.rewrite(c.from, c.link); err != nil || got != c.want {
			t.Errorf("%s from %s resolves to %q, %v, want %q", c.link, c.from.URL, got, err, c.want)
		}
	}
	if _, err := s.rewrite(guide, "schema.md#usage"); err == nil || !strings.Contains(err.Error(), "app/, watch/") {
		t.Errorf("a name on two pages: err = %v, want both named", err)
	}
}

func TestCheckLinksReadsALinkAsAURL(t *testing.T) {
	out := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(out, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("site.css", "")
	write("a b.png", "")
	write("index.html", `<a href="site.css?v=2&amp;w=1#top"><img src="a%20b.png"><a href="tel:5551234"><a href="?q=1">`)
	if err := checkLinks(out); err != nil {
		t.Error(err)
	}
	write("index.html", `<a href="gone.css?v=2">`)
	if err := checkLinks(out); err == nil || !strings.Contains(err.Error(), "gone.css?v=2") {
		t.Errorf("checkLinks = %v, want gone.css?v=2 named", err)
	}
}

func TestCheckLinksFollowsALinkToItsHeading(t *testing.T) {
	out := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("guide/index.html", `<h1 id="signing">Signing</h1><a href="../#here">`)
	write("index.html", `<h1 id="here">Here</h1><a href="#here"><a href="#top"><a href="guide/#signing">`)
	if err := checkLinks(out); err != nil {
		t.Error(err)
	}
	for _, link := range []string{"#gone", "guide/#gone"} {
		write("index.html", `<h1 id="here">Here</h1><a href="`+link+`">`)
		if err := checkLinks(out); err == nil || !strings.Contains(err.Error(), "index.html → "+link) {
			t.Errorf("checkLinks = %v, want %s named", err, link)
		}
	}
}

// A page's raw HTML reaches the reader as written, so the check reads it as a
// browser does.
func TestCheckLinksReadsAttributesAsABrowserDoes(t *testing.T) {
	for name, c := range map[string]struct{ page, broken string }{
		"single quotes":            {`<a href='gone.html'>`, "gone.html"},
		"no quotes":                {`<a href=gone.html>`, "gone.html"},
		"capitals":                 {`<A HREF="gone.html">`, "gone.html"},
		"a dark variant":           {`<picture><source srcset="gone~dark.png"></picture>`, "gone~dark.png"},
		"the last of several":      {`<img srcset="a.png 1x, gone.png 2x">`, "gone.png"},
		"a video's poster":         {`<video src="a.png" poster="gone.png"></video>`, "gone.png"},
		"an id in single quotes":   {`<h1 id='here'><a href="#here">`, ""},
		"an escaped id":            {`<h1 id="a&amp;b"><a href="#a%26b">`, ""},
		"a named anchor":           {`<a name="here"></a><a href="#here">`, ""},
		"another element's name":   {`<input name="here"><a href="#here">`, "#here"},
		"the top, in capitals":     {`<a href="#TOP">`, ""},
		"text under a heading":     {`<h1 id="here"><a href="#here:~:text=a%20b,c"><a href="#:~:text=d">`, ""},
		"text under no heading":    {`<a href="#here:~:text=a">`, "#here:~:text=a"},
		"an id in a template":      {`<template><p id="here"></template><a href="#here">`, "#here"},
		"an id after a template":   {`<template><template></template></template><p id="here"><a href="#here">`, ""},
		"a link in a template":     {`<template><a href="gone.html"></template>`, ""},
		"an id that is data":       {`<h1 data-id="here"><a href="#here">`, "#here"},
		"a data attribute":         {`<img data-src="gone.png">`, ""},
		"a comment":                {`<!-- <a href="gone.html"> -->`, ""},
		"text":                     {`<p>href="gone.html"</p>`, ""},
		"another attribute's text": {`<p title='see href="gone.html"'>`, ""},
	} {
		out := t.TempDir()
		putFile(t, filepath.Join(out, "a.png"), "")
		putFile(t, filepath.Join(out, "index.html"), c.page)
		err := checkLinks(out)
		if c.broken == "" && err != nil || c.broken != "" && (err == nil || !strings.Contains(err.Error(), "index.html → "+c.broken)) {
			t.Errorf("%s: checkLinks = %v, want broken: %q", name, err, c.broken)
		}
	}
}

// Which file a link names is the server's to say, from what is published.
func TestCheckLinksFindsWhatAServerWould(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "_site")
	putFile(t, filepath.Join(parent, "README.md"), "")
	putFile(t, filepath.Join(out, "docs", "art"), "")
	putFile(t, filepath.Join(out, "docs", "v1.2", "index.html"), "")
	putFile(t, filepath.Join(out, "guide", "install", "index.html"), "")
	putFile(t, filepath.Join(out, "samples", "index.html", "example.png"), "")
	front, app := filepath.Join(out, "index.html"), filepath.Join(out, "menubar", "app", "index.html")
	for _, c := range []struct{ page, link, why string }{
		{front, "docs/art", ""},
		{front, "docs/v1.2", ""},
		{front, "docs/v1.2/", ""},
		{front, "guide/install", ""},
		{app, "../../guide/install/", ""},
		{app, "../..", ""},
		{front, "docs/art/", "no such file"},
		{front, "docs/", "no such file"},
		{front, "samples/", "no such file"},
		{front, "docs/Art", "no such file"},
		{front, "../README.md", "outside the site"},
		{front, "../_site/docs/art", "outside the site"},
		{app, "../../../README.md", "outside the site"},
		{front, "/guide/install/", "write it relative to the page"},
		{app, "/guide/install/", "write it relative to the page"},
	} {
		putFile(t, front, "")
		putFile(t, app, "")
		putFile(t, c.page, `<a href="`+c.link+`">`)
		err := checkLinks(out)
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), "→ "+c.link+" ("+c.why+")")) {
			t.Errorf("%s: checkLinks = %v, want %q", c.link, err, c.why)
		}
	}
}

// Neither is a path from the page's own directory, on GitHub or on the site.
func TestARootRelativeLinkIsLeftForTheLinkCheck(t *testing.T) {
	html := rendered(t, pageOf("[install](/guide/install/) ![bar](/docs/art/bar.png)\n"))
	for _, want := range []string{`href="/guide/install/"`, `src="/docs/art/bar.png"`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in %s", want, html)
		}
	}
}

func TestAnImageIsPublishedWithThePageShowingIt(t *testing.T) {
	checkout, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(checkout, "docs", "art"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "docs", "art", "bar.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := pageOf("![the bar](../art/bar.png)\n")
	s.pages[0].URL = "guide/page/"
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.write(checkout, out); err != nil {
		t.Fatal(err)
	}
	// The layout links to pages this one-page site lacks, so only the image.
	if want := `src="../../docs/art/bar.png"`; !strings.Contains(s.pages[0].html, want) {
		t.Errorf("page is %s, want %s", s.pages[0].html, want)
	}
	if body, err := os.ReadFile(filepath.Join(out, "docs", "art", "bar.png")); err != nil || string(body) != "png" {
		t.Errorf("published image is %q, %v", body, err)
	}
}

// Markdown's escapes are no part of the file's name or the URL they spell.
func TestADestinationIsReadAsMarkdownSpellsIt(t *testing.T) {
	for md, want := range map[string]struct{ attr, image string }{
		"![](art/before&amp;after.png)":            {`src="../docs/guide/art/before&amp;after.png"`, "docs/guide/art/before&after.png"},
		"![](health&#32;chart.png)":                {`src="../docs/guide/health%20chart.png"`, "docs/guide/health chart.png"},
		`![](a\_b\(1\).png)`:                       {`src="../docs/guide/a_b%281%29.png"`, "docs/guide/a_b(1).png"},
		"![](a&amp;lt;b.png)":                      {`src="../docs/guide/a&amp;lt;b.png"`, "docs/guide/a&lt;b.png"},
		`[x](other.md?a=1&amp;b=\(2\)#to)`:         {`href="../other/?a=1&amp;b=(2)#to"`, ""},
		"[x](https://example.com/?a=1&amp;lt;=2)":  {`href="https://example.com/?a=1&amp;lt;=2"`, ""},
		`[x](https://example.com/a\\b\_c?d&copy;)`: {`href="https://example.com/a%5Cb_c?d%C2%A9"`, ""},
	} {
		s := pageOf(md + "\n")
		s.pages[0].URL = "page/"
		other := pageOf("").pages[0]
		other.URL, other.Source = "other/", "docs/guide/other.md"
		s.pages = append(s.pages, other)
		if html := rendered(t, s); !strings.Contains(html, want.attr) {
			t.Errorf("%s: no %s in %s", md, want.attr, html)
		}
		if got := strings.Join(s.images, " "); got != want.image {
			t.Errorf("%s: published images are %q, want %q", md, got, want.image)
		}
	}
}

// Markdown takes HTML as it is written, so its URLs need what markdown's get.
func TestRawHTMLIsRewrittenAsMarkdownIs(t *testing.T) {
	for md, want := range map[string]struct{ html, images string }{
		`<img  src="art/menu.png" width=320 alt='Menu'>`:                        {`<img  src="../docs/guide/art/menu.png" width=320 alt='Menu'>`, "docs/guide/art/menu.png"},
		`a <IMG SRC=art/a&amp;b.png title="x > y"> b`:                           {`a <IMG SRC="../docs/guide/art/a&amp;b.png" title="x > y"> b`, "docs/guide/art/a&b.png"},
		`<img srcset="a.png 1x, b,c.png 2x,d.png" alt>`:                         {`<img srcset="../docs/guide/a.png 1x, ../docs/guide/b,c.png 2x,../docs/guide/d.png" alt>`, "docs/guide/a.png docs/guide/b,c.png docs/guide/d.png"},
		"<video src='v.mp4'\n poster = p.png>\n</video>":                        {"<video src=\"../docs/guide/v.mp4\"\nposter = \"../docs/guide/p.png\">\n</video>", "docs/guide/v.mp4 docs/guide/p.png"},
		"- <div><a href=\"other.md#to\">x</a>\n  <a href=\"#here\">y</a></div>": {"<div><a href=\"../other/#to\">x</a>\n<a href=\"#here\">y</a></div>", ""},
		`<a href="https://example.com/?a=1&copy=2">x</a>`:                       {`<a href="https://example.com/?a=1&copy=2">x</a>`, ""},
		"<template>\n\n<img src=\"a.png\">\n\n</template>":                      {`<img src="a.png">`, ""},
		"<img src alt=x>":              {"<img src alt=x>", ""},
		"<!-- <img src=\"a.png\"> -->": {`<!-- <img src="a.png"> -->`, ""},
	} {
		s := pageOf(md + "\n")
		s.pages[0].URL = "page/"
		other := pageOf("").pages[0]
		other.URL, other.Source = "other/", "docs/guide/other.md"
		s.pages = append(s.pages, other)
		if html := rendered(t, s); !strings.Contains(html, want.html) {
			t.Errorf("%s: no %s in %s", md, want.html, html)
		}
		if got := strings.Join(s.images, " "); got != want.images {
			t.Errorf("%s: published files are %q, want %q", md, got, want.images)
		}
	}
}

func TestRawHTMLFollowsASectionToItsPage(t *testing.T) {
	doc := readDocument([]byte("## app\n\n<a href=\"#shape\">Shape</a> and [an example](#watch-example)\n\n" +
		"## watch\n\n### Shape\n\nSee <span id=\"watch-example\">this</span>.\n"))
	app := &Page{URL: "app/", Source: "docs/schema.md", Schema: "app"}
	watch := &Page{URL: "watch/", Source: "docs/schema.md", Schema: "watch"}
	s := &Site{pages: []*Page{app, watch}, anchors: map[string][]target{}}
	for _, p := range s.pages {
		if err := p.parseFrom(doc); err != nil {
			t.Fatal(err)
		}
	}
	s.index()
	html := rendered(t, s)
	for _, want := range []string{`<a href="../watch/#shape">Shape</a>`, `<a href="../watch/#watch-example">an example</a>`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in %s", want, html)
		}
	}
}

func TestHelpFailsOnACommandPerchDoesNotHave(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	s := &Site{}
	if text, err := s.help(t.Context(), root, "build"); err != nil || !strings.Contains(text, "project directory") {
		t.Errorf("help build = %q, %v", text, err)
	}
	if text, err := s.help(t.Context(), root, "buidl"); err == nil {
		t.Errorf("help buidl was published as %q", text)
	}
	t.Chdir(t.TempDir())
	if text, err := s.help(t.Context(), root, "schema -o"); err == nil {
		t.Errorf("help schema -o was published as %q", text)
	}
	if left, _ := os.ReadDir("."); len(left) > 0 {
		t.Errorf("help schema -o ran the command, which wrote %v", left)
	}
	s.clean()
	if left, _ := filepath.Glob(filepath.Join(temp, "perch-site-*")); len(left) > 0 {
		t.Errorf("the perch built for its usage text is left at %v", left)
	}
}

// Building replaces out whole, so one naming a checkout would delete it.
func TestBuildRefusesToReplaceADirectoryItDidNotBuild(t *testing.T) {
	out := t.TempDir()
	if err := checkReplaceable(output{out, out}); err != nil {
		t.Errorf("an empty directory: %v", err)
	}
	if err := checkReplaceable(output{dir: filepath.Join(out, "absent")}); err != nil {
		t.Errorf("an absent directory: %v", err)
	}
	source := filepath.Join(out, "go.mod")
	if err := os.WriteFile(source, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(t.Context(), root, out); err == nil {
		t.Error("built over a directory holding source")
	}
	if _, err := os.Stat(source); err != nil {
		t.Errorf("the source is gone: %v", err)
	}
}

// pageOf is a site of one page, for what a build makes of its markdown.
func pageOf(markdown string) *Site {
	p := &Page{Title: "Page", Source: "docs/guide/page.md"}
	doc := readDocument([]byte(markdown))
	p.parse(doc, span{0, len(doc.text), 1})
	return &Site{pages: []*Page{p}, anchors: map[string][]target{}}
}

// rendered is the one page of s, drawn.
func rendered(t *testing.T, s *Site) string {
	t.Helper()
	if err := s.render(t.Context(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return s.pages[0].html
}

const exampleApp = "app: {name: a, id: dev.a, icon: circle, interval: 5s}\n"

// A reader copies an example whether or not the page draws it.
func TestRenderRefusesAnExamplePerchWouldNotBuild(t *testing.T) {
	for name, md := range map[string]string{
		"a misspelled key":       "```yaml\n" + exampleApp + "menu: [{txet: Hello}]\n```\n",
		"an unknown watch named": "```yaml\n" + exampleApp + "menu: [{text: \"{{nope.out}}\"}]\n```\n",
		"an empty file":          "```yaml\n```\n",
		"an empty file, drawn":   "```yaml\n```\n\n```state up\n```\n",
	} {
		err := pageOf(md).render(t.Context(), t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "docs/guide/page.md:2") {
			t.Errorf("%s: render = %v, want the example refused where it is", name, err)
		}
	}
	if err := pageOf("```yaml\n"+exampleApp+"menu: [{text: Hello}]\n```\n").render(t.Context(), t.TempDir()); err != nil {
		t.Errorf("a good example: %v", err)
	}
}

// Its last value ends with a line, which a copy without one would change.
func TestAnExampleIsShownWithItsLastLinesEnd(t *testing.T) {
	md := "```yaml\n" + exampleApp + "menu:\n  - text: Hello\n    run:\n      - echo\n      - |\n        ready\n```\n"
	page := rendered(t, pageOf(md))
	code := regexp.MustCompile(`(?s)<pre>.*</pre>`).FindString(page)
	shown := html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(code, ""))
	if want := exampleApp + "menu:\n  - text: Hello\n    run:\n      - echo\n      - |\n        ready\n"; shown != want {
		t.Errorf("the page shows %q, want %q", shown, want)
	}
	if !strings.HasSuffix(code, "\n</code></pre>") {
		t.Errorf("the last line ends inside a span: %s", code)
	}
}

func TestRenderReportsAStateAtItsOwnLine(t *testing.T) {
	above := strings.Repeat("\n", 100) // as in a section schema.md has further down
	src := above + "```yaml\n" + exampleApp + "watch: {w: {run: [w]}}\n```\n\n```state up\nw: {out: hi}\n```\n\n```state down\nv: {code: 1}\n```\n"
	err := pageOf(src).render(t.Context(), t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), "docs/guide/page.md:111: state \"down\"") {
		t.Errorf("render = %v, want the second state's line", err)
	}
}

func TestRenderRefusesAStateWithNoName(t *testing.T) {
	md := "```yaml\n" + exampleApp + "watch: {w: {run: [w]}}\n```\n\n```state up\nw: {out: hi}\n```\n\n```state\nw: {code: 1}\n```\n"
	if err := pageOf(md).render(t.Context(), t.TempDir()); err == nil || !strings.HasPrefix(err.Error(), "docs/guide/page.md:11: ") {
		t.Errorf("render = %v, want the unnamed state's line", err)
	}
}

func TestRenderReportsAHelpFenceAtItsOwnLine(t *testing.T) {
	s := pageOf("text\n\n```help buidl\n```\n")
	s.perchBin = "/usr/bin/false" // as perch does for a command it lacks
	if err := s.render(t.Context(), t.TempDir()); err == nil || !strings.HasPrefix(err.Error(), "docs/guide/page.md:4: ") {
		t.Errorf("render = %v, want the fence's line", err)
	}
}

func TestRenderRefusesAHelpFenceWithNoCommand(t *testing.T) {
	for _, md := range []string{"text\n\n```help\n```\n", "text\n\n```help \nbuild\n```\n"} {
		err := pageOf(md).render(t.Context(), t.TempDir())
		if err == nil || !strings.HasPrefix(err.Error(), "docs/guide/page.md:4: a help fence names one command") {
			t.Errorf("render %q = %v, want the fence refused where it is", md, err)
		}
	}
}

func TestRenderFindsTheRepoTemplates(t *testing.T) {
	checkout := t.TempDir()
	dir := filepath.Join(checkout, "menubar", "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hello.yaml"), []byte("menu:\n  default:\n    - text: Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	md := "```yaml\n" + exampleApp + "use:\n  hi: {hello: {}}\nmenu: [outlet]\n```\n"
	if err := pageOf(md).render(t.Context(), checkout); err != nil {
		t.Error(err)
	}
}

// No state reaches the rule, so nothing drawn would show the file missing.
func TestRenderRefusesAPreviewNamingArtworkThatIsNotThere(t *testing.T) {
	md := "```yaml\n" + exampleApp + "watch: {w: {run: [w]}}\nstatus: [{when: \"!w.ok\", icon: {asset: gone}}]\n```\n\n```state up\nw: {out: hi}\n```\n"
	err := pageOf(md).render(t.Context(), root)
	if err == nil || !strings.Contains(err.Error(), "status[0].icon: no such file") {
		t.Errorf("render = %v, want status[0].icon refused", err)
	}
}

func TestBuildWritesEveryPageWithItsPreviews(t *testing.T) {
	if _, err := exec.LookPath("swiftc"); err != nil {
		t.Skip("swiftc not on PATH")
	}
	out := t.TempDir()
	if _, err := Build(t.Context(), root, out); err != nil {
		t.Fatal(err)
	}

	if err := checkReplaceable(output{out, out}); err != nil {
		t.Errorf("a second build is refused: %v", err)
	}

	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range s.pages {
		path := filepath.Join(out, filepath.FromSlash(p.URL), "index.html")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", p.Title, err)
			continue
		}
		if len(p.blocks) > strings.Count(string(body), "<pre") {
			t.Errorf("%s has a block that never rendered", p.Title)
		}
	}

	// The overview's preview is the whole point of the site: it has to carry
	// what the emitted app decided, not just the file it decided from.
	home, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="preview"`, `class="statusitem`, "3 running", "unreachable"} {
		if !strings.Contains(string(home), want) {
			t.Errorf("the overview's preview is missing %q", want)
		}
	}
}

func TestAMarkdownTableScrollsInItsOwnBox(t *testing.T) {
	s := pageOf("| a | b |\n|---|---|\n| 1 | 2 |\n")
	if err := s.render(t.Context(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if got := s.pages[0].html; !strings.Contains(got, `<div class="table"><table>`) || !strings.Contains(got, "</table></div>") {
		t.Errorf("page is %s", got)
	}
}

func TestAPagesImageAndArtworkOfOneNameAreBothPublished(t *testing.T) {
	checkout, out := t.TempDir(), t.TempDir()
	putFile(t, filepath.Join(checkout, "icons", "x.png"), "the page's")
	artwork := pngOf(t, 1, 1)
	putFile(t, filepath.Join(iconsDir(checkout), "x.png"), artwork)
	s := pageOf("![x](../../icons/x.png)\n")
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.write(checkout, out); err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(out, "icons", "x.png"), "the page's")
	wantFile(t, filepath.Join(iconsDir(out), "x.png"), artwork)
}

// pngOf is a blank PNG of a size.
func pngOf(t *testing.T, w, h int) string {
	t.Helper()
	var b strings.Builder
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// The brackets are a pattern to filepath.Glob, and the checkout's path is not.
func TestArtworkIsPublishedFromACheckoutWithBracketsInItsPath(t *testing.T) {
	checkout, out := filepath.Join(t.TempDir(), "perch [work]"), t.TempDir()
	art := map[string]string{"wall.png": pngOf(t, 3, 2), "wall~dark.png": pngOf(t, 4, 1), "plain.png": pngOf(t, 1, 1)}
	for _, name := range []string{"wall.png", "wall~dark.png", "plain.png"} {
		putFile(t, filepath.Join(iconsDir(checkout), name), art[name])
	}
	s := pageOf("text\n")
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	if err := s.write(checkout, out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"wall.png", "wall~dark.png", "plain.png"} {
		wantFile(t, filepath.Join(iconsDir(out), name), art[name])
	}
	found := artOf(s.icons)
	if want := (map[string]image.Point{"wall": {X: 3, Y: 2}, "plain": {X: 1, Y: 1}}); !maps.Equal(found.Files, want) {
		t.Errorf("assets are %v, want %v", found.Files, want)
	}
	if len(found.Dark) != 1 || !found.Dark["wall"] {
		t.Errorf("assets with a dark variant are %v, want wall alone", found.Dark)
	}
}

// go build follows the link before the "..", so the pages have to be read from
// that checkout too.
func TestBuildReadsTheCheckoutTheSystemWould(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"work/perch", "releases/perch", "releases/latest"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../releases/latest", filepath.Join(dir, "work", "current")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, root := range []string{"work/current/../perch", dir + "/work/current/../perch"} {
		// Neither checkout has any pages, so the error names the one looked in.
		if _, err := Build(t.Context(), root, "_site"); err == nil || !strings.Contains(err.Error(), dir+"/releases/perch/docs/") {
			t.Errorf("Build(%s) = %v, want releases/perch read", root, err)
		}
	}
}

// On a cold cache go build runs long enough to be stopped.
func TestStoppingTheHelpBuildLeavesNothing(t *testing.T) {
	tools, tmp := t.TempDir(), t.TempDir()
	started := filepath.Join(tools, "started")
	script := "#!/bin/sh\ntouch '" + started + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(tools, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+":"+os.Getenv("PATH"))
	t.Setenv("TMPDIR", tmp)
	why := errors.New("stopped")
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(started); err == nil {
				cancel(why)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	out := filepath.Join(tmp, "_site")
	if _, err := Build(ctx, root, out); !errors.Is(err, why) {
		t.Errorf("Build = %v, want the stop", err)
	}
	if left, err := os.ReadDir(tmp); err != nil || len(left) != 0 {
		t.Errorf("the temporary directory holds %v, %v", left, err)
	}
}

// The previews take long enough to compile for someone to export a logo again.
func TestArtworkIsPublishedAsItWasChecked(t *testing.T) {
	checkout, out := t.TempDir(), t.TempDir()
	logo := filepath.Join(iconsDir(checkout), "logo.png")
	artwork := pngOf(t, 2, 2)
	putFile(t, logo, artwork)
	s := pageOf("![logo](../recipes/icons/logo.png)\n")
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	putFile(t, logo, artwork[:20])
	if err := s.write(checkout, out); err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(iconsDir(out), "logo.png"), artwork)
}

// A templated name is known only as a preview runs, so no check refuses the file.
func TestArtworkThatIsNoPNGIsNotDrawn(t *testing.T) {
	good, cut := pngOf(t, 2, 2), pngOf(t, 2, 2)[:40]
	art := artOf([]files.File{
		{Name: "both.png", Body: []byte(good)}, {Name: "both~dark.png", Body: []byte(good)},
		{Name: "day.png", Body: []byte(good)}, {Name: "day~dark.png", Body: []byte(cut)},
		{Name: "ready.png", Body: []byte(cut)},
	})
	if _, ok := art.Files["ready"]; ok || len(art.Files) != 2 {
		t.Errorf("assets are %v, want both and day", art.Files)
	}
	if !art.Dark["both"] || art.Dark["day"] {
		t.Errorf("assets with a dark variant are %v, want both alone", art.Dark)
	}
}

// Reading a pipe waits for a writer that may never come.
func TestAPipeIsNotReadAsAnImage(t *testing.T) {
	for name, file := range map[string]string{"a page's image": "docs/art/bar.png", "artwork": iconsPath + "bar.png"} {
		t.Run(name, func(t *testing.T) {
			checkout, out := t.TempDir(), t.TempDir()
			pipe := filepath.Join(checkout, file)
			if err := errors.Join(os.MkdirAll(filepath.Dir(pipe), 0o755), syscall.Mkfifo(pipe, 0o644)); err != nil {
				t.Fatal(err)
			}
			s := pageOf("![bar](../../" + file + ")\n")
			err := s.render(t.Context(), checkout)
			if err == nil {
				err = s.write(checkout, out)
			}
			if err == nil || !strings.Contains(err.Error(), "bar.png is not a regular file") {
				t.Errorf("err = %v, want the pipe refused", err)
			}
		})
	}
}

// Where the checkout tells Logo.png from logo.png, the site's volume may not.
func TestTwoAssetsOfOneNameAreRefused(t *testing.T) {
	out := t.TempDir()
	s := pageOf("text\n")
	s.icons = []files.File{{Name: "Logo.png", Body: []byte("one")}, {Name: "logo.png", Body: []byte("two")}}
	if _, err := os.Stat(strings.ToUpper(out)); err != nil {
		s.icons[1].Name = "Logo.png" // this volume tells case apart
	}
	if err := s.write(t.TempDir(), out); err == nil || !strings.Contains(err.Error(), "rename one") {
		t.Errorf("write = %v, want the second file refused", err)
	}
	wantFile(t, filepath.Join(iconsDir(out), "Logo.png"), "one")
}

// Safari 13 drops a whole rule over a selector it does not know, and these are
// newer than it.
func TestTheStylesheetUsesNoSelectorSafari13Lacks(t *testing.T) {
	css, err := assets.ReadFile("assets/site.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{":is(", ":where(", ":has(", ":focus-visible"} {
		if strings.Contains(string(css), selector) {
			t.Errorf("site.css uses %s", selector)
		}
	}
}
