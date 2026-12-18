package main

import (
	"os"
	"path/filepath"
	"strings"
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
