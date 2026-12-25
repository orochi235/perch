package files

import (
	"os"
	"path/filepath"
	"testing"
)

// The volume decides whether two spellings are one directory, so a link that
// spells the project's directory in another case has not left it.
func TestOutsideComparesDirectoriesNotSpellings(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "PerchWidget")
	for _, dir := range []string{root, root + "-old"} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "shared.yaml"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		dir     string
		outside bool
	}{
		"same spelling":                {"PerchWidget", false},
		"another case":                 {"perchwidget", false},
		"a sibling sharing its prefix": {"PerchWidget-old", true},
	} {
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(parent, c.dir, "shared.yaml")
			if _, err := os.Stat(target); err != nil {
				t.Skip("this volume tells case apart")
			}
			link := filepath.Join(root, "link.yaml")
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			defer os.Remove(link)
			if got, outside, err := Outside(root, link); outside != c.outside || err != nil {
				t.Errorf("Outside = %s, %v, %v, want outside = %v", got, outside, err, c.outside)
			}
		})
	}
}
