package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/files"
)

func scratch(t *testing.T) *Project {
	t.Helper()
	root := t.TempDir()
	yaml := "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nmenu: [{text: Quit, quit: true}]\n"
	if err := os.WriteFile(filepath.Join(root, "menubar.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return p
}

func TestWriteGeneratedCreatesTheDirectory(t *testing.T) {
	p := scratch(t)
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("x")}}); err != nil {
		t.Fatalf("WriteGenerated: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), "main.swift"))
	if err != nil || string(b) != "x" {
		t.Errorf("main.swift not written: %q %v", b, err)
	}
}

// Nothing inside Generated/ is ever authored, so a file the spec no longer
// produces must not survive a rebuild.
func TestWriteGeneratedDropsFilesTheSpecNoLongerProduces(t *testing.T) {
	p := scratch(t)
	if err := p.WriteGenerated([]backend.File{
		{Name: "main.swift", Body: []byte("x")},
		{Name: "Shapes.swift", Body: []byte("y")},
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("x2")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.GeneratedDir(), "Shapes.swift")); err == nil {
		t.Error("Shapes.swift survived a build that no longer emits it")
	}
}

// A full disk fails a build partway through its files. The last build's have to
// still be there and compile, with nothing left beside them to be committed.
func TestWriteGeneratedKeepsTheLastBuildWhenAWriteFails(t *testing.T) {
	p := scratch(t)
	if err := p.WriteGenerated([]backend.File{
		{Name: "main.swift", Body: []byte("x")},
		{Name: "Shapes.swift", Body: []byte("y")},
	}); err != nil {
		t.Fatal(err)
	}
	// The second file cannot be written: its directory is not there.
	if err := p.WriteGenerated([]backend.File{
		{Name: "main.swift", Body: []byte("x2")},
		{Name: "gone/Shapes.swift", Body: []byte("y2")},
	}); err == nil {
		t.Fatal("want the failed write reported")
	}
	for name, want := range map[string]string{"main.swift": "x", "Shapes.swift": "y"} {
		if b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), name)); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v, want the last build's %q", name, b, err, want)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(p.GeneratedDir()))
	if err != nil || len(entries) != 1 {
		t.Errorf("menubar/ holds %v, %v, want only Generated", entries, err)
	}
}

// An editor's build and a terminal's can overlap. Each has to succeed, and leave
// one build's files, whole, with nothing beside them, even on a volume that
// cannot exchange two directories.
func TestWriteGeneratedAlongsideOtherBuilds(t *testing.T) {
	for name, swap := range map[string]func(a, b string) error{
		"in one step":  files.Exchange,
		"in two steps": func(a, b string) error { return errors.ErrUnsupported },
	} {
		t.Run(name, func(t *testing.T) {
			exchange = swap
			t.Cleanup(func() { exchange = files.Exchange })
			p := scratch(t)
			const builds, each = 16, 8
			errs := make([]error, builds)
			var wg sync.WaitGroup
			for i := range builds {
				wg.Go(func() {
					var out []backend.File
					for f := range each {
						out = append(out, backend.File{Name: fmt.Sprintf("F%d.swift", f), Body: []byte(strconv.Itoa(i))})
					}
					// Named for its build, so that a mix of two shows.
					out = append(out, backend.File{Name: fmt.Sprintf("Only%d.swift", i)})
					errs[i] = p.WriteGenerated(out)
				})
			}
			wg.Wait()
			if err := errors.Join(errs...); err != nil {
				t.Errorf("WriteGenerated: %v", err)
			}
			entries, err := os.ReadDir(p.GeneratedDir())
			if err != nil || len(entries) != each+1 {
				t.Fatalf("Generated/ holds %v, %v, want one build's %d files", entries, err, each+1)
			}
			for _, e := range entries[:each] {
				b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), e.Name()))
				if want := entries[each].Name(); err != nil || "Only"+string(b)+".swift" != want {
					t.Errorf("%s is build %q's, %v, beside %s", e.Name(), b, err, want)
				}
			}
			if beside, err := os.ReadDir(filepath.Dir(p.GeneratedDir())); err != nil || len(beside) != 1 {
				t.Errorf("menubar/ holds %v, %v, want only Generated", beside, err)
			}
		})
	}
}

