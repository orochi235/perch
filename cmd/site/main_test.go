package main

import (
	"bufio"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAStrayArgumentFailsWithoutBuilding(t *testing.T) {
	t.Chdir(t.TempDir())
	var stderr strings.Builder
	if got := run([]string{"extra", "-o", "elsewhere"}, io.Discard, &stderr); got != 2 {
		t.Errorf("status = %d, want 2", got)
	}
	if !strings.Contains(stderr.String(), "unexpected argument: extra") {
		t.Errorf("stderr = %q, want it to name the argument", stderr.String())
	}
}

func TestServingOnAPortTheSystemPicksPrintsAnAddressThatAnswers(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.txt"), []byte("perch"), 0o644); err != nil {
		t.Fatal(err)
	}
	// lo0's own link-local address is one whose URL needs its zone escaped.
	for _, addr := range []string{"127.0.0.1:0", "[fe80::1%lo0]:0"} {
		r, w := io.Pipe()
		go func() { w.CloseWithError(serveDir(dir, "_site", addr, w)) }()
		line, err := bufio.NewReader(r).ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		_, url, _ := strings.Cut(strings.TrimSpace(line), " on ")
		resp, err := http.Get(url + "/page.txt")
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		defer resp.Body.Close()
		if body, err := io.ReadAll(resp.Body); err != nil || string(body) != "perch" {
			t.Errorf("GET %s = %q, %v; want the file served", url, body, err)
		}
	}
}

// A build checks, replaces and serves one directory, the one the system finds
// at -o, whatever links the path goes through.
func TestTheOutputPathIsResolvedAsTheSystemDoes(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"here", "far/child"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "far/child"), filepath.Join(root, "here/link")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "here"))
	for out, want := range map[string]string{
		"_site":                    "here/_site",
		"_site/":                   "here/_site",
		"link/../preview":          "far/preview",
		root + "/here/link/../new": "far/new",
		"link/../no/such/preview":  "far/no/such/preview",
		"link":                     "here/link",
		"link/":                    "here/link",
		"link/.":                   "far/child",
		"link/..":                  "far",
		".":                        "here",
		"..":                       "",
	} {
		if got, err := resolveOut(out); err != nil || got != filepath.Join(root, want) {
			t.Errorf("resolveOut(%q) = %q, %v; want %q", out, got, err, filepath.Join(root, want))
		}
	}
}
