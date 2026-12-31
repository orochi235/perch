package site

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html"
	"html/template"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/preview"
	"github.com/orochi235/perch/v2/internal/proc"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/site/figure"
	"github.com/orochi235/perch/v2/internal/spec"
)

//go:embed assets
var assets embed.FS

// Build renders the site from the repo at root into out, replacing the site
// already there once the new one is whole and its links hold. It refuses an out
// holding anything else. It returns the absolute path of the site, since out may
// lead elsewhere once the site is in place: "." leads to the directory replaced.
// An error that is a *Leftover, not one wrapping it, comes with a site that is in
// place all the same. Canceling ctx ends the build, with the cause as its error,
// until the site starts moving into place: that is a few renames, which are
// finished or undone.
func Build(ctx context.Context, root, out string) (string, error) {
	dest, err := resolveOutput(out)
	if err != nil {
		return "", err
	}
	if err := checkReplaceable(dest); err != nil {
		return "", err
	}
	// One path for every reader: go build runs in root, which the system finds,
	// and the pages are read from paths under it, where a ".." is dropped by name.
	if root, err = resolve(root); err != nil {
		return "", err
	}
	s, err := Load(root)
	if err != nil {
		return "", err
	}
	defer s.clean()
	if err := s.render(ctx, root); err != nil {
		return "", err
	}
	err = s.publish(ctx, root, dest)
	if _, live := err.(*Leftover); err != nil && !live {
		return "", err
	}
	return dest.dir, err
}

// Leftover is the directory a build worked in, where it could not be deleted.
// It can hold the site that was replaced, and no later build looks for it.
type Leftover struct {
	Dir string
	Err error
}

func (l *Leftover) Error() string {
	return fmt.Sprintf("could not delete %s, which nothing uses now: %v", l.Dir, l.Err)
}

func (l *Leftover) Unwrap() error { return l.Err }

// output is the directory a build replaces. No link leads to dir's parent, so
// its path can be taken apart by name; said is what the user called it.
type output struct{ dir, said string }

// resolveOutput finds the directory said names, following links before each
// ".." as the system does. A last element that is itself a link stays one: it
// is the link that is replaced, not what it leads to.
func resolveOutput(said string) (output, error) {
	if said == "" {
		return output{}, errors.New("the output directory has no name")
	}
	path, err := absolute(said)
	if err != nil {
		return output{}, err
	}
	parent, last := filepath.Split(strings.TrimRight(path, "/"))
	if last == "." || last == ".." {
		parent, last = path, ""
	}
	dir, err := files.Resolve(parent)
	return output{dir: filepath.Join(dir, last), said: said}, err
}

// resolve is files.Resolve for a path that may start from the working directory.
func resolve(path string) (string, error) {
	path, err := absolute(path)
	if err != nil {
		return "", err
	}
	return files.Resolve(path)
}

// absolute is path from the root, each ".." still in it: filepath.Abs drops
// them by name, and one after a link leads elsewhere.
func absolute(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	wd, err := os.Getwd()
	return wd + "/" + path, err
}

// publish writes the site beside out and moves it there only once its links
// hold, so a build that fails leaves the last good site being served. The
// directory it works in goes with it, unless that holds something of the user's.
// Where only deleting that directory fails, the error is a *Leftover.
func (s *Site) publish(ctx context.Context, root string, out output) (err error) {
	parent := filepath.Dir(out.dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, filepath.Base(out.dir)+".tmp-")
	if err != nil {
		return err
	}
	defer func() {
		if kept := (*strandedError)(nil); errors.As(err, &kept) {
			return
		}
		if gone := os.RemoveAll(work); gone != nil {
			left := &Leftover{Dir: work, Err: gone}
			if err == nil {
				err = left
			} else {
				err = fmt.Errorf("%w; %w", err, left)
			}
		}
	}()

	built := filepath.Join(work, "new")
	if err := s.write(root, built); err != nil {
		return err
	}
	if err := checkLinks(built); err != nil {
		return err
	}
	return install(ctx, built, out)
}

// marker is the file a build leaves at the root of its output, and nothing else
// writes, so a later build knows the directory for one it may delete.
const marker = ".perch-site"

// checkReplaceable refuses an out that holds anything but an earlier build,
// since publish deletes it whole: a mistyped -o could take the docs it reads,
// the checkout, or a site someone wrote by hand.
func checkReplaceable(out output) error { return checkHolds(out.dir, out.said) }

// checkHolds is checkReplaceable for what is now at dir, called said.
func checkHolds(dir, said string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && len(entries) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if info, err := os.Lstat(filepath.Join(dir, marker)); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not empty and not a built site (no %s file); building would delete what it holds, so name another directory or remove it first", said, marker)
	}
	return nil
}

type previewJob struct {
	page  *Page
	block *block
	spec  *spec.Spec
	art   figure.Art // less its Base, which is the page's
}

