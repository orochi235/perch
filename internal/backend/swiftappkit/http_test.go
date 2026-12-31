package swiftappkit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
)

// buildProbe compiles source against the runtime and returns the binary.
func buildProbe(t *testing.T, source string) string {
	t.Helper()
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	built, err := builtRuntime()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bin, main, object := filepath.Join(dir, "probe"), filepath.Join(dir, "main.swift"), filepath.Join(dir, "main.o")
	if err := os.WriteFile(main, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	// Only the frontend compiles one file of a module and reads the rest.
	args := append([]string{"-frontend", "-c", "-primary-file", main}, built.sources...)
	args = append(args, "-module-name", "probe", "-sdk", built.sdk, "-target", built.target, "-o", object)
	if out, err := exec.Command(swiftc, args...).CombinedOutput(); err != nil {
		t.Fatalf("compiling the probe: %v\n%s", err, out)
	}
	if out, err := exec.Command(swiftc, append([]string{"-o", bin, object}, built.objects...)...).CombinedOutput(); err != nil {
		t.Fatalf("linking the probe: %v\n%s", err, out)
	}
	return bin
}

// probeRuntime is the runtime compiled as part of a module named probe, short of
// the main.swift each probe adds.
type probeRuntime struct {
	sdk, target      string
	sources, objects []string
}

// builtRuntime compiles the runtime once for every probe in the run. It is most of
// what a probe compiles, and compiling it for each took the package minutes.
var builtRuntime = sync.OnceValues(func() (*probeRuntime, error) {
	sdk, err := exec.Command("xcrun", "--sdk", "macosx", "--show-sdk-path").Output()
	if err != nil {
		return nil, fmt.Errorf("finding the macOS SDK: %w", err)
	}
	info, err := exec.Command("swiftc", "-print-target-info").Output()
	if err != nil {
		return nil, fmt.Errorf("asking swiftc its target: %w", err)
	}
	var host struct{ Target struct{ Triple string } }
	if err := json.Unmarshal(info, &host); err != nil {
		return nil, fmt.Errorf("reading swiftc's target: %w", err)
	}
	dir, err := os.MkdirTemp("", "perch-probe-runtime")
	if err != nil {
		return nil, err
	}
	probeRuntimeDir = dir
	r := &probeRuntime{sdk: strings.TrimSpace(string(sdk)), target: host.Target.Triple}
	for _, f := range runtimeFiles() {
		path := filepath.Join(dir, f.Name)
		if err := os.WriteFile(path, f.Body, 0o644); err != nil {
			return nil, err
		}
		r.sources = append(r.sources, path)
		r.objects = append(r.objects, strings.TrimSuffix(path, ".swift")+".o")
	}
	cmd := exec.Command("swiftc", append([]string{"-c", "-parse-as-library", "-module-name", "probe",
		"-sdk", r.sdk, "-target", r.target}, r.sources...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("compiling the runtime: %w\n%s", err, out)
	}
	return r, nil
})

// probeRuntimeDir is where builtRuntime put its files, empty until it has.
var probeRuntimeDir string

func TestMain(m *testing.M) {
	code := m.Run()
	if probeRuntimeDir != "" {
		_ = os.RemoveAll(probeRuntimeDir)
	}
	os.Exit(code)
}

// compileProbe writes files to a scratch directory and compiles them together, as
// one job, since a job for each file reads all the others again.
func compileProbe(t *testing.T, swiftc string, files []backend.File) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "probe")
	args := []string{"-wmo", "-o", bin}
	for _, f := range files {
		path := filepath.Join(dir, f.Name)
		if err := os.WriteFile(path, f.Body, 0o644); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	out, err := exec.Command(swiftc, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("compiling the probe: %v\n%s", err, out)
	}
	return bin
}

// httpProbe drives the http watch and the post action against a server the Go
// side controls. Both reach the network, so neither is exercised anywhere else:
// a request that never returns freezes the poll, and a post that sends the
// wrong body or content type fails silently at whatever it was aimed at.
const httpProbe = `
import Foundation

let base = ProcessInfo.processInfo.environment["PERCH_BASE"] ?? ""

let ok = Watcher.http(base + "/ok")
print("ok ok=\(ok.ok) status=\(ok.status) out=\(ok.out)")

let bad = Watcher.http(base + "/bad")
print("bad ok=\(bad.ok) status=\(bad.status) out=\(bad.out)")

// A 200 whose body never finished arriving is not a working endpoint.
let broken = Watcher.http(base + "/broken")
print("broken ok=\(broken.ok) status=\(broken.status)")

// A body is held in memory up to a bound, and one with no end is ended at it.
let full = Watcher.http(base + "/sized?bytes=\(4 << 20)")
print("full ok=\(full.ok) bytes=\(full.out.utf8.count)")
let endless = Watcher.http(base + "/endless", timeout: 9)
print("endless ok=\(endless.ok) status=\(endless.status) bytes=\(endless.out.utf8.count)")

print("empty=\(Watcher.http("").ok)|\(Watcher.http("").status)")

// A closed port answers immediately; the widget must not sit on it.
let refused = Watcher.http("http://127.0.0.1:1/nope")
print("refused ok=\(refused.ok) status=\(refused.status)")

// The request's own timeout has to fire well before the wait around it, or a
// slow host holds the poll open for the whole outer bound.
let started = Date()
let slow = Watcher.http(base + "/slow")
let elapsed = Date().timeIntervalSince(started)
print("slow ok=\(slow.ok) status=\(slow.status) under9=\(elapsed < 9)")

// A body that keeps trickling in never trips the request's own timeout. The
// poll gives up on it, and has to end it or the next poll adds another.
_ = Watcher.http(base + "/trickle", timeout: 1)

print("polls=\(Watcher.http(base + "/count").out)\(Watcher.http(base + "/count").out)")

let charsets = ["text/plain;charset=iso-8859-1", "text/plain;charset=utf-8", "text/plain", "text/plain;charset=nope"]
print("charsets=\(charsets.map { Watcher.http(base + "/cafe?type=" + $0.addingPercentEncoding(withAllowedCharacters: .alphanumerics)!).out })")

func post(_ path: String, _ body: String) -> Bool {
    var posted = false
    Act.post(base + path, body: body) { _ in posted = true }
    let deadline = Date().addingTimeInterval(20)
    while !posted && Date() < deadline {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
    }
    return posted
}
print("post repolled=\(post("/post", "{\"source\":\"probe\"}"))")
print("bare repolled=\(post("/bare", "")) null repolled=\(post("/bare", "null"))")

// A hole in a key can make it one the object has already.
Act.alert = { command, detail in print("alert \(command.hasPrefix("POST http")) \(detail)") }
func keyed(_ keys: [[String]]) -> String {
    var sent: Bool?
    Act.perform(.post(url: base + "/keyed", body: "{}", keys: keys)) { sent = $0 }
    let deadline = Date().addingTimeInterval(20)
    while sent == nil && Date() < deadline {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
    }
    return "\(sent ?? false)"
}
print("literal=\(keyed([["limit", "limit"]]))")
print("nested=\(keyed([["a", "b"], ["x", "y", "x"]]))")
print("distinct=\(keyed([["a", "b"], ["a"], ["\u{e9}", "e\u{301}"]]))")

var alerts: [String] = []
Act.alert = { _, detail in alerts.append(detail) }
func delivered(_ url: String) -> Bool? {
    var result: Bool?
    Act.post(url, body: "{}") { result = $0 }
    let deadline = Date().addingTimeInterval(20)
    while result == nil && Date() < deadline { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
    return result
}
print("moved=\([301, 302, 303, 307, 308].map { delivered(base + "/moved?code=\($0)") == true })")
print("said=\(alerts.map { $0.contains("/landed") })")
print("receipt moved=\(delivered(base + "/moved?code=303&to=/receipt") == true)")

alerts = []
print("receipt has choices=\(delivered(base + "/moved?code=303&to=/choices") == true) said=\(alerts)")

// A hole can supply the whole URL, so nothing before this has checked it.
alerts = []
let refusedURLs = ["", "/restart", "file:///etc/hosts", "localhost:80/restart", "http:///restart"].map { delivered($0) == false }
print("not http=\(refusedURLs) said=\(alerts.allSatisfy { $0.contains("http://") })")
`

func TestRuntimeHTTPAndPost(t *testing.T) {
	var mu sync.Mutex
	var postBody, postType, postMethod string

	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jobs":[]}`))
	})
	mux.HandleFunc("/bad", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("boom"))
	})
	mux.HandleFunc("/broken", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100000")
		_, _ = w.Write(make([]byte, 50000))
	})
	mux.HandleFunc("/sized", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.FormValue("bytes"))
		_, _ = w.Write(bytes.Repeat([]byte("x"), n))
	})
	mux.HandleFunc("/endless", func(w http.ResponseWriter, r *http.Request) {
		for block := bytes.Repeat([]byte("x"), 1<<16); r.Context().Err() == nil; {
			_, _ = w.Write(block)
		}
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(8 * time.Second):
		case <-r.Context().Done():
		}
	})
	abandoned := make(chan struct{})
	mux.HandleFunc("/trickle", func(w http.ResponseWriter, r *http.Request) {
		for range 100 {
			_, _ = w.Write([]byte("."))
			w.(http.Flusher).Flush()
			select {
			case <-time.After(100 * time.Millisecond):
			case <-r.Context().Done():
				close(abandoned)
				return
			}
		}
	})
	posted := make(chan bool, 1)
	mux.HandleFunc("/post", func(w http.ResponseWriter, r *http.Request) {
		// The post follows the trickle, so by now it should have been ended.
		select {
		case <-abandoned:
			posted <- true
		case <-time.After(2 * time.Second):
			posted <- false
		}
		body := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(body)
		mu.Lock()
		postBody, postType, postMethod = string(body), r.Header.Get("Content-Type"), r.Method
		mu.Unlock()
	})
	var bare []string
	mux.HandleFunc("/bare", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bare = append(bare, fmt.Sprintf("%q %q", r.Header.Get("Content-Type"), body))
		mu.Unlock()
	})
	var keyed int
	mux.HandleFunc("/keyed", func(http.ResponseWriter, *http.Request) {
		mu.Lock()
		keyed++
		mu.Unlock()
	})
	var polls atomic.Int32
	mux.HandleFunc("/count", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=60")
		fmt.Fprint(w, polls.Add(1))
	})
	mux.HandleFunc("/cafe", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", r.FormValue("type"))
		_, _ = w.Write([]byte("Caf\xe9"))
	})
	var landed []string
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		code, _ := strconv.Atoi(r.FormValue("code"))
		to := r.FormValue("to")
		if to == "" {
			to = "/landed"
		}
		http.Redirect(w, r, to, code)
	})
	mux.HandleFunc("/choices", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/landed")
		w.WriteHeader(http.StatusMultipleChoices)
	})
	mux.Handle("/receipt", http.RedirectHandler("/landed", http.StatusFound))
	mux.HandleFunc("/landed", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		landed = append(landed, strings.TrimSpace(r.Method+" "+string(body)))
		mu.Unlock()
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	bin := buildProbe(t, httpProbe)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, bin)
	c.Env = append(os.Environ(), "PERCH_BASE="+srv.URL)
	out, err := c.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the runtime did not finish; a request that never returns freezes the poll\n%s", out)
	}
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}

	want := []string{
		`ok ok=true status=200 out={"jobs":[]}`,
		"bad ok=false status=500 out=boom",
		"broken ok=false status=200",
		"full ok=true bytes=4194304",
		"endless ok=false status=200 bytes=0",
		"empty=false|0",
		"refused ok=false status=0",
		"slow ok=false status=0 under9=true",
		"polls=12",
		`charsets=["Café", "Caf�", "Caf�", "Caf�"]`,
		"post repolled=true",
		"bare repolled=true null repolled=true",
		`alert true The body names the key "limit" twice in one object.`,
		"literal=false",
		`alert true The body names the key "x" twice in one object.`,
		"nested=false",
		"distinct=true",
		"moved=[false, false, true, true, true]",
		"said=[true, true]",
		"receipt moved=true",
		`receipt has choices=false said=["HTTP 300"]`,
		"not http=[true, true, true, true, true] said=true",
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(want), out)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i+1, got[i], want[i])
		}
	}

	if !<-posted {
		t.Error("a poll that timed out left its request running")
	}

	mu.Lock()
	defer mu.Unlock()
	if want := []string{`"" ""`, `"application/json" "null"`}; !slices.Equal(bare, want) {
		t.Errorf("a post with no body, then with null, sent %q, want %q", bare, want)
	}
	if keyed != 1 {
		t.Errorf("%d bodies were sent, want only the one with no key twice", keyed)
	}
	// A 301 or 302 would arrive as a GET without the body, so it is not followed.
	if want := []string{"GET", "POST {}", "POST {}", "GET"}; !slices.Equal(landed, want) {
		t.Errorf("the redirects arrived as %q, want %q", landed, want)
	}
	if postMethod != "POST" {
		t.Errorf("post used %s", postMethod)
	}
	if postType != "application/json" {
		t.Errorf("post Content-Type = %q, want application/json", postType)
	}
	if postBody != `{"source":"probe"}` {
		t.Errorf("post body = %q, want the body the item declared", postBody)
	}
}
