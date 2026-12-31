package preview

import (
	"context"
	"errors"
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
	frames, err := r.Render(t.Context(), s, []State{{Name: "x"}})
	if err != nil || len(frames) != 1 {
		t.Fatalf("Render = %+v, %v; want one frame", frames, err)
	}
	return frames[0].State
}

// entryName is the name the cache keeps s's preview under.
func entryName(t *testing.T, s *spec.Spec) string {
	t.Helper()
	files, err := swiftappkit.New().EmitPreview(s)
	if err != nil {
		t.Fatal(err)
	}
	return sourceHash(files)
}

func TestACachedPreviewThatCannotRunIsCompiledAgain(t *testing.T) {
	s := parse(t, cachedDoc)
	for name, body := range map[string]string{
		"not executable code": "\x00\x01\x02",
		// Starting it fails as starting a file deleted since the lookup does.
		"gone by the time it starts": "#!/nonexistent/interpreter\n",
		"killed by a signal":         "#!/bin/sh\nkill -KILL $$\n",
	} {
		t.Run(name, func(t *testing.T) {
			compiles := fakeSwiftc(t)
			r := Renderer{CacheDir: t.TempDir()}
			if err := os.WriteFile(filepath.Join(r.CacheDir, entryName(t, s)), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if got := renderCached(t, r, s); got != "fresh" {
					t.Errorf("shows %q, want fresh", got)
				}
			}
			if n := compiles(); n != 1 {
				t.Errorf("compiled %d times, want the entry replaced after 1", n)
			}
		})
	}
}

func TestACachedPreviewThatFailsIsNotCompiledAgain(t *testing.T) {
	compiles := fakeSwiftc(t)
	s := parse(t, cachedDoc)
	r := Renderer{CacheDir: t.TempDir()}
	body := "#!/bin/sh\necho unreadable states >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(r.CacheDir, entryName(t, s)), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := r.Render(t.Context(), s, nil)
	if err == nil || !strings.Contains(err.Error(), "unreadable states") || compiles() != 0 {
		t.Errorf("err = %v after %d compiles, want the preview's own failure and none", err, compiles())
	}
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

// Joined to ".", an entry is a bare name, which exec looks for on PATH.
func TestACacheInTheWorkingDirectoryIsReused(t *testing.T) {
	compiles := fakeSwiftc(t)
	s := parse(t, cachedDoc)
	t.Chdir(t.TempDir())
	for range 2 {
		if got := renderCached(t, Renderer{CacheDir: "."}, s); got != "fresh" {
			t.Errorf("shows %q, want fresh", got)
		}
	}
	if n := compiles(); n != 1 {
		t.Errorf("compiled %d times, want 1", n)
	}
}

func TestTheCacheDropsOnlyWhatHasGoneUnused(t *testing.T) {
	s := parse(t, cachedDoc)
	r := Renderer{CacheDir: t.TempDir()}
	aged := func(name string, age time.Duration) string {
		path := filepath.Join(r.CacheDir, name)
		if err := os.WriteFile(path, []byte(showing("cached")), 0o755); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		return path
	}
	used := aged(entryName(t, s), 2*keepUnused)
	recent := aged(strings.Repeat("a", 32), keepUnused/2)
	foreign := aged("build.log", 2*keepUnused)
	unused := aged(strings.Repeat("b", 32), 2*keepUnused)
	abandoned := aged(strings.Repeat("c", 32)+stagingInfix+"123", 2*keepUnused)

	if got := renderCached(t, r, s); got != "cached" {
		t.Fatalf("shows %q, want the cached preview", got)
	}
	for _, kept := range []string{used, recent, foreign} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s was deleted: %v", filepath.Base(kept), err)
		}
	}
	for _, stale := range []string{unused, abandoned} {
		if _, err := os.Stat(stale); !os.IsNotExist(err) {
			t.Errorf("%s, unused for %v, is still there: %v", filepath.Base(stale), 2*keepUnused, err)
		}
	}
}

// A preview killed by the stop looks like one the cache cannot run.
func TestStoppingACachedPreviewCompilesNothing(t *testing.T) {
	compiles := fakeSwiftc(t)
	s := parse(t, cachedDoc)
	r := Renderer{CacheDir: t.TempDir()}
	started := filepath.Join(t.TempDir(), "started")
	body := "#!/bin/sh\ntouch '" + started + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(r.CacheDir, entryName(t, s)), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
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
	if _, err := r.Render(ctx, s, nil); err != why || compiles() != 0 {
		t.Errorf("err = %v after %d compiles, want the stop and none", err, compiles())
	}
}
