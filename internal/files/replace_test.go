package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// What was at the path is the caller's to delete, so it has to be where Replace
// says, on a volume that can exchange two files and on one that cannot.
func TestReplaceSaysWhereTheOldOneIs(t *testing.T) {
	for name, exchange := range map[string]func(a, b string) error{
		"in one step":  Exchange,
		"in two steps": func(a, b string) error { return errors.ErrUnsupported },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			next, path := filepath.Join(dir, "next"), filepath.Join(dir, "path")
			for _, was := range []string{"", "first"} {
				body := was + "+"
				if err := os.WriteFile(next, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
				if was != "" {
					if err := os.WriteFile(path, []byte(was), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				old, err := Replace(next, path, exchange)
				if err != nil {
					t.Fatal(err)
				}
				if b, err := os.ReadFile(path); err != nil || string(b) != body {
					t.Errorf("path holds %q, %v, want %q", b, err, body)
				}
				if was == "" {
					if old != "" {
						t.Errorf("old = %s, want none", old)
					}
				} else if b, err := os.ReadFile(old); err != nil || string(b) != was {
					t.Errorf("old holds %q, %v, want %q", b, err, was)
				}
			}
			// A next that is not there replaces nothing.
			if old, err := Replace(filepath.Join(dir, "gone"), path, exchange); err == nil || old != "" {
				t.Errorf("Replace = %q, %v, want an error and nothing moved", old, err)
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "first+" {
				t.Errorf("path holds %q, %v after a failure", b, err)
			}
		})
	}
}
