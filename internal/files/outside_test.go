package files

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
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

// The system refuses these before it reads the "..", so a build must not go on
// to the directory they would name without it.
func TestResolveStepsOnlyThroughDirectories(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "docs"), 0o755), os.Symlink("README.md", filepath.Join(dir, "link"))); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/README.md/../_site", "/README.md/./_site", "/README.md/", "/README.md/_site", "/link/.."} {
		if got, err := Resolve(dir + path); !errors.Is(err, syscall.ENOTDIR) {
			t.Errorf("Resolve(%s) = %s, %v, want it refused: README.md is no directory", path, got, err)
		}
	}
	for path, want := range map[string]string{"/docs/../_site": "/_site", "/docs//./": "/docs", "/absent/../_site": "/_site"} {
		if got, err := Resolve(dir + path); err != nil || got != dir+want {
			t.Errorf("Resolve(%s) = %s, %v, want %s", path, got, err, dir+want)
		}
	}
}

// What is not there yet is made below the closest directory that is, so a link to
// that one decides, whether or not the rest is there.
func TestOutsideFollowsLinksAboveAMissingPath(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, shared := filepath.Join(parent, "repo"), filepath.Join(parent, "shared")
	for _, dir := range []string{shared, filepath.Join(root, "inside")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{"out": shared, "in": "inside"} {
		if err := os.Symlink(to, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]string{
		"out/templates":     filepath.Join(shared, "templates"),
		"out/a/b/templates": filepath.Join(shared, "a", "b", "templates"),
		"in/templates":      "",
		"templates":         "",
	} {
		target, outside, err := Outside(root, filepath.Join(root, path))
		if err != nil || outside != (want != "") || outside && target != want {
			t.Errorf("Outside(%s) = %s, %v, %v, want %q", path, target, outside, err, want)
		}
	}
	unmade := filepath.Join(parent, "later")
	if _, outside, err := Outside(unmade, filepath.Join(unmade, "templates")); outside || err != nil {
		t.Errorf("in a root not made yet: outside = %v, err = %v", outside, err)
	}
}
