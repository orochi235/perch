package site

import (
	"embed"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/preview"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/site/figure"
	"github.com/orochi235/perch/v2/internal/spec"
)

//go:embed assets
var assets embed.FS

// Build renders the site from the repo at root into out, replacing the site
// already there once the new one is whole and its links hold. It refuses an out
// holding anything else.
func Build(root, out string) error {
	if err := checkReplaceable(out); err != nil {
		return err
	}
	s, err := Load(root)
	if err != nil {
		return err
	}
	defer s.clean()
	if err := s.render(root); err != nil {
		return err
	}
	return s.publish(root, out)
}

// publish writes the site beside out and moves it there only once its links
// hold, so a build that fails leaves the last good site being served. The
// directory it works in goes with it, unless that holds something of the user's.
func (s *Site) publish(root, out string) (err error) {
	out = filepath.Clean(out)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(out), filepath.Base(out)+".tmp-")
	if err != nil {
		return err
	}
	defer func() {
		if kept := (*strandedError)(nil); !errors.As(err, &kept) {
			_ = os.RemoveAll(work)
		}
	}()

	built := filepath.Join(work, "new")
	if err := s.write(root, built); err != nil {
		return err
	}
	if err := checkLinks(built); err != nil {
		return err
	}
	return install(built, out)
}

// marker is the file a build leaves at the root of its output, and nothing else
// writes, so a later build knows the directory for one it may delete.
const marker = ".perch-site"

// checkReplaceable refuses an out that holds anything but an earlier build,
// since publish deletes it whole: a mistyped -o could take the docs it reads,
// the checkout, or a site someone wrote by hand.
func checkReplaceable(out string) error { return checkHolds(out, out) }

// checkHolds is checkReplaceable for what was at out and is now at dir.
func checkHolds(dir, out string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && len(entries) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(dir, marker)); err != nil {
		return fmt.Errorf("%s is not empty and not a built site (no %s); building would delete what it holds, so name another directory or remove it first", out, marker)
	}
	return nil
}

type previewJob struct {
	page  *Page
	block *block
	spec  *spec.Spec
	art   figure.Art // less its Root, which is the page's
}

func (s *Site) render(root string) error {
	var jobs []previewJob
	var err error
	if s.icons, err = files.WithExt(iconsDir(root), ".png"); err != nil {
		return err
	}
	art := artOf(s.icons)
	for _, p := range s.pages {
		for _, b := range p.blocks {
			switch b.kind {
			case specBlock:
				sp, err := buildable(root, b.text)
				if err != nil {
					return fmt.Errorf("%s: %w", b.where(p), err)
				}
				if len(b.states) > 0 {
					// Only a preview draws its artwork; an example beside no
					// states may name files that live in the reader's repo.
					if err := project.CheckIcons(sp, iconsDir(root)); err != nil {
						return fmt.Errorf("%s: %w", b.where(p), err)
					}
					jobs = append(jobs, previewJob{page: p, block: b, spec: sp, art: art})
					continue
				}
				b.html = codeHTML("yaml", b.text)
			case helpBlock:
				text, err := s.help(root, b.text)
				if err != nil {
					return fmt.Errorf("%s: %w", p.Source, err)
				}
				b.html = `<pre class="help"><code>` + html.EscapeString(text) + `</code></pre>`
			case codeBlock:
				b.html = codeHTML(b.lang, b.text)
			}
		}
	}
	if err := runPreviews(jobs); err != nil {
		return err
	}
	for _, p := range s.pages {
		if err := s.renderMarkdown(p); err != nil {
			return err
		}
	}
	return nil
}

// buildable is the spec a yaml fence holds, once perch has accepted it: every
// such fence is a whole menubar.yaml a reader may copy, with states or without.
// It finds templates where a menubar.yaml at root would.
func buildable(root, src string) (*spec.Spec, error) {
	p := project.Project{Root: root}
	s, err := spec.ParseWith([]byte(src), spec.TemplatesIn(root, p.TemplatesDir()))
	if err != nil {
		return nil, err
	}
	// Expressions are checked as they are lowered, so a parse is not enough.
	if _, err := swiftappkit.New().Emit(s); err != nil {
		return nil, err
	}
	return s, nil
}