// A kill between two steps would leave no Generated/, so there is only one:
// the last build's is there until the exchange, and this one's right after it.
func TestWriteGeneratedNeverLeavesTheDirectoryMissing(t *testing.T) {
	p := scratch(t)
	holds := func(when, want string) {
		t.Helper()
		if b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), "main.swift")); err != nil || string(b) != want {
			t.Errorf("%s the exchange, main.swift = %q, %v, want %q", when, b, err, want)
		}
	}
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("old")}}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	exchange = func(a, b string) error {
		calls++
		holds("before", "old")
		err := files.Exchange(a, b)
		if errors.Is(err, errors.ErrUnsupported) {
			t.Skip("no exchange on this volume")
		}
		holds("after", "new")
		return err
	}
	t.Cleanup(func() { exchange = files.Exchange })
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("new")}}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("%d exchanges, want 1", calls)
	}
}

// A kill between the two renames leaves the last build's files only in the
// staging directory. The next build puts them back before anything can fail, and
// takes away what any killed build left.
func TestLockPutsRightWhatAKilledBuildLeft(t *testing.T) {
	menubar := func(p *Project) string { return filepath.Dir(p.GeneratedDir()) }
	put := func(t *testing.T, p *Project, dir, body string, age time.Duration) {
		t.Helper()
		dir = filepath.Join(menubar(p), dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.swift"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		// A staging directory's time is when something was last moved into it.
		at := time.Now().Add(-age)
		if staging := filepath.Dir(dir); staging != menubar(p) {
			dir = staging
		}
		if err := os.Chtimes(dir, at, at); err != nil {
			t.Fatal(err)
		}
	}
	locked := func(t *testing.T, p *Project) {
		t.Helper()
		unlock, err := p.Lock(t.Context(), func() {}, func(l *Leftover) { t.Errorf("leftover: %v", l) })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(unlock)
	}
	holds := func(t *testing.T, p *Project, want string) {
		t.Helper()
		if b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), "main.swift")); err != nil || string(b) != want {
			t.Errorf("main.swift = %q, %v, want %q", b, err, want)
		}
		if beside, err := os.ReadDir(menubar(p)); err != nil || len(beside) != 1 {
			t.Errorf("menubar/ holds %v, %v, want only Generated", beside, err)
		}
	}

	t.Run("Generated missing", func(t *testing.T) {
		p := scratch(t)
		put(t, p, ".perch-build-1/next.last", "older", time.Hour)
		put(t, p, ".perch-build-2/next.last", "last", time.Minute)
		put(t, p, ".perch-build-2/next", "new", 0)
		put(t, p, ".perch-build-3/next.last", "oldest", 2*time.Hour)
		locked(t, p)
		if err := p.WriteGenerated([]backend.File{{Name: "gone/main.swift"}}); err == nil {
			t.Fatal("want the failed write reported")
		}
		holds(t, p, "last")
	})
	t.Run("Generated in place", func(t *testing.T) {
		p := scratch(t)
		put(t, p, "Generated", "current", time.Hour)
		put(t, p, ".perch-build-1/next.last", "last", 0)
		locked(t, p)
		holds(t, p, "current")
	})
	t.Run("set aside twice", func(t *testing.T) {
		p := scratch(t)
		put(t, p, ".perch-build-1/next.last", "earlier", 0)
		put(t, p, ".perch-build-1/next.last2", "last", 0)
		locked(t, p)
		holds(t, p, "last")
	})
	// What is renamed to be deleted may be deleted in part.
	t.Run("killed again while clearing away", func(t *testing.T) {
		p := scratch(t)
		put(t, p, ".perch-build-1/old.last", "part", 0)
		put(t, p, ".perch-build-2/next.last", "last", time.Hour)
		locked(t, p)
		holds(t, p, "last")
	})
	t.Run("someone's own", func(t *testing.T) {
		p := scratch(t)
		put(t, p, ".perch-build-backup", "mine", 0)
		put(t, p, ".perch-build-7/next.last", "a build's", 0)
		put(t, p, ".perch-build-7/notes", "mine", 0)
		locked(t, p)
		for _, name := range []string{".perch-build-backup", ".perch-build-7/next.last", ".perch-build-7/notes"} {
			if _, err := os.Stat(filepath.Join(menubar(p), name, "main.swift")); err != nil {
				t.Errorf("%s was touched: %v", name, err)
			}
		}
		if _, err := os.Lstat(p.GeneratedDir()); err == nil {
			t.Error("Generated was made from someone's own files")
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("root reads any directory")
		}
		p := scratch(t)
		put(t, p, ".perch-build-1/next.last", "older", time.Hour)
		put(t, p, ".perch-build-2/next.last", "last", 0)
		unreadable := filepath.Join(menubar(p), ".perch-build-2")
		if err := os.Chmod(unreadable, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(unreadable, 0o700) })
		if _, err := p.Lock(t.Context(), func() {}, func(*Leftover) {}); err == nil || !strings.Contains(err.Error(), unreadable) {
			t.Errorf("Lock = %v, want it to name what it cannot read", err)
		}
		if beside, err := os.ReadDir(menubar(p)); err != nil || len(beside) != 2 {
			t.Errorf("menubar/ holds %v, %v, want both directories as they were", beside, err)
		}

		put(t, p, "Generated", "current", 0)
		var left []string
		unlock, err := p.Lock(t.Context(), func() {}, func(l *Leftover) { left = append(left, l.Path) })
		if err != nil {
			t.Fatal(err)
		}
		unlock()
		if !reflect.DeepEqual(left, []string{unreadable}) {
			t.Errorf("reported %v, want %s", left, unreadable)
		}
	})
	t.Run("cannot be cleared away", func(t *testing.T) {
		exchange = func(a, b string) error { return errors.ErrUnsupported }
		t.Cleanup(func() { exchange = files.Exchange })
		p := scratch(t)
		put(t, p, "Generated", "locked", 0)
		if err := syscall.Chflags(filepath.Join(p.GeneratedDir(), "main.swift"), 2); err != nil { // uchg
			t.Skipf("chflags: %v", err)
		}
		var left *Leftover
		if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("new")}}); !errors.As(err, &left) {
			t.Fatalf("WriteGenerated = %v, want a *Leftover", err)
		}
		t.Cleanup(func() { _ = syscall.Chflags(filepath.Join(left.Path, "old.last", "main.swift"), 0) })
		if whole, _ := filepath.Glob(filepath.Join(left.Path, "next.last*")); len(whole) != 0 {
			t.Errorf("%v can still be taken for the last build's", whole)
		}
	})
	// What is there may be a build under way, which nothing keeps out.
	t.Run("no locks", func(t *testing.T) {
		lock = func(context.Context, *os.File, func()) error { return errors.ErrUnsupported }
		t.Cleanup(func() { lock = files.Lock })
		p := scratch(t)
		put(t, p, ".perch-build-1/next.last", "theirs", 0)
		locked(t, p)
		if b, err := os.ReadFile(filepath.Join(menubar(p), ".perch-build-1", "next.last", "main.swift")); err != nil || string(b) != "theirs" {
			t.Errorf("the other build's file = %q, %v, want it left alone", b, err)
		}
	})
}

