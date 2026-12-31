package install

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/files"
)

// Finder and other tools take no lock of perch's, so what is replaced can be
// something put there after the last look at it. It goes back, and nothing of
// this install stays.
func TestWhatLandsAsAPlistIsPublishedGoesBack(t *testing.T) {
	for name, swap := range map[string]func(a, b string) error{
		"in one step":  files.Exchange,
		"in two steps": func(a, b string) error { return errors.ErrUnsupported },
	} {
		for what, put := range map[string]func(path string) error{
			"another agent": func(path string) error {
				return os.WriteFile(path, []byte(AgentPlist("dev.Onto.menubar", "/bin/true", "/bin", "/")), 0o644)
			},
			"a directory": func(path string) error {
				return errors.Join(os.Remove(path), os.MkdirAll(filepath.Join(path, "kept"), 0o755))
			},
		} {
			t.Run(what+" "+name, func(t *testing.T) {
				t.Cleanup(func() { exchange = files.Exchange })
				path := filepath.Join(t.TempDir(), "dev.onto.menubar.plist")
				mine := AgentPlist("dev.onto.menubar", "/bin/sh", "/bin", "/")
				if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
					t.Fatal(err)
				}
				agent, err := StageAgent(path, "dev.onto.menubar", mine)
				if err != nil {
					t.Fatal(err)
				}
				var theirs os.FileInfo
				exchange = func(a, b string) error {
					exchange = swap
					err := put(path)
					theirs, _ = os.Lstat(path)
					return errors.Join(err, swap(a, b))
				}
				if err := agent.Publish(); err == nil || !strings.Contains(err.Error(), path+" is ") {
					t.Errorf("Publish = %v, want it to say what is there", err)
				}
				agent.Discard()
				if now, err := os.Lstat(path); err != nil || !os.SameFile(now, theirs) {
					t.Errorf("what was there is gone: %v", err)
				}
				wantOnly(t, path)
			})
		}
	}
}

// The new app can be replaced in turn before its plist fails to follow it, and
// what is taken out again is then not this install's to delete.
func TestAnAppThatLandsBeforeAnInstallIsUndoneStays(t *testing.T) {
	for name, over := range map[string]bool{"first install": false, "reinstall": true} {
		t.Run(name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "onto.app")
			if over {
				if err := BuildBundle(opts(dest, stubCompiler("OLD"))); err != nil {
					t.Fatal(err)
				}
			}
			other := opts(dest, stubCompiler("THEIRS"))
			other.App.ID = "dev.other.menubar"
			o := opts(dest, stubCompiler("MINE"))
			o.Commit = func() error {
				return errors.Join(errors.New("no plist"), os.RemoveAll(dest), BuildBundle(other))
			}
			if err := BuildBundle(o); err == nil || !strings.Contains(err.Error(), "no plist") {
				t.Errorf("BuildBundle = %v, want the failed commit", err)
			}
			if b, err := os.ReadFile(filepath.Join(dest, "Contents", "MacOS", "onto")); err != nil || string(b) != "THEIRS" {
				t.Errorf("installed = %q, %v, want the other app", b, err)
			}
		})
	}
}

// The same goes for an app about to be removed: Finder can have put another
// there since it was checked.
func TestRemoveBundlePutsAnotherAppBack(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	other := opts(dest, stubCompiler("THEIRS"))
	other.App.ID = "dev.other.menubar"
	if err := BuildBundle(other); err != nil {
		t.Fatal(err)
	}
	if err := RemoveBundle(dest, "dev.onto.menubar"); err == nil || !strings.Contains(err.Error(), "belongs to dev.other.menubar") {
		t.Errorf("RemoveBundle = %v, want a refusal", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "Contents", "MacOS", "onto")); err != nil {
		t.Errorf("the other app is gone: %v", err)
	}
	wantOnly(t, dest)
}
