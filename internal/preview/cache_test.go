package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/spec"
)

const cachedDoc = "app: {name: w, id: dev.example.w, icon: circle, interval: 10s}\nmenu:\n  - {text: Quit, quit: true}\n"

// fakeSwiftc puts a swiftc on PATH that compiles anything to a preview showing
// one frame named fresh, and returns how many times it has run.
func fakeSwiftc(t *testing.T) (compiles func() int) {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	script := "#!/bin/sh\necho x >>'" + log + "'\ncat >\"$2\" <<'END'\n" + showing("fresh") + "END\nchmod 755 \"$2\"\n"
	if err := os.WriteFile(filepath.Join(bin, "swiftc"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		b, _ := os.ReadFile(log)
		return strings.Count(string(b), "x")
	}
}

// showing is a preview that prints one frame of the state named.
func showing(state string) string {
	return "#!/bin/sh\ncat >/dev/null\necho '[{\"state\": \"" + state + "\"}]'\n"
}

func renderCached(t *testing.T, r Renderer, s *spec.Spec) string {
	t.Helper()
	frames, err := r.Render(s, []State{{Name: "x"}})
	if err != nil || len(frames) != 1 {
		t.Fatalf("Render = %+v, %v; want one frame", frames, err)
	}
	return frames[0].State
}

func TestACompiledPreviewIsCachedWhole(t *testing.T) {
	compiles := fakeSwiftc(t)
	s := parse(t, cachedDoc)
	r := Renderer{CacheDir: filepath.Join(t.TempDir(), "new")}
	for range 2 {
		if got := renderCached(t, r, s); got != "fresh" {
			t.Errorf("shows %q, want fresh", got)
		}
	}
	if n := compiles(); n != 1 {
		t.Errorf("compiled %d times, want 1", n)
	}
	entries, err := os.ReadDir(r.CacheDir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the cache holds %v, %v; want the one entry", entries, err)
	}
}

func TestTheCacheDropsOnlyWhatHasGoneUnused(t *testing.T) {
	s := parse(t, cachedDoc)
	files, err := swiftappkit.New().EmitPreview(s)
	if err != nil {
		t.Fatal(err)
	}
	r := Renderer{CacheDir: t.TempDir()}
	aged := func(name string, age time.Duration) string {
		path := filepath.Join(r.CacheDir, name)
		if err := os.WriteFile(path, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		return path
	}
	used := aged(sourceHash(files), 2*keepUnused)
	recent := aged("recent", keepUnused/2)
	unused := aged("unused", 2*keepUnused)

	if got, _, err := r.binary(s); err != nil || got != used {
		t.Fatalf("binary = %s, %v; want the cached %s", got, err, used)
	}
	r.prune()
	for _, kept := range []string{used, recent} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s was deleted: %v", filepath.Base(kept), err)
		}
	}
	if _, err := os.Stat(unused); !os.IsNotExist(err) {
		t.Errorf("an entry unused for %v is still there: %v", 2*keepUnused, err)
	}
}