// Generated/ may be a link: a build takes its place and leaves what it led to.
func TestWriteGeneratedReplacesALinkAndNotItsTarget(t *testing.T) {
	main := []backend.File{{Name: "main.swift", Body: []byte("x")}}
	for name, swap := range map[string]func(a, b string) error{
		"in one step":  files.Exchange,
		"in two steps": func(a, b string) error { return errors.ErrUnsupported },
	} {
		t.Run(name, func(t *testing.T) {
			exchange = swap
			t.Cleanup(func() { exchange = files.Exchange })
			p, target := scratch(t), t.TempDir()
			theirs := filepath.Join(target, "main.swift")
			if err := os.WriteFile(theirs, []byte("theirs"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Dir(p.GeneratedDir()), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, p.GeneratedDir()); err != nil {
				t.Fatal(err)
			}
			if err := p.WriteGenerated(main); err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(filepath.Join(p.GeneratedDir(), "main.swift")); err != nil || string(b) != "x" {
				t.Errorf("main.swift = %q, %v, want this build's", b, err)
			}
			if b, err := os.ReadFile(theirs); err != nil || string(b) != "theirs" {
				t.Errorf("the link's target = %q, %v, want it untouched", b, err)
			}
			if beside, err := os.ReadDir(filepath.Dir(p.GeneratedDir())); err != nil || len(beside) != 1 {
				t.Errorf("menubar/ holds %v, %v, want only Generated", beside, err)
			}
		})
	}
}

// Nothing outside Generated/ is ever overwritten. This is the whole of the
// drift story, so it gets a test rather than a comment.
func TestWriteGeneratedNeverTouchesSources(t *testing.T) {
	p := scratch(t)
	if err := os.MkdirAll(p.SourcesDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	hand := filepath.Join(p.SourcesDir(), "Notifications.swift")
	if err := os.WriteFile(hand, []byte("hand-written"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(hand)
	if err != nil || string(b) != "hand-written" {
		t.Errorf("hand-written source was disturbed: %q %v", b, err)
	}
}

func TestSwiftSourcesCoversBothDirectories(t *testing.T) {
	p := scratch(t)
	if err := os.MkdirAll(p.SourcesDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.SourcesDir(), "Extra.swift"), []byte("//"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("//")}}); err != nil {
		t.Fatal(err)
	}
	got, err := p.SwiftSources()
	if err != nil {
		t.Fatalf("SwiftSources: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d sources, want 2: %v", len(got), got)
	}
}

func TestLoadReportsAMissingSpec(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("want an error when menubar.yaml is absent, got nil")
	}
}

// A menu item's artwork is checked like the status item's: missing, it draws
// nothing, which reads as the item having no icon rather than a missing file.
func TestLoadRefusesAMenuItemIconThatIsNotThere(t *testing.T) {
	root := t.TempDir()
	yaml := "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n" +
		"menu: [{text: Open, icon: {asset: gone}, open: \"https://example.com\"}]\n"
	if err := os.WriteFile(filepath.Join(root, "menubar.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "menu[0].icon: no such file") {
		t.Errorf("Load = %v, want menu[0].icon refused", err)
	}
}

// Artwork used in several places is reported at the first, on every build.
func TestLoadReportsMissingArtworkAtItsFirstUse(t *testing.T) {
	p := &Project{Root: t.TempDir()}
	yaml := "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n" +
		"status: [{icon: {asset: gone}}]\n" +
		"menu: [{text: A, icon: {asset: gone}, menu: [{text: B, icon: {asset: gone}}]}, {text: C, icon: {asset: gone}}]\n"
	if err := os.WriteFile(p.SpecPath(), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		if _, err := Load(p.Root); err == nil || !strings.Contains(err.Error(), "status[0].icon: no such file") {
			t.Fatalf("Load = %v, want status[0].icon refused", err)
		}
	}
}

// Bundling copies what is named *.png, and the app draws only what decodes.
// Artwork failing either leaves the status item blank.
func TestLoadRefusesArtworkTheAppCannotDraw(t *testing.T) {
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewGray(image.Rect(0, 0, 36, 36))); err != nil {
		t.Fatal(err)
	}
	good := art.Bytes()
	for name, c := range map[string]struct {
		files map[string][]byte
		want  string
	}{
		"drawable":       {map[string][]byte{"logo.png": good, "logo~dark.png": good}, ""},
		"empty":          {map[string][]byte{"logo.png": nil}, "logo.png is not a usable PNG"},
		"cut short":      {map[string][]byte{"logo.png": good[:len(good)/2]}, "logo.png is not a usable PNG"},
		"empty dark":     {map[string][]byte{"logo.png": good, "logo~dark.png": nil}, "logo~dark.png is not a usable PNG"},
		"uppercase .PNG": {map[string][]byte{"logo.PNG": good}, "no such file"},
	} {
		t.Run(name, func(t *testing.T) {
			p := &Project{Root: t.TempDir()}
			if err := os.MkdirAll(p.IconsDir(), 0o755); err != nil {
				t.Fatal(err)
			}
			for file, body := range c.files {
				if err := os.WriteFile(filepath.Join(p.IconsDir(), file), body, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			yaml := "app: {name: onto, id: dev.onto.menubar, icon: {asset: logo}, interval: 1s}\nmenu: [{text: Quit, quit: true}]\n"
			if err := os.WriteFile(p.SpecPath(), []byte(yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(p.Root)
			if c.want == "" {
				if err != nil {
					t.Errorf("Load = %v, want it accepted", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "app.icon: ") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Load = %v, want app.icon refused with %q", err, c.want)
			}
		})
	}
}

// Every .png is bundled, named by the spec or not, so one that cannot be fails
// the build. A pipe must do that rather than hang it.
func TestLoadRefusesArtworkThatCannotBeBundled(t *testing.T) {
	const symbol, asset = "circle", "{asset: logo}"
	pipe := func(path string) error { return syscall.Mkfifo(path, 0o644) }
	for name, c := range map[string]struct {
		icon string
		put  func(path string) error
		want string
	}{
		"dangling link":    {symbol, func(path string) error { return os.Symlink("moved.png", path) }, "logo.png"},
		"pipe":             {symbol, pipe, "logo.png is not a regular file"},
		"pipe in the spec": {asset, pipe, "logo.png is not a regular file"},
		"link to a pipe": {symbol, func(path string) error {
			return errors.Join(pipe(path+".pipe"), os.Symlink("logo.png.pipe", path))
		}, "logo.png is not a regular file"},
		"directory":        {symbol, func(path string) error { return os.Mkdir(path, 0o755) }, ""},
		"unreferenced bad": {symbol, func(path string) error { return os.WriteFile(path, nil, 0o644) }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := &Project{Root: t.TempDir()}
			yaml := "app: {name: onto, id: dev.onto.menubar, icon: " + c.icon + ", interval: 1s}\nmenu: [{text: Quit, quit: true}]\n"
			if err := os.WriteFile(p.SpecPath(), []byte(yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(p.IconsDir(), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := c.put(filepath.Join(p.IconsDir(), "logo.png")); err != nil {
				t.Fatal(err)
			}
			loaded := make(chan error, 1)
			go func() { _, err := Load(p.Root); loaded <- err }()
			var err error
			select {
			case err = <-loaded:
			case <-time.After(10 * time.Second):
				t.Fatal("Load is still waiting on the artwork")
			}
			if c.want == "" {
				if err != nil {
					t.Errorf("Load = %v, want it accepted", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Load = %v, want it to say %q", err, c.want)
			}
		})
	}
}

// Artwork the bundle goes without is an app that draws nothing in its place, so
// a directory that cannot be listed stops the build.
func TestLoadReportsAnIconsDirectoryItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any directory")
	}
	p := scratch(t)
	if err := os.MkdirAll(p.IconsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p.IconsDir(), 0o311); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p.IconsDir(), 0o755) })
	if _, err := Load(p.Root); err == nil {
		t.Error("Load accepted artwork it could not list")
	}
}

// An asset archive unpacked beside the icons is no artwork, whatever its name.
func TestLoadHoldsEveryIconAndSkipsDirectories(t *testing.T) {
	p := scratch(t)
	if err := os.MkdirAll(filepath.Join(p.IconsDir(), "archive.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.IconsDir(), "o-0.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("o-0.png", filepath.Join(p.IconsDir(), "linked.png")); err != nil {
		t.Fatal(err)
	}
	p, err := Load(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	want := []files.File{{Name: "linked.png", Body: []byte("PNG")}, {Name: "o-0.png", Body: []byte("PNG")}}
	if !reflect.DeepEqual(p.Icons, want) {
		t.Errorf("Icons = %q, want %q", p.Icons, want)
	}
}

// Tested on the names alone, since the usual Mac volume cannot hold such a pair.
func TestIconsDifferingOnlyInCaseAreRefused(t *testing.T) {
	for _, pair := range [][2]string{{"Icons/Logo.png", "Icons/logo.png"}, {"Icons/ΟΣ.png", "Icons/ος.png"}} {
		err := checkDistinct([]string{pair[0], "Icons/other.png", pair[1]})
		if err == nil || !strings.Contains(err.Error(), pair[0]+" and "+pair[1]) {
			t.Errorf("checkDistinct = %v, want both names", err)
		}
	}
	if err := checkDistinct([]string{"Icons/logo.png", "Icons/logo~dark.png"}); err != nil {
		t.Errorf("checkDistinct = %v, want distinct names accepted", err)
	}
}

// Bundling skips a directory, so a spec naming one is told that is what it is.
func TestLoadRefusesAnAssetThatIsADirectory(t *testing.T) {
	p := &Project{Root: t.TempDir()}
	if err := os.MkdirAll(filepath.Join(p.IconsDir(), "logo.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	yaml := "app: {name: onto, id: dev.onto.menubar, icon: {asset: logo}, interval: 1s}\nmenu: [{text: Quit, quit: true}]\n"
	if err := os.WriteFile(p.SpecPath(), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p.Root); err == nil || !strings.Contains(err.Error(), "app.icon: ") || !strings.Contains(err.Error(), "logo.png is a directory") {
		t.Errorf("Load = %v, want app.icon refused as a directory", err)
	}
}

// A menubar/ linked to another checkout's, or to one nested in this project,
// would have a build here replace the Generated/ there. Sharing only Sources/ is
// the way to share Swift.
func TestWriteGeneratedStaysInsideTheProject(t *testing.T) {
	t.Run("another checkout", func(t *testing.T) {
		refusesLinkedMenubar(t, scratch(t), t.TempDir())
	})
	t.Run("nested project", func(t *testing.T) {
		p := scratch(t)
		refusesLinkedMenubar(t, p, filepath.Join(p.Root, "nested"))
	})
}

func refusesLinkedMenubar(t *testing.T, p *Project, otherRoot string) {
	t.Helper()
	main := []backend.File{{Name: "main.swift", Body: []byte("ours")}}
	other := &Project{Root: otherRoot}
	if err := other.WriteGenerated([]backend.File{{Name: "main.swift", Body: []byte("theirs")}}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(other.SourcesDir(), 0o755); err != nil {
		t.Fatal(err)
	}

	menubar := filepath.Dir(p.GeneratedDir())
	if err := os.Symlink(filepath.Dir(other.GeneratedDir()), menubar); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteGenerated(main); err == nil || !strings.Contains(err.Error(), "is a link to") {
		t.Errorf("WriteGenerated = %v, want the link refused", err)
	}
	if b, err := os.ReadFile(filepath.Join(other.GeneratedDir(), "main.swift")); err != nil || string(b) != "theirs" {
		t.Errorf("the other project's main.swift = %q, %v, want it untouched", b, err)
	}

	if err := os.Remove(menubar); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(menubar, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other.SourcesDir(), p.SourcesDir()); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteGenerated(main); err != nil {
		t.Errorf("WriteGenerated with only Sources linked = %v, want it accepted", err)
	}
}