// runPreviews compiles and runs each page's previews. Every one is a swiftc
// run, so they go concurrently, and the cache means a rebuild after an edit to
// the prose compiles nothing at all.
func runPreviews(jobs []previewJob) error {
	if len(jobs) == 0 {
		return nil
	}
	r := preview.Renderer{CacheDir: cacheDir()}
	limit := max(runtime.NumCPU()/2, 1)
	tokens := make(chan struct{}, limit)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed error

	for _, job := range jobs {
		wg.Add(1)
		go func(job previewJob) {
			defer wg.Done()
			tokens <- struct{}{}
			defer func() { <-tokens }()
			if err := job.run(r); err != nil {
				mu.Lock()
				if failed == nil {
					failed = err
				}
				mu.Unlock()
			}
		}(job)
	}
	wg.Wait()
	return failed
}

func (j previewJob) run(r preview.Renderer) error {
	where := j.block.where(j.page)
	states := make([]preview.State, 0, len(j.block.states))
	for _, fence := range j.block.states {
		state, err := preview.ParseState(fence.name, []byte(fence.body), j.spec)
		if err != nil {
			return fmt.Errorf("%s: %w", fence.where(j.page), err)
		}
		states = append(states, state)
	}
	frames, err := r.Render(j.spec, states)
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if missing := figure.MissingSymbols(frames); len(missing) > 0 {
		return fmt.Errorf("%s: no look-alike for SF Symbol %s; add internal/site/figure/symbols/<name>.svg, its secondary layer marked as symbols.go says",
			where, strings.Join(missing, ", "))
	}
	art := j.art
	art.Root = j.page.root()
	j.block.html = figure.HTML(art, j.block.text, frames)
	return nil
}

func cacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "perch", "preview")
}

// help is what `perch <command> -h` prints, so the flags a page shows are the
// binary's own.
func (s *Site) help(root, command string) (string, error) {
	bin, err := s.perch(root)
	if err != nil {
		return "", err
	}
	out, err := exec.Command(bin, strings.Fields(command+" -h")...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("perch %s -h: %w\n%s", command, err, out)
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func (s *Site) perch(root string) (string, error) {
	if s.perchBin != "" {
		return s.perchBin, nil
	}
	dir, err := os.MkdirTemp("", "perch-site-")
	if err != nil {
		return "", err
	}
	s.perchDir = dir
	bin := filepath.Join(dir, "perch")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/perch")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building perch for its own usage text: %w\n%s", err, out)
	}
	s.perchBin = bin
	return bin, nil
}

// clean removes the perch built for its usage text.
func (s *Site) clean() {
	if s.perchDir != "" {
		_ = os.RemoveAll(s.perchDir)
	}
	s.perchDir, s.perchBin = "", ""
}

type pageData struct {
	Title    string
	Section  string
	Root     string
	Repo     string
	Content  template.HTML
	Sections []navSection
	Prev     *navLink
	Next     *navLink
}

type navSection struct {
	Title string
	Links []navLink
}

type navLink struct {
	Title   string
	Href    string
	Current bool
	Sub     []navLink
}

