package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPlaceReplacesNothing(t *testing.T) {
	unsupported := func(_, _ string) error { return errors.ErrUnsupported }
	for volume, lacks := range map[string]struct{ moveNew, link func(a, b string) error }{
		"every move":    {moveNew, link},
		"links":         {unsupported, link},
		"plain renames": {unsupported, unsupported},
	} {
		t.Run(volume, func(t *testing.T) {
			wasMove, wasLink := moveNew, link
			moveNew, link = lacks.moveNew, lacks.link
			defer func() { moveNew, link = wasMove, wasLink }()

			dir := t.TempDir()
			at := func(name string) string { return filepath.Join(dir, name) }
			err := errors.Join(
				os.WriteFile(at("file"), []byte("mine"), 0o644),
				os.Symlink("file", at("link")),
				os.Mkdir(at("dir"), 0o755),
				os.WriteFile(at("taken"), []byte("theirs"), 0o644),
				os.Symlink("nowhere", at("broken")))
			if err != nil {
				t.Fatal(err)
			}
			for _, old := range []string{"file", "link", "dir"} {
				for _, new := range []string{"taken", "broken"} {
					if err := Place(at(old), at(new)); err == nil || old != "dir" && !errors.Is(err, os.ErrExist) {
						t.Errorf("Place(%s, %s) = %v, want it refused", old, new, err)
					}
				}
			}
			if body, err := os.ReadFile(at("taken")); err != nil || string(body) != "theirs" {
				t.Errorf("the file in the way holds %q, %v", body, err)
			}
			if target, err := os.Readlink(at("broken")); err != nil || target != "nowhere" {
				t.Errorf("the link in the way leads to %q, %v", target, err)
			}

			if err := Place(at("link"), at("link2")); err != nil {
				t.Errorf("a link: %v", err)
			}
			if target, err := os.Readlink(at("link2")); err != nil || target != "file" {
				t.Errorf("the link moved leads to %q, %v", target, err)
			}
			if err := Place(at("file"), at("file2")); err != nil {
				t.Errorf("a file: %v", err)
			}
			if body, err := os.ReadFile(at("file2")); err != nil || string(body) != "mine" {
				t.Errorf("the file moved holds %q, %v", body, err)
			}
			if err := Place(at("dir"), at("dir2")); err != nil {
				t.Errorf("a directory: %v", err)
			}
			for _, old := range []string{"link", "file", "dir"} {
				if _, err := os.Lstat(at(old)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s is still there: %v", old, err)
				}
			}
		})
	}
}
