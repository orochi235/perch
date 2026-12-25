package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/orochi235/perch/v2/internal/project"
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

func TestDefaultIDIsABundleID(t *testing.T) {
	for name, want := range map[string]string{
		"brick-icons": "dev.brick-icons.menubar",
		"My Widget":   "dev.my-widget.menubar",
		"__":          "dev.app.menubar",
	} {
		if got := defaultID(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}
