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

// Ctrl-C is what the user asked for, so it is no build failure, and the site
// there stays.
func TestAStoppedBuildSaysNothing(t *testing.T) {
	tools, out := t.TempDir(), filepath.Join(t.TempDir(), "_site")
	// The build runs go for the usage text it quotes.
	script := "#!/bin/sh\nkill -INT $PPID\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(tools, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+":"+os.Getenv("PATH"))
	var stdout, stderr strings.Builder
	if got := run([]string{"-C", "../..", "-o", out}, &stdout, &stderr); got != 130 || stdout.String()+stderr.String() != "" {
		t.Errorf("status = %d, said %q and %q; want 130 and nothing", got, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("%s: %v, want nothing built", out, err)
	}
}
