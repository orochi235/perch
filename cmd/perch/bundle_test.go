package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Missing artwork is ordinary, but a link that leads nowhere is artwork the
// author meant, and building without it gives the app a generic Dock tile.
func TestABrokenAppIconLinkFailsTheBuild(t *testing.T) {
	for _, cmd := range []string{"run", "install"} {
		for _, target := range []string{"AppIcon.png", "moved.png"} {
			h := newHarness(t, exampleSpec)
			h.write("menubar/Sources/Extra.swift", "")
			if err := os.Symlink(target, filepath.Join(h.dir, "menubar", "AppIcon.png")); err != nil {
				t.Fatal(err)
			}
			if got := h.run(cmd); got != 1 || !strings.Contains(h.stderr(), "AppIcon.png") {
				t.Errorf("%s with a link to %s: status = %d, stderr = %q, want it to name the artwork", cmd, target, got, h.stderr())
			}
		}
	}
}

// Opening a pipe nothing writes to would hang the build.
func TestAPipeForAnAppIconFailsBeforeTheCompile(t *testing.T) {
	for _, linked := range []bool{false, true} {
		h := newHarness(t, exampleSpec)
		h.write("menubar/Sources/Extra.swift", "")
		icon := filepath.Join(h.dir, "menubar", "AppIcon.png")
		pipe := icon
		if linked {
			pipe = filepath.Join(h.dir, "pipe")
			if err := os.Symlink(pipe, icon); err != nil {
				t.Fatal(err)
			}
		}
		if err := syscall.Mkfifo(pipe, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := h.run("run"); got != 1 || !strings.Contains(h.stderr(), "not a regular file") {
			t.Errorf("linked %v: status = %d, stderr = %q, want a refusal", linked, got, h.stderr())
		}
		if len(h.sources) != 0 {
			t.Errorf("linked %v: compiled %v first", linked, h.sources)
		}
	}
}
