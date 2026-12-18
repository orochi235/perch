package site

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
		if err := Build(repo, out); err == nil || !strings.Contains(err.Error(), "not a built site") {
			t.Errorf("Build into %s: err = %v, want it refused", out, err)
		}
	}
	if _, err := os.Stat(page); err != nil {
		t.Errorf("the source is gone: %v", err)
	}
}

func TestCheckOutTakesAPreviousBuild(t *testing.T) {
	out := t.TempDir()
	if err := checkOut(out); err != nil {
		t.Errorf("an empty directory: %v", err)
	}
	if err := checkOut(filepath.Join(out, "absent")); err != nil {
		t.Errorf("a directory not there yet: %v", err)
	}
	for _, name := range []string{"index.html", "site.css"} {
		if err := os.WriteFile(filepath.Join(out, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkOut(out); err != nil {
		t.Errorf("a built site: %v", err)
	}
}

func TestExtractFencesGroupsAFileWithTheStatesBelowIt(t *testing.T) {
	md := "text\n\n```yaml\napp: {}\n```\n\n```state healthy\nw: true\n```\n\n```state broken\nw: false\n```\n\nmore\n"
	out, blocks := extractFences(md)
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want the file and its states as one", len(blocks))
	}
	if got := blocks[0].yaml; got != "app: {}" {
		t.Errorf("file is %q", got)
	}
	if len(blocks[0].states) != 2 || blocks[0].states[1].name != "broken" {
		t.Errorf("states are %+v", blocks[0].states)
	}
	if !strings.Contains(out, blocks[0].placeholder()) || strings.Contains(out, "```") {
		t.Errorf("the markdown still holds fences:\n%s", out)
	}
}

func TestExtractFencesLeavesAFileWithNoStatesAsCode(t *testing.T) {
	_, blocks := extractFences("```yaml\napp: {}\n```\n\ntext\n")
	if len(blocks) != 1 || len(blocks[0].states) != 0 {
		t.Fatalf("blocks are %+v", blocks)
	}
}

func TestExtractFencesShowsATemplateAsCode(t *testing.T) {
	_, blocks := extractFences("```yaml template\nparams: {}\n```\n")
	if len(blocks) != 1 || blocks[0].yaml != "" || blocks[0].lang != "yaml" || blocks[0].code != "params: {}" {
		t.Fatalf("blocks are %+v, want one yaml code block and no preview", blocks)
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
	p := &Page{URL: "menubar/builtins/", anchors: []string{"builtins", "launchagents"}, Sub: []Sub{{Title: "LaunchAgents", Anchor: "launchagents"}}}
	if err := checkSubs(p); err != nil {
		t.Errorf("a heading the page has: %v", err)
	}
	p.Sub[0].Anchor = "launch-agents"
	if err := checkSubs(p); err == nil {
		t.Error("a heading the page lacks was accepted")
	}
}

func TestSchemaSectionMatchesACodeHeading(t *testing.T) {
	if _, ok := schemaSection("# x\n\n## `watch`\n\nbody\n", "watch"); !ok {
		t.Error("no watch section")
	}
}

func TestSchemaSectionIsItsOwnPageWithHeadingsPromoted(t *testing.T) {
	src := "# menubar.yaml\n\nintro\n\n## watch\n\nbody\n\n### shape\n\ndeeper\n\n## status\n\nother\n"
	section, ok := schemaSection(src, "watch")
	if !ok {
		t.Fatal("no watch section")
	}
	if !strings.HasPrefix(section, "# watch") {
		t.Errorf("the section does not start at its own heading:\n%s", section)
	}
	if !strings.Contains(section, "\n## shape") || strings.Contains(section, "status") {
		t.Errorf("section is:\n%s", section)
	}

	intro, ok := schemaSection(src, introSection)
	if !ok || strings.Contains(intro, "## watch") {
		t.Errorf("intro is:\n%s", intro)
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
	if got := s.rewrite(from, "#icon-assets"); got != "../menubar/icons/#icon-assets" {
		t.Errorf("an anchor to another page resolves to %q", got)
	}
	if got := s.rewrite(from, "superpowers/specs/2026-09-05-perch-design.md"); !strings.HasPrefix(got, repo+"/blob/main/") {
		t.Errorf("a file the site does not publish resolves to %q", got)
	}
}

func TestBuildWritesEveryPageWithItsPreviews(t *testing.T) {
	if _, err := exec.LookPath("swiftc"); err != nil {
		t.Skip("swiftc not on PATH")
	}
	out := t.TempDir()
	if err := Build(root, out); err != nil {
		t.Fatal(err)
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
		if strings.Contains(string(body), "perch-block") {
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