func (s *Site) render(ctx context.Context, root string) error {
	var jobs []previewJob
	var err error
	if s.icons, err = project.ReadIcons(iconsDir(root)); err != nil {
		return err
	}
	art := artOf(s.icons)
	for _, p := range s.pages {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		for _, b := range p.blocks {
			switch b.kind {
			case specBlock:
				sp, err := buildable(root, b.text)
				if err != nil {
					return fmt.Errorf("%s: %w", b.where(p), err)
				}
				for _, state := range b.states {
					if state.name == "" {
						return fmt.Errorf("%s: a state fence says what to call the state, as in `state idle`", state.where(p))
					}
				}
				if len(b.states) > 0 {
					// Only a preview draws its artwork; an example beside no
					// states may name files that live in the reader's repo.
					if err := project.CheckIcons(sp, iconsDir(root), s.icons); err != nil {
						return fmt.Errorf("%s: %w", b.where(p), err)
					}
					jobs = append(jobs, previewJob{page: p, block: b, spec: sp, art: art})
					continue
				}
				b.html = codeHTML("yaml", b.text)
			case helpBlock:
				text, err := s.help(ctx, root, b.text)
				if err != nil {
					return fmt.Errorf("%s: %w", b.where(p), err)
				}
				b.html = `<pre class="help"><code>` + html.EscapeString(text) + `</code></pre>`
			case codeBlock:
				b.html = codeHTML(b.lang, b.text)
			}
		}
	}
	if err := runPreviews(ctx, jobs); err != nil {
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
func runPreviews(ctx context.Context, jobs []previewJob) error {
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
			if err := job.run(ctx, r); err != nil {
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

func (j previewJob) run(ctx context.Context, r preview.Renderer) error {
	where := j.block.where(j.page)
	states := make([]preview.State, 0, len(j.block.states))
	for _, fence := range j.block.states {
		state, err := preview.ParseState(fence.name, []byte(fence.body), j.spec)
		if err != nil {
			return fmt.Errorf("%s: %w", fence.where(j.page), err)
		}
		states = append(states, state)
	}
	frames, err := r.Render(ctx, j.spec, states)
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if missing := figure.MissingSymbols(frames); len(missing) > 0 {
		return fmt.Errorf("%s: no look-alike for SF Symbol %s; add internal/site/figure/symbols/<name>.svg, its secondary layer marked as symbols.go says",
			where, strings.Join(missing, ", "))
	}
	art := j.art
	art.Base = j.page.root() + iconsPath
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
// binary's own. It takes the command's name alone: a flag before the -h can take
// it for a value, and then the command runs.
func (s *Site) help(ctx context.Context, root, command string) (string, error) {
	if strings.HasPrefix(command, "-") || len(strings.Fields(command)) != 1 {
		return "", fmt.Errorf("a help fence names one command, as in `help build`, not %q", command)
	}
	bin, err := s.perch(ctx, root)
	if err != nil {
		return "", err
	}
	out, err := proc.CombinedOutput(ctx, proc.Grouped(bin, command, "-h"))
	if ctx.Err() != nil {
		return "", context.Cause(ctx)
	}
	if err != nil {
		return "", fmt.Errorf("perch %s -h: %w\n%s", command, err, out)
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func (s *Site) perch(ctx context.Context, root string) (string, error) {
	if s.perchBin != "" {
		return s.perchBin, nil
	}
	dir, err := os.MkdirTemp("", "perch-site-")
	if err != nil {
		return "", err
	}
	s.perchDir = dir
	bin := filepath.Join(dir, "perch")
	cmd := proc.Grouped("go", "build", "-o", bin, "./cmd/perch")
	cmd.Dir = root
	if out, err := proc.CombinedOutput(ctx, cmd); ctx.Err() != nil {
		return "", context.Cause(ctx)
	} else if err != nil {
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

// iconsPath is where the artwork previews draw is, in the repo and on the site.
// Everything the site takes from the repo keeps its path, so no two files meet.
const iconsPath = "docs/recipes/icons/"

func iconsDir(root string) string { return filepath.Join(root, filepath.FromSlash(iconsPath)) }

// artOf is what previews can draw from icons. The <name>~dark.png beside an
// asset is what the app draws in dark mode, and no asset of its own. A file that
// is no usable PNG is left out, so a templated name for it draws no icon, or the
// light one, as in the app. The app is a little laxer: NSImage loads a PNG that is
// cut short after its first rows, and draws those.
func artOf(icons []files.File) figure.Art {
	art := figure.Art{Files: map[string]image.Point{}, Dark: map[string]bool{}}
	for _, icon := range icons {
		img, err := project.DecodePNG(icon.Body)
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(icon.Name, ".png")
		if light, ok := strings.CutSuffix(name, "~dark"); ok {
			art.Dark[light] = true
			continue
		}
		art.Files[name] = img.Bounds().Size()
	}
	return art
}

func (s *Site) writeAssets(root, out string) error {
	css, err := assets.ReadFile("assets/site.css")
	if err != nil {
		return err
	}
	if err := writeNew(filepath.Join(out, "site.css"), css); err != nil {
		return err
	}

	// By the path it has in the repo and on the site.
	artwork := map[string]bool{}
	for _, icon := range s.icons {
		artwork[iconsPath+icon.Name] = true
		if err := writeNew(filepath.Join(iconsDir(out), icon.Name), icon.Body); err != nil {
			return err
		}
	}
	for _, image := range s.images {
		if artwork[image] {
			continue
		}
		body, err := project.ReadRegular(filepath.Join(root, filepath.FromSlash(image)))
		if err != nil {
			return fmt.Errorf("a page shows a file that cannot be read: %w", err)
		}
		if err := writeNew(filepath.Join(out, filepath.FromSlash(image)), body); err != nil {
			return err
		}
	}
	return nil
}

// writeNew writes a file the site does not have yet. The repo can tell apart two
// names that the output's volume takes for one, and then one of them is lost.
func writeNew(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("the site already has a file by this name, or one this volume takes for it; rename one: %w", err)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(body)
	return errors.Join(err, f.Close())
}
