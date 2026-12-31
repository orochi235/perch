package swiftappkit

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// TestGolden pins YAML in against Swift out. TestEmittedSwiftTypechecks is its
// necessary companion: a golden alone stays green while emitting Swift that
// does not compile.
func TestGolden(t *testing.T) {
	for name, doc := range map[string]string{
		"minimal":       minimal,
		"design-doc":    designDocExample,
		"every-feature": everyFeature,
		"states":        states,
		"launchagent":   launchAgent,
		"window":        windowDoc,
		"quit":          quitDoc,
		"templates":     templatesDoc,
		"field":         fieldDoc,
		"badges":        badgesDoc,
		"look":          lookDoc,
	} {
		t.Run(name, func(t *testing.T) {
			s, err := spec.Parse([]byte(doc))
			if err != nil {
				t.Fatalf("spec.Parse: %v", err)
			}
			files, err := New().Emit(s)
			if err != nil {
				t.Fatalf("Emit: %v", err)
			}
			for _, f := range files {
				if fixedFile(f.Name) {
					continue // fixed, not generated from the spec
				}
				path := filepath.Join("testdata", name, f.Name)
				if *update {
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, f.Body, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("%v (run go test ./... -update to create it)", err)
				}
				if string(f.Body) != string(want) {
					t.Errorf("%s differs from its golden; run go test ./... -update to see the change", path)
				}
			}
		})
	}
}

// fixedFile is a runtime file every app or option ships unchanged, so it has no
// golden copy: it is not generated from the spec.
func fixedFile(name string) bool {
	if name == emittedName("Window.swift") || name == emittedName("Hotkey.swift") || name == emittedName("WindowHotkey.swift") {
		return true
	}
	for _, f := range runtimeFiles() {
		if emittedName(f.Name) == name {
			return true
		}
	}
	return false
}
