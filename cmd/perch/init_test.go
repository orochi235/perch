package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/spec"
)

func TestInitWritesASpecAndItsSchema(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("init"); got != 0 {
		t.Fatalf("status = %d\n%s", got, h.stderr())
	}
	p, err := project.Load(h.dir)
	if err != nil {
		t.Fatalf("the starter does not load: %v", err)
	}
	if name := filepath.Base(h.dir); p.Spec.App.Name != name || p.Spec.App.ID != defaultID(name) {
		t.Errorf("app = %q %q, want the directory's name", p.Spec.App.Name, p.Spec.App.ID)
	}
	if _, err := os.Stat(filepath.Join(h.dir, schemaFile)); err != nil {
		t.Errorf("no schema written: %v", err)
	}
}

func TestInitTakesANameAndAnID(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("init", "-name", "true", "-id", "tech.example.w"); got != 0 {
		t.Fatalf("status = %d\n%s", got, h.stderr())
	}
	p, err := project.Load(h.dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.App.Name != "true" || p.Spec.App.ID != "tech.example.w" {
		t.Errorf("app = %q %q", p.Spec.App.Name, p.Spec.App.ID)
	}
}

func TestInitRefusesToOverwriteASpec(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("init"); got != 1 || !strings.Contains(h.stderr(), "already exists") {
		t.Errorf("status = %d, stderr = %q", got, h.stderr())
	}
	if body, _ := os.ReadFile(filepath.Join(h.dir, project.SpecFile)); string(body) != exampleSpec {
		t.Error("init changed an existing menubar.yaml")
	}
}

func TestInitRefusesANameTheSpecRefuses(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("init", "-name", ".hidden"); got != 1 || !strings.Contains(h.stderr(), "-name or -id") {
		t.Errorf("status = %d, stderr = %q", got, h.stderr())
	}
	if _, err := os.Stat(filepath.Join(h.dir, project.SpecFile)); err == nil {
		t.Error("init wrote a spec it refused")
	}
}

// A name is literal text, but a menu item's text: is a template.
func TestInitKeepsBracesInANameLiteral(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("init", "-name", "Widget {{draft}}"); got != 0 {
		t.Fatalf("status = %d\n%s", got, h.stderr())
	}
	if got := h.run("build"); got != 0 {
		t.Fatalf("the starter does not build: %d\n%s", got, h.stderr())
	}
	p, err := project.Load(h.dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.App.Name != "Widget {{draft}}" {
		t.Errorf("app.name = %q", p.Spec.App.Name)
	}
}

// A directory's name may hold a line break, and the starter's first comment
// names the app.
func TestInitTakesANameOfTwoLines(t *testing.T) {
	h := newHarness(t, "")
	h.dir = filepath.Join(h.dir, "Dashboard\nLocal")
	if err := os.Mkdir(h.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := h.run("init"); got != 0 {
		t.Fatalf("status = %d\n%s", got, h.stderr())
	}
	p, err := project.Load(h.dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.App.Name != "Dashboard\nLocal" {
		t.Errorf("app.name = %q", p.Spec.App.Name)
	}
}

// Only one of several inits at once may write the spec, and the rest have to
// say they did not.
func TestInitsAtOnceWriteOneSpec(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir) // each -C moves the whole process; this moves it back
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	status := make([]int, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status[i] = run([]string{"init", "-C", dir, "-name", name}, &env{out: io.Discard, err: io.Discard})
		}()
	}
	wg.Wait()
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range names {
		if won := name == p.Spec.App.Name; (status[i] == 0) != won {
			t.Errorf("init -name %s: status = %d, and the spec is %s's", name, status[i], p.Spec.App.Name)
		}
	}
}

// A link that leads nowhere is still the project's spec, one yet to be put back.
func TestInitRefusesABrokenSpecLinkBeforeWritingAnything(t *testing.T) {
	h := newHarness(t, "")
	if err := os.Symlink("local.yaml", filepath.Join(h.dir, project.SpecFile)); err != nil {
		t.Fatal(err)
	}
	if got := h.run("init"); got != 1 || !strings.Contains(h.stderr(), "already exists") {
		t.Errorf("status = %d, stderr = %q, want a refusal", got, h.stderr())
	}
	if left, err := os.ReadDir(h.dir); err != nil || len(left) != 1 {
		t.Errorf("the project holds %v, %v; want only the link", left, err)
	}
}

// A schema that is there may be customized, or shared through a link.
func TestInitKeepsASchemaThatIsThere(t *testing.T) {
	for _, linked := range []bool{false, true} {
		h := newHarness(t, "")
		path := schemaFile
		if linked {
			path = "shared/mine.json"
		}
		h.write(path, "{}")
		if linked {
			if err := os.Symlink(path, filepath.Join(h.dir, schemaFile)); err != nil {
				t.Fatal(err)
			}
		}
		if got := h.run("init"); got != 0 || !strings.Contains(h.stdout(), "perch schema -o "+schemaFile) {
			t.Errorf("linked %v: status = %d, stdout = %q, stderr = %q, want it to say how to refresh the schema", linked, got, h.stdout(), h.stderr())
		}
		if body, err := os.ReadFile(filepath.Join(h.dir, path)); err != nil || string(body) != "{}" {
			t.Errorf("linked %v: the schema is now %.60q, %v", linked, body, err)
		}
		if _, err := project.Load(h.dir); err != nil {
			t.Errorf("linked %v: %v", linked, err)
		}
	}
}

// Written through, this link would leave JSON Schema where the spec goes.
func TestInitRefusesASchemaLinkThatLeadsNowhere(t *testing.T) {
	h := newHarness(t, "")
	if err := os.Symlink(project.SpecFile, filepath.Join(h.dir, schemaFile)); err != nil {
		t.Fatal(err)
	}
	if got := h.run("init"); got != 1 || !strings.Contains(h.stderr(), schemaFile) {
		t.Errorf("status = %d, stderr = %q, want it to name the link", got, h.stderr())
	}
	if left, err := os.ReadDir(h.dir); err != nil || len(left) != 1 {
		t.Errorf("the project holds %v, %v; want only the link", left, err)
	}
}

// The starter's first line sends the editor to the schema.
func TestInitRefusesASchemaTheEditorCannotRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	for _, linked := range []bool{false, true} {
		h := newHarness(t, "")
		path := schemaFile
		if linked {
			path = "shared/mine.json"
		}
		h.write(path, "{}")
		if linked {
			if err := os.Symlink(path, filepath.Join(h.dir, schemaFile)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chmod(filepath.Join(h.dir, path), 0); err != nil {
			t.Fatal(err)
		}
		if got := h.run("init"); got != 1 || !strings.Contains(h.stderr(), schemaFile) {
			t.Errorf("linked %v: status = %d, stderr = %q, want it to name the schema", linked, got, h.stderr())
		}
		if _, err := os.Lstat(filepath.Join(h.dir, project.SpecFile)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("linked %v: init wrote a spec: %v", linked, err)
		}
	}
}

// What another program puts there after the first look is judged as if it had
// been there all along.
func TestInitJudgesASchemaThatAppearsMeanwhile(t *testing.T) {
	move := moveNew
	t.Cleanup(func() { moveNew = move })
	for name, c := range map[string]struct {
		appear func(path string) error
		status int
	}{
		"a schema":    {func(path string) error { return os.WriteFile(path, []byte("{}"), 0o644) }, 0},
		"a directory": {func(path string) error { return os.Mkdir(path, 0o755) }, 1},
	} {
		h := newHarness(t, "")
		moveNew = func(staged, path string) error {
			if filepath.Base(path) == schemaFile {
				if err := c.appear(path); err != nil {
					t.Fatal(err)
				}
			}
			return move(staged, path)
		}
		if got := h.run("init"); got != c.status {
			t.Errorf("%s: status = %d, want %d; stderr = %q", name, got, c.status, h.stderr())
		}
		if _, err := os.Lstat(filepath.Join(h.dir, project.SpecFile)); (err == nil) != (c.status == 0) {
			t.Errorf("%s: the spec: %v", name, err)
		}
	}
}

func TestInitCanBeRetriedAfterTheSchemaFails(t *testing.T) {
	h := newHarness(t, "")
	blocker := filepath.Join(h.dir, schemaFile)
	if err := os.Mkdir(blocker, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := h.run("init"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if got := h.run("init"); got != 0 {
		t.Errorf("retry: status = %d\n%s", got, h.stderr())
	}
}

// Another init, or a retry after Ctrl-C, takes what is at a file's own name for
// the whole of it.
func TestInitShowsEachFileOnlyOnceItIsWhole(t *testing.T) {
	move := moveNew
	t.Cleanup(func() { moveNew = move })
	h := newHarness(t, "")
	var moved []string
	stop := true
	moveNew = func(staged, path string) error {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was there before its text was: %v", path, err)
		}
		body, err := os.ReadFile(staged)
		if err != nil || len(body) == 0 || body[len(body)-1] != '\n' {
			t.Errorf("staged for %s: %d bytes, %v", path, len(body), err)
		}
		moved = append(moved, filepath.Base(path))
		if stop {
			interrupt(t)
			time.Sleep(200 * time.Millisecond)
		}
		return move(staged, path)
	}
	if got := h.run("init"); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if left, err := os.ReadDir(h.dir); err != nil || len(left) != 1 || left[0].Name() != schemaFile {
		t.Errorf("a stopped init left %v, %v; want only the schema", left, err)
	}
	stop = false
	if got := h.run("init"); got != 0 {
		t.Fatalf("retry: status = %d\n%s", got, h.stderr())
	}
	if want := []string{schemaFile, project.SpecFile}; !slices.Equal(moved, want) {
		t.Errorf("wrote %v, want %v", moved, want)
	}
}

// Every way of putting a file in place: on a volume that can rename without
// replacing, on one that can only link, and on one, as FAT is, that can do neither.
func TestWriteNewReplacesNothing(t *testing.T) {
	move, link := moveNew, linkNew
	t.Cleanup(func() { moveNew, linkNew = move, link })
	cannot := func(string, string) error { return errors.ErrUnsupported }
	for name, with := range map[string][2]func(string, string) error{
		"moved":   {move, link},
		"linked":  {cannot, link},
		"renamed": {cannot, cannot},
	} {
		t.Run(name, func(t *testing.T) {
			moveNew, linkNew = with[0], with[1]
			dir := t.TempDir()
			path, link := filepath.Join(dir, "new"), filepath.Join(dir, "link")
			if err := errors.Join(writeNew(path, []byte("mine"), io.Discard), os.Symlink("nowhere", link)); err != nil {
				t.Fatal(err)
			}
			for _, taken := range []string{path, link} {
				if err := writeNew(taken, []byte("theirs"), io.Discard); !errors.Is(err, os.ErrExist) {
					t.Errorf("over %s: %v, want os.ErrExist", taken, err)
				}
			}
			if body, err := os.ReadFile(path); err != nil || string(body) != "mine" {
				t.Errorf("the file holds %q, %v", body, err)
			}
			if info, err := os.Stat(path); err != nil || info.Mode() != 0o644 {
				t.Errorf("the file is %v, %v; want mode 0644", info.Mode(), err)
			}
			if left, err := os.ReadDir(dir); err != nil || len(left) != 2 {
				t.Errorf("the directory holds %v, %v; want the file and the link", left, err)
			}
		})
	}
}

// A spec in place blocks a retry, so a spare copy that cannot be deleted does not
// fail the init that wrote it.
func TestInitReportsAStagedCopyItCannotDelete(t *testing.T) {
	move, link := moveNew, linkNew
	t.Cleanup(func() { moveNew, linkNew = move, link })
	h := newHarness(t, "")
	moveNew = func(string, string) error { return errors.ErrUnsupported }
	linkNew = func(staged, path string) error {
		// The copy is gone and a full directory has its name, which Remove refuses.
		if err := link(staged, path); err != nil {
			return err
		}
		return errors.Join(os.Remove(staged), os.MkdirAll(filepath.Join(staged, "x"), 0o755))
	}
	if got := h.run("init"); got != 0 || !strings.Contains(h.stdout(), ".perch-init-") {
		t.Errorf("status = %d, stdout = %q, stderr = %q, want it to say where the copy is", got, h.stdout(), h.stderr())
	}
	if _, err := project.Load(h.dir); err != nil {
		t.Error(err)
	}
}

func TestDefaultIDIsABundleID(t *testing.T) {
	seen := map[string]string{}
	for name, want := range map[string]string{
		"brick-icons": "dev.brick-icons.menubar",
		"My Widget":   "dev.my-widget.menubar",
		"__":          "dev.app.menubar",
		"Bob’s":       "dev.bob-s.menubar",
		// Letters an id cannot hold still tell two apps apart.
		"天気":     "dev.app-H.menubar",
		"時計":     "dev.app-H.menubar",
		"天気-app": "dev.app-H.menubar",
		"時計-app": "dev.app-H.menubar",
		"Café":   "dev.caf-H.menubar",
		"🚀":      "dev.app-H.menubar",
	} {
		got := defaultID(name)
		if regexp.MustCompile(`-[0-9a-f]{8}\.menubar$`).ReplaceAllString(got, "-H.menubar") != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
		if seen[got] != "" {
			t.Errorf("%q and %q are both %s", seen[got], name, got)
		}
		seen[got] = name
		if _, err := spec.Parse([]byte(fmt.Sprintf("app: {name: x, id: %s, icon: circle, interval: 5s}\nmenu: [{text: x}]\n", got))); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
}