// write writes every page and asset into out, a directory of its own.
func (s *Site) write(root, out string) error {
	tmpl, err := template.New("layout.html").Funcs(template.FuncMap{"title": titleHTML, "plain": plainTitle}).ParseFS(assets, "assets/layout.html")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, marker), []byte("Built by perch's cmd/site, which replaces this directory whole.\n"), 0o644); err != nil {
		return err
	}
	if err := s.writeAssets(root, out); err != nil {
		return err
	}
	for i, p := range s.pages {
		data := pageData{
			Title:    p.Title,
			Section:  p.Section,
			Root:     p.root(),
			Repo:     repo,
			Content:  template.HTML(p.html),
			Sections: s.navFor(p),
		}
		if i > 0 {
			data.Prev = &navLink{Title: s.pages[i-1].Title, Href: p.linkTo(s.pages[i-1])}
		}
		if i+1 < len(s.pages) {
			data.Next = &navLink{Title: s.pages[i+1].Title, Href: p.linkTo(s.pages[i+1])}
		}
		dir := filepath.Join(out, filepath.FromSlash(p.URL))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		var page strings.Builder
		if err := tmpl.Execute(&page, data); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(page.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// titleHTML renders a nav title, where a backquoted span names API surface and
// is set as code.
func titleHTML(title string) template.HTML {
	var b strings.Builder
	for i, part := range strings.Split(title, "`") {
		if i%2 == 1 {
			b.WriteString("<code>" + html.EscapeString(part) + "</code>")
			continue
		}
		b.WriteString(html.EscapeString(part))
	}
	return template.HTML(b.String())
}

// plainTitle is a title where markup cannot go: the <title> and the crumb.
func plainTitle(title string) string { return strings.ReplaceAll(title, "`", "") }

func (s *Site) navFor(current *Page) []navSection {
	out := make([]navSection, 0, len(s.Sections))
	for _, section := range s.Sections {
		links := make([]navLink, 0, len(section.Pages))
		for _, p := range section.Pages {
			link := navLink{
				Title:   p.Title,
				Href:    current.linkTo(p),
				Current: p == current,
			}
			for _, sub := range p.Sub {
				link.Sub = append(link.Sub, navLink{Title: sub.Title, Href: link.Href + "#" + sub.Anchor})
			}
			links = append(links, link)
		}
		out = append(out, navSection{Title: section.Title, Links: links})
	}
	return out
}

// iconsDir holds the artwork previews draw.
func iconsDir(root string) string { return filepath.Join(root, "docs", "recipes", "icons") }

// artOf is what previews can draw from icons. The <name>~dark.png beside an
// asset is what the app draws in dark mode, and no asset of its own.
func artOf(icons []string) figure.Art {
	art := figure.Art{Files: map[string]bool{}, Dark: map[string]bool{}}
	for _, f := range icons {
		name := strings.TrimSuffix(filepath.Base(f), ".png")
		if light, ok := strings.CutSuffix(name, "~dark"); ok {
			art.Dark[light] = true
		} else {
			art.Files[name] = true
		}
	}
	return art
}

func (s *Site) writeAssets(root, out string) error {
	css, err := assets.ReadFile("assets/site.css")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "site.css"), css, 0o644); err != nil {
		return err
	}

	for _, image := range s.images {
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(image)))
		if err != nil {
			return fmt.Errorf("a page shows an image that cannot be read: %w", err)
		}
		dest := filepath.Join(out, filepath.FromSlash(image))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, body, 0o644); err != nil {
			return err
		}
	}

	if len(s.icons) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Join(out, "icons"), 0o755); err != nil {
		return err
	}
	for _, src := range s.icons {
		body, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "icons", filepath.Base(src)), body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

var (
	href   = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	idAttr = regexp.MustCompile(`\sid="([^"]+)"`)
)

// checkLinks reads the built site back and follows every link that stays on it,
// to the heading it names as well as the file. A page moved in the nav, or a
// heading renamed, otherwise leaves a link that only a reader finds.
func checkLinks(out string) error {
	type page struct {
		path  string
		links [][]string
	}
	var pages []page
	ids := map[string]map[string]bool{} // by the path of the page holding them
	err := filepath.Walk(out, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		pages = append(pages, page{path, href.FindAllStringSubmatch(string(body), -1)})
		ids[path] = map[string]bool{}
		for _, m := range idAttr.FindAllStringSubmatch(string(body), -1) {
			ids[path][html.UnescapeString(m[1])] = true
		}
		return nil
	})
	if err != nil {
		return err
	}

	var broken []string
	for _, p := range pages {
		for _, m := range p.links {
			target, frag, ok := resolve(p.path, m[1])
			if !ok {
				continue
			}
			_, err := os.Stat(target)
			// A browser takes #top to the top of any page.
			if held, isPage := ids[target]; err != nil || isPage && frag != "" && frag != "top" && !held[frag] {
				rel, _ := filepath.Rel(out, p.path)
				broken = append(broken, fmt.Sprintf("%s → %s", rel, m[1]))
			}
		}
	}
	if len(broken) > 0 {
		return fmt.Errorf("the built site has links to nothing:\n  %s", strings.Join(broken, "\n  "))
	}
	return nil
}

// resolve turns one link into the file it wants and the id in it, or reports
// that it leaves the site.
func resolve(from, link string) (target, frag string, ok bool) {
	u, ok := relativeLink(html.UnescapeString(link))
	if !ok {
		return "", "", false
	}
	if u.Path == "" {
		return from, u.Fragment, true
	}
	target = filepath.Join(filepath.Dir(from), filepath.FromSlash(u.Path))
	if strings.HasSuffix(u.Path, "/") || filepath.Ext(u.Path) == "" {
		target = filepath.Join(target, "index.html")
	}
	return target, u.Fragment, true
}
