package main

import (
	"bufio"
	"io"
	"net"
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
	// lo0's own link-local address is one whose URL needs its zone escaped, and one
	// that stands for every interface is no address to open.
	for addr, host := range map[string]string{"127.0.0.1:0": "http://127.0.0.1:", "[fe80::1%lo0]:0": "http://[fe80::1%25lo0]:", "[::]:0": "http://localhost:", ":0": "http://localhost:", "0.0.0.0:0": "http://localhost:"} {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		r, w := io.Pipe()
		go func() { w.CloseWithError(serveDir(dir, "_site", l, w)) }()
		out := bufio.NewReader(r)
		line, err := out.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if host == "http://localhost:" {
			if note, err := out.ReadString('\n'); err != nil || !strings.Contains(note, "every interface") {
				t.Errorf("%s: said %q, %v; want it to say it listens on every interface", addr, note, err)
			}
		}
		_, url, _ := strings.Cut(strings.TrimSpace(line), " on ")
		if !strings.HasPrefix(url, host) {
			t.Errorf("%s: serving on %s, want %s", addr, url, host)
		}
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

// A build takes a while and replaces the site already there.
func TestAnAddressInUseFailsBeforeTheBuild(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	out := t.TempDir()
	old := filepath.Join(out, "index.html")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if got := run([]string{"-C", "../..", "-o", out, "-serve", l.Addr().String()}, &stdout, &stderr); got != 1 || !strings.Contains(stderr.String(), "address already in use") {
		t.Errorf("status = %d, stderr = %q, want the address refused", got, stderr.String())
	}
	if body, err := os.ReadFile(old); err != nil || string(body) != "old" || stdout.String() != "" {
		t.Errorf("the old site holds %q, %v, and it said %q; want nothing built", body, err, stdout.String())
	}
}
