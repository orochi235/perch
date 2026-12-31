package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/files"
)

const swept = "dev.onto.menubar"

// plantApp makes an app of id with one file in it to know it by.
func plantApp(t *testing.T, path, id, body string) {
	t.Helper()
	contents := filepath.Join(path, "Contents")
	if err := errors.Join(
		os.MkdirAll(contents, 0o755),
		os.WriteFile(filepath.Join(contents, "body"), []byte(body), 0o644),
		os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(InfoPlist(App{Name: "onto", ID: id, Executable: "onto"})), 0o644),
	); err != nil {
		t.Fatal(err)
	}
}

func plantPlist(t *testing.T, path, label, program string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(AgentPlist(label, program, "/bin", "/")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s holds %v, want %v", filepath.Base(dir), got, want)
	}
}

// A kill runs no cleanup, so the next to take the lock does it, and keeps its
// hands off whatever may still be of use to someone.
func TestLockAgentsSweepsUpAfterKilledInstalls(t *testing.T) {
	setUp := func(t *testing.T) (agents, apps string, lock func()) {
		agents, apps = t.TempDir(), t.TempDir()
		return agents, apps, func() {
			t.Helper()
			unlock, err := LockAgents(t.Context(), filepath.Join(agents, swept+".plist"), apps, swept,
				func() {}, func(err error) { t.Errorf("left: %v", err) })
			if err != nil {
				t.Fatal(err)
			}
			unlock()
		}
	}
	t.Run("dead", func(t *testing.T) {
		agents, apps, lock := setUp(t)
		plantApp(t, filepath.Join(apps, "onto.app"), swept, "installed")
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app.last"), swept, "replaced")
		plantApp(t, filepath.Join(apps, ".perch-old-2", "onto.app"), swept, "removed")
		if err := os.MkdirAll(filepath.Join(apps, ".perch-build-3", "onto.app", "Contents", "MacOS"), 0o755); err != nil {
			t.Fatal(err) // killed during the compile
		}
		plantPlist(t, filepath.Join(agents, swept+".plist"), swept, "/installed")
		plantPlist(t, filepath.Join(agents, ".perch-agent-1"), swept, "/new")
		plantPlist(t, filepath.Join(agents, ".perch-agent-1.last"), swept, "/replaced")
		lock()
		holds(t, apps, "onto.app")
		holds(t, agents, swept+".plist")
	})
	t.Run("at work, kept, or not perch's", func(t *testing.T) {
		agents, apps, lock := setUp(t)
		staged, err := StageBundle(opts(filepath.Join(apps, "onto.app"), stubCompiler("NEW")))
		if err != nil {
			t.Fatal(err)
		}
		defer staged.Discard()
		agent, err := StageAgent(filepath.Join(agents, swept+".plist"), swept, AgentPlist(swept, "/new", "/bin", "/"))
		if err != nil {
			t.Fatal(err)
		}
		defer agent.Discard()
		plantApp(t, filepath.Join(apps, ".perch-kept-1", "onto.app"), swept, "the only copy")
		plantApp(t, filepath.Join(apps, ".perch-build-2", "other.app"), "dev.other", "another app's")
		plantApp(t, filepath.Join(apps, ".perch-build-mine", "onto.app"), swept, "a backup")
		plantPlist(t, filepath.Join(agents, ".perch-agent-2"), "dev.other", "/other")
		lock()
		holds(t, apps, ".perch-kept-1", ".perch-build-2", ".perch-build-mine", filepath.Base(staged.tmp))
		holds(t, agents, ".perch-agent-2", filepath.Base(agent.unused))
		if err := errors.Join(staged.Publish(), agent.Publish()); err != nil {
			t.Errorf("the install under way: %v", err)
		}
	})
	t.Run("the only copy", func(t *testing.T) {
		agents, apps, lock := setUp(t)
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app"), swept, "new")
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app.last"), swept, "earlier")
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app.last2"), swept, "installed")
		plantPlist(t, filepath.Join(agents, ".perch-agent-1"), swept, "/new")
		plantPlist(t, filepath.Join(agents, ".perch-agent-1.last"), swept, "/installed")
		lock()
		holds(t, apps, "onto.app")
		if b, err := os.ReadFile(filepath.Join(apps, "onto.app", "Contents", "body")); err != nil || string(b) != "installed" {
			t.Errorf("the app is %q, %v, want the one that was installed", b, err)
		}
		holds(t, agents, swept+".plist")
		if b, err := os.ReadFile(filepath.Join(agents, swept+".plist")); err != nil || !strings.Contains(string(b), "/installed") {
			t.Errorf("the plist is %q, %v, want the one that was installed", b, err)
		}
	})
	// What is there may be an install under way, which nothing keeps out.
	t.Run("no locks", func(t *testing.T) {
		lockDir = func(_ context.Context, dir string, _ func()) (func(), bool, error) { return func() {}, false, nil }
		t.Cleanup(func() { lockDir = files.LockDir })
		_, apps, lock := setUp(t)
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app"), swept, "new")
		plantApp(t, filepath.Join(apps, ".perch-old-1", "onto.app"), swept, "old")
		lock()
		holds(t, apps, ".perch-build-1", ".perch-old-1")
	})
	t.Run("no locks where the apps are", func(t *testing.T) {
		tryLock = func(*os.File) (bool, error) { return false, errors.ErrUnsupported }
		t.Cleanup(func() { tryLock = files.TryLock })
		_, apps, lock := setUp(t)
		plantApp(t, filepath.Join(apps, ".perch-build-1", "onto.app"), swept, "new")
		lock()
		holds(t, apps, ".perch-build-1")
	})
}

// The user is told where the only copy of an app is, so no sweep may delete it.
func TestAnAppThatCannotBePutBackIsKeptFromTheSweep(t *testing.T) {
	apps := t.TempDir()
	dest := filepath.Join(apps, "onto.app")
	if err := BuildBundle(opts(dest, stubCompiler("OLD"))); err != nil {
		t.Fatal(err)
	}
	o := opts(dest, stubCompiler("NEW"))
	t.Cleanup(func() { exchange = files.Exchange })
	o.Commit = func() error {
		exchange = func(a, b string) error { return errors.New("no more") }
		return errors.New("no plist")
	}
	err := BuildBundle(o)
	kept, _ := filepath.Glob(filepath.Join(apps, keptPrefix+"*", "onto.app"))
	if err == nil || len(kept) != 1 || !strings.Contains(err.Error(), kept[0]) {
		t.Fatalf("BuildBundle = %v with %v kept, want it to say where the old app is", err, kept)
	}
	if b, err := os.ReadFile(filepath.Join(kept[0], "Contents", "MacOS", "onto")); err != nil || string(b) != "OLD" {
		t.Errorf("kept %q, %v, want the old app", b, err)
	}
}
