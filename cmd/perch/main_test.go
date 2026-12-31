package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/install"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/schema"
)

const exampleSpec = `
app: {name: onto, id: dev.onto.menubar, icon: rectangle.3.group, interval: 5s}
watch:
  fleet:
    run: [echo, "{}"]
    json: true
    shape: {jobs: [{id: string}]}
status:
  - when: "!fleet.ok"
    icon: exclamationmark.triangle
  - badge: "fleet.data.jobs.size()"
menu:
  - text: "{{fleet.data.jobs.size()}} running"
  - separator
  - {text: Quit, quit: true}
`

// harness is one invocation of perch: a project directory, a HOME nothing else
// reaches, and stand-ins for the compiler and launchd.
type harness struct {
	t       *testing.T
	dir     string
	home    string
	env     *env
	out     strings.Builder
	errOut  strings.Builder
	loaded  []string
	booted  []string
	sources []string
}

func newHarness(t *testing.T, doc string) *harness {
	t.Helper()
	h := &harness{t: t, dir: t.TempDir(), home: t.TempDir()}
	t.Setenv("HOME", h.home)
	t.Chdir(h.dir) // -C moves the whole process; this moves it back
	if doc != "" {
		h.write(project.SpecFile, doc)
	}
	h.env = &env{
		out: &h.out,
		err: &h.errOut,
		compile: func(_ context.Context, sources []string, out string) error {
			h.sources = append([]string{}, sources...)
			return os.WriteFile(out, []byte("BINARY"), 0o755)
		},
		launchd: h,
		wait:    threeSleeps(),
		start:   func(bin string) error { h.booted = append(h.booted, bin); return nil },
	}
	return h
}

// threeSleeps is a poll with time for three sleeps, on a clock only they move.
func threeSleeps() install.Wait {
	var now time.Time
	return install.Wait{For: 3 * time.Second, Now: func() time.Time { return now }, Sleep: func() { now = now.Add(time.Second) }}
}

// The fake launchctl reports the label as gone straight away, so Reload's poll
// is exercised without any waiting.
func (h *harness) Loaded(string, time.Duration) (bool, error) { return false, nil }
func (h *harness) Bootout(label string) error {
	h.booted = append(h.booted, "bootout:"+label)
	return nil
}
func (h *harness) Bootstrap(plist string) error {
	h.loaded = append(h.loaded, plist)
	return nil
}

func (h *harness) Disabled(string) (bool, error) { return false, nil }
func (h *harness) Enable(string) error           { return nil }
func (h *harness) Disable(string) error          { return nil }

func (h *harness) write(name, body string) {
	h.t.Helper()
	path := filepath.Join(h.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

// replace edits a file under HOME.
func (h *harness) replace(name, old, new string) {
	h.t.Helper()
	path := filepath.Join(h.home, name)
	body, err := os.ReadFile(path)
	if err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(body), old, new)), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) run(args ...string) int {
	h.t.Helper()
	return run(append(args, "-C", h.dir), h.env)
}

func (h *harness) stdout() string { return h.out.String() }
func (h *harness) stderr() string { return h.errOut.String() }

func TestRunWithNoArgumentsPrintsUsageAndFails(t *testing.T) {
	var out, errOut strings.Builder
	if got := run(nil, &env{out: &out, err: &errOut}); got != 2 {
		t.Errorf("status = %d, want 2", got)
	}
	if !strings.Contains(errOut.String(), "perch generates a macOS menu bar app") {
		t.Errorf("stderr = %q, want the usage", errOut.String())
	}
	if out.String() != "" {
		t.Errorf("usage went to stdout on failure: %q", out.String())
	}
}

func TestRunUnknownCommandNamesIt(t *testing.T) {
	var out, errOut strings.Builder
	if got := run([]string{"buidl"}, &env{out: &out, err: &errOut}); got != 2 {
		t.Errorf("status = %d, want 2", got)
	}
	if !strings.Contains(errOut.String(), `unknown command "buidl"`) {
		t.Errorf("stderr = %q, want it to quote the command", errOut.String())
	}
}

// help is asked for, so it goes to stdout and succeeds; every other route to
// the same text is a failure and goes to stderr.
func TestRunHelpSucceedsOnStdout(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		var out, errOut strings.Builder
		if got := run([]string{arg}, &env{out: &out, err: &errOut}); got != 0 {
			t.Errorf("%s: status = %d, want 0", arg, got)
		}
		if !strings.Contains(out.String(), "perch build") {
			t.Errorf("%s: stdout = %q, want the usage", arg, out.String())
		}
		if errOut.String() != "" {
			t.Errorf("%s: stderr = %q, want it empty", arg, errOut.String())
		}
	}
}

func TestCommandHelpSucceedsOnStdoutWithoutRunning(t *testing.T) {
	for _, cmd := range []string{"init", "build", "run", "install", "uninstall", "shape", "schema"} {
		for _, arg := range []string{"-h", "--help"} {
			var out, errOut strings.Builder
			if got := run([]string{cmd, arg}, &env{out: &out, err: &errOut}); got != 0 {
				t.Errorf("%s %s: status = %d, want 0", cmd, arg, got)
			}
			if !strings.HasPrefix(out.String(), "Usage of "+cmd) {
				t.Errorf("%s %s: stdout = %q, want the command's usage", cmd, arg, out.String())
			}
			if errOut.String() != "" {
				t.Errorf("%s %s: stderr = %q, want it empty", cmd, arg, errOut.String())
			}
		}
	}
}

func TestBuildEmitsSwiftAndNamesEveryFile(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("build"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	for _, want := range []string{"menubar/Generated/main.swift", "menubar/Generated/PerchShapes.swift", "built onto"} {
		if !strings.Contains(h.stdout(), want) {
			t.Errorf("stdout = %q, want it to mention %q", h.stdout(), want)
		}
	}
	entries, err := os.ReadDir(filepath.Join(h.dir, "menubar", "Generated"))
	if err != nil {
		t.Fatalf("nothing was emitted: %v", err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	for _, want := range []string{"main.swift", "PerchRuntime.swift", "PerchShapes.swift"} {
		if !contains(names, want) {
			t.Errorf("emitted %v, want it to include %s", names, want)
		}
	}
}

func TestBuildReportsAMissingSpecAgainstTheFile(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("build"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), project.SpecFile) {
		t.Errorf("stderr = %q, want it to name menubar.yaml", h.stderr())
	}
	if !strings.HasPrefix(h.stderr(), "perch: ") {
		t.Errorf("stderr = %q, want it prefixed with the program name", h.stderr())
	}
}

// A build error is the whole point of lowering CEL ahead of time, so the
// expression has to reach the message.
func TestBuildReportsABadExpressionAgainstTheSpec(t *testing.T) {
	h := newHarness(t, `
app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 5s}
watch: {fleet: {run: [echo], json: true, shape: {jobs: [{id: string}]}}}
menu: [{text: "{{fleet.data.jbos.size()}}"}, {text: Quit, quit: true}]
`)
	if got := h.run("build"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), "jbos") {
		t.Errorf("stderr = %q, want it to name the misspelled field", h.stderr())
	}
	if !strings.Contains(h.stderr(), project.SpecFile) {
		t.Errorf("stderr = %q, want it to name the file", h.stderr())
	}
}

// A failed build must not leave a half-written Generated/ that the next
// compile would pick up.
func TestBuildLeavesNothingBehindWhenItFails(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("build"); got != 0 {
		t.Fatalf("first build: %d\n%s", got, h.stderr())
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "fleet.data.jobs", "fleet.data.jbos", 1))
	if got := h.run("build"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	body, err := os.ReadFile(filepath.Join(h.dir, "menubar", "Generated", "main.swift"))
	if err != nil {
		t.Fatalf("the previous build's output was removed: %v", err)
	}
	if strings.Contains(string(body), "jbos") {
		t.Error("a failed build wrote its partial output over a working one")
	}
}

func TestInstallBuildsBundlesWritesThePlistAndLoadsIt(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	bundle := filepath.Join(h.home, "Applications", "onto.app")
	if _, err := os.Stat(filepath.Join(bundle, "Contents", "MacOS", "onto")); err != nil {
		t.Errorf("no executable in the bundle: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bundle, "Contents", "Info.plist")); err != nil {
		t.Errorf("no Info.plist: %v", err)
	}
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	body, err := os.ReadFile(plist)
	if err != nil {
		t.Fatalf("no LaunchAgent: %v", err)
	}
	if !strings.Contains(string(body), filepath.Join(bundle, "Contents", "MacOS", "onto")) {
		t.Errorf("the plist does not point at the installed binary:\n%s", body)
	}
	if len(h.loaded) != 1 || h.loaded[0] != plist {
		t.Errorf("bootstrapped %v, want the plist it just wrote", h.loaded)
	}
	if !strings.Contains(h.stdout(), "onto is running") {
		t.Errorf("stdout = %q", h.stdout())
	}
	// A watch reaching the network fails silently until Local Network is
	// granted, which is the one thing the author has to be told.
	if !strings.Contains(h.stdout(), "Local Network") {
		t.Errorf("stdout = %q, want the Local Network note for a spec with watches", h.stdout())
	}
	// Everything the compiler was handed has to be Swift the project owns.
	if len(h.sources) == 0 {
		t.Fatal("nothing was handed to the compiler")
	}
	for _, src := range h.sources {
		if !strings.HasPrefix(src, h.dir) || filepath.Ext(src) != ".swift" {
			t.Errorf("compiler was handed %q", src)
		}
	}
}

// perch run starts the app in the directory -C names, wherever perch was
// started, so that is where the agent has to run too.
func TestInstallRunsTheAgentInTheDirectoryGiven(t *testing.T) {
	h := newHarness(t, exampleSpec)
	t.Chdir(t.TempDir())
	if got := h.run("install"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	plist, err := os.ReadFile(filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist"))
	if err != nil || !strings.Contains(string(plist), "<key>WorkingDirectory</key>\n\t<string>"+h.dir+"</string>") {
		t.Errorf("the plist does not run the agent in %s: %v\n%s", h.dir, err, plist)
	}
}

// A project directory is a path, not a pattern: read as one, "Tools [local]"
// matches the "Tools l" beside it.
func TestInstallReadsAProjectWhosePathHoldsBrackets(t *testing.T) {
	h := newHarness(t, "")
	parent := h.dir
	for i, name := range []string{"Tools l", "Tools [local]"} {
		var art bytes.Buffer
		if err := png.Encode(&art, image.NewGray(image.Rect(0, 0, i+1, 1))); err != nil {
			t.Fatal(err)
		}
		h.dir = filepath.Join(parent, name)
		h.write(project.SpecFile, strings.Replace(exampleSpec, "icon: rectangle.3.group", "icon: {asset: logo}", 1))
		h.write("menubar/Icons/logo.png", art.String())
		if got := h.run("install"); got != 0 {
			t.Fatalf("%s: status = %d, want 0\n%s", name, got, h.stderr())
		}
		for _, src := range h.sources {
			if filepath.Dir(src) != filepath.Join(h.dir, "menubar", "Generated") {
				t.Errorf("%s: compiled %s", name, src)
			}
		}
		logo := filepath.Join(h.home, "Applications", "onto.app", "Contents", "Resources", "logo.png")
		if body, err := os.ReadFile(logo); err != nil || !bytes.Equal(body, art.Bytes()) {
			t.Errorf("%s: bundled logo = %q, %v, want the project's own", name, body, err)
		}
	}
}

// The note is about watches, so a spec with none must not print it.
// signals closes seen once want has been written to it.
type signals struct {
	want string
	seen chan struct{}
	said strings.Builder
}

func (s *signals) Write(b []byte) (int, error) {
	had := strings.Contains(s.said.String(), s.want)
	s.said.Write(b)
	if !had && strings.Contains(s.said.String(), s.want) {
		close(s.seen)
	}
	return len(b), nil
}

// A build started while another is compiling waits, or swiftc reads some of
// each, or fails on a file the second no longer emits. perch run is done with
// the files once the app is up, so a build then goes ahead.
func TestABuildWaitsForAnotherToFinishCompiling(t *testing.T) {
	for _, cmd := range []string{"run", "install"} {
		t.Run(cmd, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			said := &signals{want: "waiting for another build", seen: make(chan struct{})}
			second := make(chan int, 1)
			read := func(sources []string) string {
				var all strings.Builder
				for _, src := range sources {
					b, err := os.ReadFile(src)
					if err != nil {
						t.Errorf("a source of the build under way: %v", err)
					}
					all.Write(b)
				}
				return all.String()
			}
			h.env.compile = func(_ context.Context, sources []string, out string) error {
				before := read(sources)
				// No shape now, so no PerchShapes.swift.
				h.write(project.SpecFile, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\nmenu: [{text: Quit, quit: true}]\n")
				go func() { second <- run([]string{"build", "-C", h.dir}, &env{out: said, err: said}) }()
				select {
				case <-said.seen:
				case status := <-second:
					t.Errorf("the second build did not wait: status %d", status)
					second <- status
				}
				if read(sources) != before {
					t.Error("the sources changed while they were being compiled")
				}
				return os.WriteFile(out, []byte("BINARY"), 0o755)
			}
			finished := func() {
				if status := <-second; status != 0 {
					t.Errorf("second build: status %d\n%s", status, said.said.String())
				}
			}
			if cmd == "run" {
				h.env.start = func(string) error { finished(); return nil }
			}
			if got := h.run(cmd); got != 0 {
				t.Fatalf("%s: status %d\n%s", cmd, got, h.stderr())
			}
			if cmd == "install" {
				finished()
			}
			if _, err := os.Stat(filepath.Join(h.dir, "menubar", "Generated", "PerchShapes.swift")); err == nil {
				t.Error("the second build's Generated/ still holds the first's PerchShapes.swift")
			}
		})
	}
}

// What a build writes is the project as it is when its turn comes, or one that
// read an older spec and waited would put that back over a newer build's Swift.
func TestABuildThatWaitedReadsTheProjectAgain(t *testing.T) {
	h := newHarness(t, exampleSpec)
	menubar := filepath.Join(h.dir, "menubar")
	if err := os.Mkdir(menubar, 0o755); err != nil {
		t.Fatal(err)
	}
	unlock, _, err := files.LockDir(t.Context(), menubar, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	said := &signals{want: "waiting for another build", seen: make(chan struct{})}
	status := make(chan int, 1)
	go func() { status <- run([]string{"build", "-C", h.dir}, &env{out: said, err: said}) }()
	<-said.seen
	h.write(project.SpecFile, strings.Replace(exampleSpec, "}} running", "}} under way", 1))
	unlock()
	if got := <-status; got != 0 {
		t.Fatalf("status = %d\n%s", got, said.said.String())
	}
	var all strings.Builder
	written, _ := filepath.Glob(filepath.Join(menubar, "Generated", "*.swift"))
	for _, path := range written {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(body)
	}
	if !strings.Contains(all.String(), " under way") || strings.Contains(all.String(), `}} running`) {
		t.Error("the Swift is the older spec's")
	}
}

// during is a launchd that calls then in the middle of the first reload.
type during struct {
	*harness
	then func()
}

func (d *during) Bootout(label string) error {
	then := d.then
	d.then = func() {}
	then()
	return d.harness.Bootout(label)
}

// Two checkouts of a project have one app, plist and label between them, and
// menubar/ directories of their own. One that comes while the other is
// installing waits, so that the app and the plist are always the same install's.
func TestInstallAndUninstallWaitForAnotherInstall(t *testing.T) {
	for _, cmd := range []string{"install", "uninstall"} {
		t.Run(cmd, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			t.Setenv("PATH", os.Getenv("PATH")+":/first")
			other := t.TempDir()
			if err := os.WriteFile(filepath.Join(other, project.SpecFile), []byte(exampleSpec), 0o644); err != nil {
				t.Fatal(err)
			}
			bin := filepath.Join(h.home, "Applications", "onto.app", "Contents", "MacOS", "onto")
			plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
			agree := func(when, app, path string) {
				t.Helper()
				if body, err := os.ReadFile(bin); err != nil || string(body) != app {
					t.Errorf("%s: installed binary = %q, %v; want %q", when, body, err, app)
				}
				if body, err := os.ReadFile(plist); err != nil || !strings.Contains(string(body), path+"</string>") {
					t.Errorf("%s: the plist has no PATH ending in %s: %v\n%s", when, path, err, body)
				}
			}
			said := &signals{want: "waiting for another perch install", seen: make(chan struct{})}
			second := make(chan int, 1)
			h.env.launchd = &during{harness: h, then: func() {
				t.Setenv("PATH", os.Getenv("PATH")+":/second")
				go func() {
					second <- run([]string{cmd, "-C", other}, &env{
						out: said, err: said, launchd: notLoaded{}, wait: h.env.wait,
						compile: func(_ context.Context, _ []string, out string) error {
							return os.WriteFile(out, []byte("SECOND"), 0o755)
						},
						sign: h.env.sign,
					})
				}()
				select {
				case <-said.seen:
				case status := <-second:
					t.Errorf("the second did not wait: status %d", status)
					second <- status
				}
				agree("while the second waits", "BINARY", ":/first")
			}}
			if got := h.run("install"); got != 0 {
				t.Fatalf("install: status %d\n%s", got, h.stderr())
			}
			if status := <-second; status != 0 {
				t.Fatalf("second: status %d\n%s", status, said.said.String())
			}
			if cmd == "install" {
				agree("after both", "SECOND", ":/second")
				return
			}
			for _, dir := range []string{"Applications", "Library/LaunchAgents"} {
				if left, err := os.ReadDir(filepath.Join(h.home, dir)); err != nil || len(left) != 0 {
					t.Errorf("~/%s holds %v, %v; want nothing", dir, left, err)
				}
			}
		})
	}
}

// second runs another perch command on h's project beside the one under way,
// and returns once it says it is waiting or ends. finish is its status.
func (h *harness) second(cmd string, lc install.Launchctl) (said *signals, finish func() int) {
	h.t.Helper()
	said = &signals{want: "waiting for another perch install", seen: make(chan struct{})}
	e := &env{out: said, err: said, sign: h.env.sign, launchd: lc, wait: threeSleeps(),
		compile: func(_ context.Context, _ []string, out string) error {
			return os.WriteFile(out, []byte("SECOND"), 0o755)
		}}
	status := make(chan int, 1)
	go func() { status <- run([]string{cmd, "-C", h.dir}, e) }()
	select {
	case <-said.seen:
	case got := <-status:
		h.t.Errorf("the second %s did not wait: status %d", cmd, got)
		status <- got
	}
	return said, func() int { return <-status }
}

// onOff is a launchd with one label, off at login, which it refuses to
// bootstrap. during runs once, inside the first enable.
type onOff struct {
	mu              sync.Mutex
	loaded, enabled bool
	during          func()
}

func (o *onOff) do(f func() error) error { o.mu.Lock(); defer o.mu.Unlock(); return f() }

func (o *onOff) Loaded(string, time.Duration) (loaded bool, err error) {
	return loaded, o.do(func() error { loaded = o.loaded; return nil })
}
func (o *onOff) Bootout(string) error {
	return o.do(func() error { o.loaded = false; return nil })
}
func (o *onOff) Disabled(string) (disabled bool, err error) {
	return disabled, o.do(func() error { disabled = !o.enabled; return nil })
}
func (o *onOff) Enable(string) error {
	_ = o.do(func() error { o.enabled = true; return nil })
	if during := o.during; during != nil {
		o.during = nil
		during()
	}
	return nil
}
func (o *onOff) Disable(string) error {
	return o.do(func() error { o.enabled = false; return nil })
}
func (o *onOff) Bootstrap(string) error {
	return o.do(func() error {
		if !o.enabled || o.loaded {
			return errors.New("Bootstrap failed: 5: Input/output error")
		}
		o.loaded = true
		return nil
	})
}

// A reload turns an agent that is off at login on for a moment. Another that
// overlapped it would take that for the setting, and be refused once it is off.
func TestAnotherInstallWaitsForAReloadToFinish(t *testing.T) {
	for _, cmd := range []string{"install", "uninstall"} {
		t.Run(cmd, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			lc := &onOff{}
			h.env.launchd = lc
			var said *signals
			var finish func() int
			lc.during = func() { said, finish = h.second(cmd, lc) }
			if got := h.run("install"); got != 0 {
				t.Errorf("install: status = %d\n%s", got, h.stderr())
			}
			if got := finish(); got != 0 {
				t.Errorf("the second %s: status = %d\n%s", cmd, got, said.said.String())
			}
			if lc.enabled {
				t.Error("the agent now loads at login")
			}
			if _, err := os.Stat(filepath.Join(h.home, "Applications", "onto.app")); lc.loaded != (cmd == "install") || (err == nil) != lc.loaded {
				t.Errorf("running = %v, app: %v", lc.loaded, err)
			}
		})
	}
}

// Another install can take as long as launchd does, and nothing has been
// replaced yet.
func TestStoppingAWaitForAnotherInstallKeepsTheOldApp(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	unlock, err := install.LockAgents(t.Context(), filepath.Join(h.home, "Library", "LaunchAgents", "x.plist"), h.home, "x", func() {}, func(error) {})
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	said := &signals{want: "waiting for another perch install", seen: make(chan struct{})}
	h.env.out = said
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		return os.WriteFile(out, []byte("NEWER"), 0o755)
	}
	go func() { <-said.seen; _ = syscall.Kill(os.Getpid(), syscall.SIGINT) }()
	if got := h.run("install"); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if b, err := os.ReadFile(filepath.Join(h.home, "Applications", "onto.app", "Contents", "MacOS", "onto")); err != nil || string(b) != "BINARY" {
		t.Errorf("installed binary = %q, %v; want the old one", b, err)
	}
	if len(h.loaded) != 1 {
		t.Errorf("bootstrapped %v, want only the first install's", h.loaded)
	}
}

func TestInstallOmitsTheNetworkNoteWithoutWatches(t *testing.T) {
	h := newHarness(t, `
app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 5s}
menu: [{text: Quit, quit: true}]
`)
	if got := h.run("install"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if strings.Contains(h.stdout(), "Local Network") {
		t.Errorf("stdout = %q, want no note for a spec with no watches", h.stdout())
	}
}

// A kill between two renames leaves the last build's files only in a staging
// directory. A mistake in the spec since must not keep them there.
func TestABuildThatFailsStillPutsBackWhatAKilledOneLeft(t *testing.T) {
	h := newHarness(t, strings.Replace(exampleSpec, "fleet.data.jobs.size()}} running", "fleet.data.jbos.size()}} running", 1))
	h.write("menubar/.perch-build-1/next.last/main.swift", "// last")
	if got := h.run("build"); got != 1 || !strings.Contains(h.stderr(), "jbos") {
		t.Errorf("status = %d, stderr = %q, want the spec's error", got, h.stderr())
	}
	if b, err := os.ReadFile(filepath.Join(h.dir, "menubar", "Generated", "main.swift")); err != nil || string(b) != "// last" {
		t.Errorf("main.swift = %q, %v, want the last build's", b, err)
	}

	if err := os.RemoveAll(filepath.Join(h.dir, "menubar")); err != nil {
		t.Fatal(err)
	}
	h.run("build")
	if _, err := os.Lstat(filepath.Join(h.dir, "menubar")); err == nil {
		t.Error("a build that failed made menubar/")
	}
}

// app.name names the bundle and two specs can share one, so neither installing
// nor uninstalling the second may touch the app the first agent runs.
func TestAnotherAppOfTheSameNameIsLeftAlone(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("first install: %d\n%s", got, h.stderr())
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "dev.onto.menubar", "dev.other.menubar", 1))
	if got := h.run("install"); got != 1 || !strings.Contains(h.stderr(), "belongs to dev.onto.menubar") {
		t.Errorf("second install: status = %d, stderr = %q, want it to name the app already there", got, h.stderr())
	}
	if len(h.loaded) != 1 {
		t.Errorf("bootstrapped %v, want only the first app", h.loaded)
	}
	if got := h.run("uninstall"); got != 0 || !strings.Contains(h.stdout(), "belongs to dev.onto.menubar") {
		t.Errorf("uninstall: status = %d, stdout = %q, want it to say why the app stays", got, h.stdout())
	}
	if claim, err := install.CheckOwner(filepath.Join(h.home, "Applications", "onto.app"), "dev.onto.menubar"); claim != install.Ours {
		t.Errorf("the first app is no longer its own: %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.home, "Applications", "onto.app", "Contents", "MacOS", "onto")); err != nil {
		t.Errorf("the first app is gone: %v", err)
	}
}

// An app with no Info.plist says nothing of whose it is. The name alone does not
// make it this one's to delete, but the LaunchAgent plist does: uninstall can
// fail partway through removing the app it names.
func TestAnAppThatDoesNotSayWhoseItIsIsKept(t *testing.T) {
	h := newHarness(t, exampleSpec)
	contents := filepath.Join(h.home, "Applications", "onto.app", "Contents")
	kept := filepath.Join(contents, "Resources", "kept")
	if err := errors.Join(os.MkdirAll(filepath.Dir(kept), 0o755), os.WriteFile(kept, nil, 0o644)); err != nil {
		t.Fatal(err)
	}
	h.env.compile = func(context.Context, []string, string) error {
		t.Error("compiled an app with nowhere to go")
		return nil
	}
	if got := h.run("install"); got != 1 || !strings.Contains(h.stderr(), "move it out of the way") {
		t.Errorf("install: status = %d, stderr = %q, want a refusal", got, h.stderr())
	}
	if got := h.run("uninstall"); got != 0 || !strings.Contains(h.stdout(), "left in place") {
		t.Errorf("uninstall: status = %d, stdout = %q, want the app left", got, h.stdout())
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("the app was removed: %v", err)
	}

	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	body := install.AgentPlist("dev.onto.menubar", filepath.Join(contents, "MacOS", "onto"), "/bin", "/")
	if err := os.WriteFile(plist, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := h.run("uninstall"); got != 0 {
		t.Errorf("uninstall again: status = %d\n%s", got, h.stderr())
	}
	if _, err := os.Stat(filepath.Dir(contents)); err == nil {
		t.Error("the rest of an app removed in part was left")
	}
}

// A failed compile must not leave a plist pointing at a bundle that is not
// there, and must not load anything.
func TestInstallStopsAtAFailedCompile(t *testing.T) {
	h := newHarness(t, exampleSpec)
	h.env.compile = func(context.Context, []string, string) error { return errors.New("swiftc: error: no such module") }
	if got := h.run("install"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if _, err := os.Stat(filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")); err == nil {
		t.Error("a plist was written for a build that never compiled")
	}
	if len(h.loaded) != 0 {
		t.Errorf("bootstrapped %v after a failed compile", h.loaded)
	}
}

// The agent runs whatever is in the bundle at its next launch, so an install
// that cannot write the plist has to fail with the old app still there.
func TestInstallKeepsTheOldAppWhenThePlistCannotBeWritten(t *testing.T) {
	agents := func(h *harness) string { return filepath.Join(h.home, "Library", "LaunchAgents") }
	for name, lock := range map[string]func(t *testing.T, h *harness){
		"read-only directory": func(t *testing.T, h *harness) {
			if err := os.Chmod(agents(h), 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(agents(h), 0o755) })
		},
		"locked plist": func(t *testing.T, h *harness) {
			plist := filepath.Join(agents(h), "dev.onto.menubar.plist")
			if out, err := exec.Command("chflags", "uchg", plist).CombinedOutput(); err != nil {
				t.Skipf("chflags: %v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chflags", "nouchg", plist).Run() })
		},
		"locked link to the plist": func(t *testing.T, h *harness) {
			plist := filepath.Join(agents(h), "dev.onto.menubar.plist")
			kept := filepath.Join(h.home, "kept.plist")
			if err := errors.Join(os.Rename(plist, kept), os.Symlink(kept, plist)); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("chflags", "-h", "uchg", plist).CombinedOutput(); err != nil {
				t.Skipf("chflags: %v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chflags", "-h", "nouchg", plist).Run() })
		},
		"plist whose ACL denies deleting it": func(t *testing.T, h *harness) {
			plist := filepath.Join(agents(h), "dev.onto.menubar.plist")
			if out, err := exec.Command("chmod", "+a", "everyone deny delete", plist).CombinedOutput(); err != nil {
				t.Skipf("chmod: %v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chmod", "-N", plist).Run() })
		},
		"directory at the plist's path": func(t *testing.T, h *harness) { backupAtPlist(t, h) },
		"empty directory at the plist's path": func(t *testing.T, h *harness) {
			plist := filepath.Join(agents(h), "dev.onto.menubar.plist")
			if err := errors.Join(os.Remove(plist), os.Mkdir(plist, 0o755)); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			if got := h.run("install"); got != 0 {
				t.Fatalf("install: %d\n%s", got, h.stderr())
			}
			lock(t, h)
			h.env.compile = func(_ context.Context, _ []string, out string) error {
				return os.WriteFile(out, []byte("NEWER"), 0o755)
			}
			if got := h.run("install"); got != 1 {
				t.Fatalf("status = %d, want 1\n%s", got, h.stdout())
			}
			bin, err := os.ReadFile(filepath.Join(h.home, "Applications", "onto.app", "Contents", "MacOS", "onto"))
			if err != nil || string(bin) != "BINARY" {
				t.Errorf("installed binary = %q, %v; want the old one", bin, err)
			}
			if len(h.loaded) != 1 {
				t.Errorf("bootstrapped %v, want only the first install's", h.loaded)
			}
		})
	}
}

// The plist can be blocked after it was staged, while Swift compiles. The app and
// its plist agree then too: both the old ones, or neither.
func TestInstallPutsTheOldAppBackWhenThePlistIsBlockedDuringTheCompile(t *testing.T) {
	for _, before := range []string{"onto", "earlier", ""} {
		t.Run("over "+before, func(t *testing.T) {
			h := newHarness(t, strings.Replace(exampleSpec, "name: onto", "name: "+before, 1))
			var want []string
			if before != "" {
				if got := h.run("install"); got != 0 {
					t.Fatalf("install: %d\n%s", got, h.stderr())
				}
				want = []string{before + ".app"}
			}
			h.write(project.SpecFile, exampleSpec)
			h.env.compile = func(_ context.Context, _ []string, out string) error {
				backupAtPlist(t, h)
				return os.WriteFile(out, []byte("NEWER"), 0o755)
			}
			if got := h.run("install"); got != 1 {
				t.Fatalf("status = %d, want 1\n%s", got, h.stdout())
			}
			entries, err := os.ReadDir(filepath.Join(h.home, "Applications"))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, entry := range entries {
				got = append(got, entry.Name())
			}
			if !slices.Equal(got, want) {
				t.Errorf("~/Applications holds %v, want %v", got, want)
			}
			if before == "" {
				return
			}
			bin, err := os.ReadFile(filepath.Join(h.home, "Applications", before+".app", "Contents", "MacOS", before))
			if err != nil || string(bin) != "BINARY" {
				t.Errorf("installed binary = %q, %v; want the old one", bin, err)
			}
		})
	}
}

// Two ids that differ only in case are two agents to launchd and, on most Macs,
// one plist, so the second may neither replace nor remove the first's.
func TestAnotherAgentsPlistIsLeftAlone(t *testing.T) {
	h := newHarness(t, exampleSpec)
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	theirs := install.AgentPlist("dev.Onto.menubar", filepath.Join(h.home, "Applications", "Other.app", "Contents", "MacOS", "Other"), "/bin", "/")
	if err := errors.Join(os.MkdirAll(filepath.Dir(plist), 0o755), os.WriteFile(plist, []byte(theirs), 0o644)); err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{"install": "dev.Onto.menubar, not dev.onto.menubar", "uninstall": "nothing was removed"} {
		h.errOut.Reset()
		if got := h.run(cmd); got != 1 || !strings.Contains(h.stderr(), want) {
			t.Errorf("%s: status = %d, stderr = %q, want %q", cmd, got, h.stderr(), want)
		}
		if body, err := os.ReadFile(plist); err != nil || string(body) != theirs {
			t.Errorf("%s: the other agent's plist is now %q, %v", cmd, body, err)
		}
	}
	if _, err := os.Stat(filepath.Join(h.home, "Applications", "onto.app")); err == nil {
		t.Error("the app was installed without its agent")
	}
	if len(h.booted) != 0 || len(h.loaded) != 0 {
		t.Errorf("launchctl calls = %v %v, want none", h.booted, h.loaded)
	}
}

// The app and its plist go in together, so an app that cannot leaves the old
// plist as it was.
func TestInstallKeepsTheOldPlistWhenTheAppCannotBeReplaced(t *testing.T) {
	h := newHarness(t, exampleSpec)
	agents := filepath.Join(h.home, "Library", "LaunchAgents")
	plist := filepath.Join(agents, "dev.onto.menubar.plist")
	unsigned := func(_ context.Context, bundle, _ string) error { return os.RemoveAll(bundle) }
	h.env.sign = unsigned
	if got := h.run("install"); got != 1 {
		t.Fatalf("status = %d, want 1\n%s", got, h.stdout())
	}
	if left, err := os.ReadDir(agents); err != nil || len(left) != 0 {
		t.Errorf("a first install left %v, %v; want no plist", left, err)
	}

	h.env.sign = func(context.Context, string, string) error { return nil }
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	was, err := os.ReadFile(plist)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", os.Getenv("PATH")+":/another") // so a new plist would differ
	h.env.sign = unsigned
	if got := h.run("install"); got != 1 {
		t.Fatalf("status = %d, want 1\n%s", got, h.stdout())
	}
	if body, err := os.ReadFile(plist); err != nil || string(body) != string(was) {
		t.Errorf("the plist changed, %v:\n%s", err, body)
	}
	if left, err := os.ReadDir(agents); err != nil || len(left) != 1 {
		t.Errorf("LaunchAgents holds %v, %v; want only the plist", left, err)
	}
}

// backupAtPlist puts a directory holding a file where the plist goes, and
// returns the file.
func backupAtPlist(t *testing.T, h *harness) string {
	t.Helper()
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	if err := os.RemoveAll(plist); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(plist, 0o755); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(plist, "kept")
	if err := os.WriteFile(kept, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	return kept
}

// perch writes a plain file there, so a directory is the user's own, and
// removing it would take whatever they keep in it.
func TestUninstallRefusesADirectoryAtThePlistPath(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.booted = nil
	kept := backupAtPlist(t, h)
	if got := h.run("uninstall"); got != 1 || !strings.Contains(h.stderr(), "nothing was removed") {
		t.Errorf("status = %d, stderr = %q, want a refusal", got, h.stderr())
	}
	for _, path := range []string{kept, filepath.Join(h.home, "Applications", "onto.app")} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was removed: %v", path, err)
		}
	}
	if len(h.booted) != 0 {
		t.Errorf("launchctl calls = %v, want the agent left loaded", h.booted)
	}
}

// Once the new app is in place its plist has to follow, even when the old app
// cannot be deleted.
func TestInstallFinishesWhenTheOldAppCannotBeDeleted(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	apps := filepath.Join(h.home, "Applications")
	lockInside(t, apps, "onto.app")

	t.Setenv("PATH", os.Getenv("PATH")+":/new/bin")
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		return os.WriteFile(out, []byte("NEWER"), 0o755)
	}
	if got := h.run("install"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	left, err := filepath.Glob(filepath.Join(apps, ".perch-old-*"))
	if err != nil || len(left) != 1 {
		t.Fatalf("left beside the app: %v, %v; want the old one", left, err)
	}
	if !strings.Contains(h.stdout(), "still at "+left[0]) {
		t.Errorf("stdout = %q, want it to say where the old app is", h.stdout())
	}
	plist, err := os.ReadFile(filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist"))
	if err != nil || !strings.Contains(string(plist), ":/new/bin") {
		t.Errorf("the plist is not the new install's: %v\n%s", err, plist)
	}
	if len(h.loaded) != 2 {
		t.Errorf("bootstrapped %v, want both installs", h.loaded)
	}
}

// Generated/ is the new build's once it is in place, so a file of the old one
// that cannot be deleted is only mentioned.
func TestABuildFinishesWhenTheOldGeneratedCannotBeDeleted(t *testing.T) {
	for _, cmd := range []string{"build", "install"} {
		t.Run(cmd, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			h.write("menubar/Generated/old.swift", "// old")
			menubar := filepath.Join(h.dir, "menubar")
			locked := filepath.Join(menubar, "Generated", "old.swift")
			if out, err := exec.Command("chflags", "uchg", locked).CombinedOutput(); err != nil {
				t.Skipf("chflags: %v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", menubar).Run() })

			if got := h.run(cmd); got != 0 {
				t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
			}
			left, err := filepath.Glob(filepath.Join(menubar, ".perch-build-*"))
			if err != nil || len(left) != 1 {
				t.Fatalf("left beside Generated: %v, %v; want the old one", left, err)
			}
			if !strings.Contains(h.stdout(), "still at "+left[0]) {
				t.Errorf("stdout = %q, want it to say where the old files are", h.stdout())
			}
			if _, err := os.Stat(filepath.Join(menubar, "Generated", "main.swift")); err != nil {
				t.Errorf("the new build is not in place: %v", err)
			}
			if _, err := os.Lstat(locked); !os.IsNotExist(err) {
				t.Errorf("old.swift is still in Generated: %v", err)
			}
			if cmd == "install" && len(h.loaded) != 1 {
				t.Errorf("bootstrapped %v, want the install finished", h.loaded)
			}
		})
	}
}

// Artwork can be exported again while a build compiles. The app gets what was
// checked, not a file caught half written.
func TestInstallBundlesTheArtworkItChecked(t *testing.T) {
	h := newHarness(t, strings.Replace(exampleSpec, "icon: rectangle.3.group", "icon: {asset: logo}", 1))
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewGray(image.Rect(0, 0, 36, 36))); err != nil {
		t.Fatal(err)
	}
	h.write("menubar/Icons/logo.png", art.String())
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		h.write("menubar/Icons/logo.png", "")
		return os.WriteFile(out, []byte("BINARY"), 0o755)
	}
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	b, err := os.ReadFile(filepath.Join(h.home, "Applications", "onto.app", "Contents", "Resources", "logo.png"))
	if err != nil || !bytes.Equal(b, art.Bytes()) {
		t.Errorf("the bundle's logo.png is %d bytes, %v; want the %d that were checked", len(b), err, art.Len())
	}
}

// Whatever becomes of an install, the plist it staged is not left behind.
func TestInstallLeavesNoStagedPlist(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.env.compile = func(context.Context, []string, string) error { return errors.New("swiftc: error: no such module") }
	if got := h.run("install"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	left, err := os.ReadDir(filepath.Join(h.home, "Library", "LaunchAgents"))
	if err != nil || len(left) != 1 || left[0].Name() != "dev.onto.menubar.plist" {
		t.Errorf("LaunchAgents holds %v, %v; want only the plist", left, err)
	}
}

func TestUninstallRemovesBothArtifactsAndBootsOut(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.out.Reset()
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	for _, path := range []string{
		filepath.Join(h.home, "Applications", "onto.app"),
		filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist"),
	} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s survived uninstall", path)
		}
	}
	if !contains(h.booted, "bootout:dev.onto.menubar") {
		t.Errorf("launchctl calls = %v, want a bootout of the label", h.booted)
	}
	if !strings.Contains(h.stdout(), "onto is uninstalled") {
		t.Errorf("stdout = %q", h.stdout())
	}
}

// The spec is edited freely between an install and an uninstall, and app.name is
// what the bundle was called; the plist remembers.
func TestUninstallRemovesTheAppInstalledUnderAnEarlierName(t *testing.T) {
	h := newHarness(t, exampleSpec)
	apps := filepath.Join(h.home, "Applications")
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if left, err := os.ReadDir(apps); err != nil || len(left) != 0 {
		t.Errorf("~/Applications holds %v, %v; want nothing", left, err)
	}
	if !strings.Contains(h.stdout(), "removed "+filepath.Join(apps, "onto.app")) || strings.Contains(h.stdout(), "renamed.app") {
		t.Errorf("stdout = %q, want it to name what it removed", h.stdout())
	}

	// Installed under both names, as when the first one's plist was deleted, both
	// are this app's.
	for _, name := range []string{"renamed", "onto"} {
		if err := os.RemoveAll(filepath.Join(h.home, "Library", "LaunchAgents")); err != nil {
			t.Fatal(err)
		}
		h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: "+name, 1))
		if got := h.run("install"); got != 0 {
			t.Fatalf("install %s: %d\n%s", name, got, h.stderr())
		}
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if left, err := os.ReadDir(apps); err != nil || len(left) != 0 {
		t.Errorf("~/Applications holds %v, %v; want nothing", left, err)
	}
}

// The new plist takes the place of what recorded the app's earlier name, so the
// install that renames it is the last that can remove it.
func TestInstallRemovesTheAppInstalledUnderAnEarlierName(t *testing.T) {
	install := func(t *testing.T, h *harness, name string) {
		t.Helper()
		h.out.Reset()
		h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: "+name, 1))
		if got := h.run("install"); got != 0 {
			t.Fatalf("install %s: %d\n%s", name, got, h.stderr())
		}
		if _, err := os.Stat(filepath.Join(h.home, "Applications", name+".app", "Contents", "MacOS", name)); err != nil {
			t.Errorf("install %s: %v", name, err)
		}
	}
	info := filepath.Join("Applications", "onto.app", "Contents", "Info.plist")
	for name, c := range map[string]struct {
		to     string
		before func(t *testing.T, h *harness)
		left   int // what ~/Applications ends with
		says   string
	}{
		"renamed":           {to: "renamed", left: 1, says: "removed "},
		"in another case":   {to: "Onto", left: 1},
		"now another app's": {to: "renamed", left: 2, says: "belongs to dev.other", before: func(t *testing.T, h *harness) { h.replace(info, "dev.onto.menubar", "dev.other") }},
		"cannot be deleted": {to: "renamed", left: 2, says: "still at ", before: func(t *testing.T, h *harness) { lockInside(t, filepath.Join(h.home, "Applications"), "onto.app") }},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			install(t, h, "onto")
			if c.before != nil {
				c.before(t, h)
			}
			install(t, h, c.to)
			if left, err := os.ReadDir(filepath.Join(h.home, "Applications")); err != nil || len(left) != c.left {
				t.Errorf("~/Applications holds %v, %v; want %d", left, err, c.left)
			}
			if !strings.Contains(h.stdout(), c.says) {
				t.Errorf("stdout = %q, want %q", h.stdout(), c.says)
			}
		})
	}
}

// The plist is the only record of where the app is, so an install that cannot read
// it leaves both as they are.
func TestInstallKeepsAPlistItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any file")
	}
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	if err := os.Chmod(plist, 0); err != nil {
		t.Fatal(err)
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	if got := h.run("install"); got != 1 || !strings.Contains(h.stderr(), "cannot tell whose LaunchAgent") {
		t.Errorf("status = %d, stderr = %q, want a refusal", got, h.stderr())
	}
	if err := os.Chmod(plist, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := h.run("install"); got != 0 {
		t.Fatalf("retry: %d\n%s", got, h.stderr())
	}
	if left, err := os.ReadDir(filepath.Join(h.home, "Applications")); err != nil || len(left) != 1 || left[0].Name() != "renamed.app" {
		t.Errorf("~/Applications holds %v, %v; want only the renamed app", left, err)
	}
}

// launchd runs a plist's Program where it has one, and argv[0] is then only what
// the app is told it is called.
func TestUninstallFindsTheAppByTheProgramLaunchdRuns(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	apps := filepath.Join(h.home, "Applications")
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	program := filepath.Join(apps, "onto.app", "Contents", "MacOS", "onto")
	for _, args := range [][]string{
		{"-insert", "Program", "-string", program, plist},
		{"-replace", "ProgramArguments.0", "-string", "my-widget", plist},
	} {
		if out, err := exec.Command("plutil", args...).CombinedOutput(); err != nil {
			t.Fatalf("plutil: %v: %s", err, out)
		}
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if left, err := os.ReadDir(apps); err != nil || len(left) != 0 {
		t.Errorf("~/Applications holds %v, %v; want nothing", left, err)
	}
}

// The plist spells the home directory as it was at the install, and a later HOME
// may reach the same one by another path.
func TestUninstallFindsTheAppThroughAnotherPathToTheHome(t *testing.T) {
	h := newHarness(t, exampleSpec)
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(h.home, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", link)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	t.Setenv("HOME", h.home)
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	apps := filepath.Join(h.home, "Applications")
	if left, err := os.ReadDir(apps); err != nil || len(left) != 0 {
		t.Errorf("~/Applications holds %v, %v; want nothing", left, err)
	}
	if want := "removed " + filepath.Join(apps, "onto.app"); !strings.Contains(h.stdout(), want) {
		t.Errorf("stdout = %q, want %q", h.stdout(), want)
	}
}

// What the plist names goes to RemoveAll, and anyone can edit a plist.
func TestUninstallRemovesNoProgramOutsideApplications(t *testing.T) {
	for _, bundle := range []string{"elsewhere/onto.app", "Applications/Tools/onto.app", "Applications/../elsewhere/onto.app", "Applications/onto", "Applications/Archive.app"} {
		h := newHarness(t, exampleSpec)
		if got := h.run("install"); got != 0 {
			t.Fatalf("install: %d\n%s", got, h.stderr())
		}
		program := h.home + "/" + bundle + "/Contents/MacOS/onto"
		if err := os.MkdirAll(filepath.Dir(program), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(program, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
		if err := os.WriteFile(plist, []byte(install.AgentPlist("dev.onto.menubar", program, "/bin", "/")), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := h.run("uninstall"); got != 0 || !strings.Contains(h.stdout(), "cannot tell which app was installed") {
			t.Errorf("%s: status = %d, stdout = %q, stderr = %q", bundle, got, h.stdout(), h.stderr())
		}
		if _, err := os.Stat(program); err != nil {
			t.Errorf("%s was removed: %v", bundle, err)
		}
		if _, err := os.Stat(filepath.Join(h.home, "Applications", "onto.app")); err == nil {
			t.Errorf("%s: the app the spec names was left", bundle)
		}
	}
}

// The path in a plist can be spelled in another case and still start the app,
// where the volume ignores case, so it records the app all the same.
func TestAnAppSpelledInAnotherCaseInThePlistIsFound(t *testing.T) {
	for _, cmd := range []string{"install", "uninstall"} {
		t.Run(cmd, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			if got := h.run("install"); got != 0 {
				t.Fatalf("install: %d\n%s", got, h.stderr())
			}
			apps := filepath.Join(h.home, "Applications")
			if _, err := os.Stat(filepath.Join(apps, "onto.APP")); err != nil {
				t.Skip("this volume tells cases apart")
			}
			h.replace("Library/LaunchAgents/dev.onto.menubar.plist", "onto.app/", "onto.APP/")
			h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
			if got := h.run(cmd); got != 0 {
				t.Fatalf("%s: %d\n%s", cmd, got, h.stderr())
			}
			if want := "removed " + filepath.Join(apps, "onto.app"); !strings.Contains(h.stdout(), want) {
				t.Errorf("stdout = %q, want %q", h.stdout(), want)
			}
			if _, err := os.Stat(filepath.Join(apps, "onto.app")); err == nil {
				t.Error("the app under its earlier name was left")
			}
		})
	}
}

// Uninstalling something that was never loaded is the ordinary case after a
// machine restart, so it succeeds and says so.
func TestUninstallSucceedsWhenNothingWasLoaded(t *testing.T) {
	h := newHarness(t, exampleSpec)
	h.env.launchd = notLoaded{}
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if !strings.Contains(h.stdout(), "was not loaded") {
		t.Errorf("stdout = %q, want it to say the label was not loaded", h.stdout())
	}
}

// Without an answer from launchd the agent may still be running, so its files
// stay for another try.
func TestUninstallRemovesNothingWhenLaunchctlCannotRun(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.out.Reset()
	h.env.launchd = nil
	bin := t.TempDir()
	if err := os.Symlink("/usr/bin/plutil", filepath.Join(bin, "plutil")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if got := h.run("uninstall"); got != 1 || !strings.Contains(h.stderr(), "launchctl") {
		t.Fatalf("status = %d, want 1 for launchctl\n%s%s", got, h.stdout(), h.stderr())
	}
	for _, path := range []string{
		filepath.Join(h.home, "Applications", "onto.app"),
		filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was removed: %v", path, err)
		}
	}
	if h.stdout() != "" {
		t.Errorf("stdout = %q, want nothing claimed", h.stdout())
	}
}

// Only an app that says it is this one is perch's to delete or replace. A
// directory of the user's own can have its name.
func TestWhatIsNoAppIsLeftAlone(t *testing.T) {
	h := newHarness(t, exampleSpec)
	kept := filepath.Join(h.home, "Applications", "onto.app", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(kept, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := h.run("uninstall"); got != 0 || !strings.Contains(h.stdout(), "left in place") {
		t.Errorf("uninstall: status = %d, stdout = %q, want it to say what stays", got, h.stdout())
	}
	if got := h.run("install"); got != 1 || !strings.Contains(h.stderr(), "not an app perch installed") {
		t.Errorf("install: status = %d, stderr = %q, want a refusal", got, h.stderr())
	}
	if body, err := os.ReadFile(kept); err != nil || string(body) != "mine" {
		t.Errorf("the user's file holds %q, %v", body, err)
	}
}

// What a partly deleted app leaves is a directory, so the plist naming this path
// does not make a file or a link there the app's.
func TestWhatTookARecordedAppsPlaceIsLeftAlone(t *testing.T) {
	for name, put := range map[string]func(path string) error{
		"a file":                     func(path string) error { return os.WriteFile(path, []byte("mine"), 0o644) },
		"a link that leads nowhere":  func(path string) error { return os.Symlink("nowhere", path) },
		"a link to another's folder": func(path string) error { return os.Symlink(t.TempDir(), path) },
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			if got := h.run("install"); got != 0 {
				t.Fatalf("install: %d\n%s", got, h.stderr())
			}
			app := filepath.Join(h.home, "Applications", "onto.app")
			if err := errors.Join(os.Rename(app, filepath.Join(h.home, "moved.app")), put(app)); err != nil {
				t.Fatal(err)
			}
			if got := h.run("install"); got != 1 || !strings.Contains(h.stderr(), "move it out of the way") {
				t.Errorf("install: status = %d, stderr = %q, want a refusal", got, h.stderr())
			}
			h.booted = nil
			if got := h.run("uninstall"); got != 0 || !strings.Contains(h.stdout(), "left in place") {
				t.Errorf("uninstall: status = %d, stdout = %q, stderr = %q, want it to say what stays", got, h.stdout(), h.stderr())
			}
			if _, err := os.Lstat(app); err != nil {
				t.Errorf("it was removed: %v", err)
			}
			if len(h.booted) != 1 {
				t.Errorf("launchctl calls = %v, want the agent unloaded", h.booted)
			}
			if left, err := os.ReadDir(filepath.Join(h.home, "Library", "LaunchAgents")); err != nil || len(left) != 0 {
				t.Errorf("LaunchAgents holds %v, %v; want nothing", left, err)
			}
		})
	}
}

// The plist is what finds an app installed under an earlier name, so it stays,
// and the agent with it, while either cannot be read.
func TestUninstallCanBeRetriedWhenItCannotTellWhoseTheAppIs(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any file")
	}
	for _, unreadable := range []string{"Applications/onto.app/Contents/Info.plist", "Applications/onto.app/Contents", "Library/LaunchAgents/dev.onto.menubar.plist"} {
		t.Run(filepath.Base(unreadable), func(t *testing.T) {
			h := newHarness(t, exampleSpec)
			if got := h.run("install"); got != 0 {
				t.Fatalf("install: %d\n%s", got, h.stderr())
			}
			h.booted = nil
			h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
			path := filepath.Join(h.home, unreadable)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, info.Mode()) })
			if got := h.run("uninstall"); got != 1 || !strings.Contains(h.stderr(), "nothing was removed") {
				t.Errorf("status = %d, stderr = %q, want a refusal", got, h.stderr())
			}
			if len(h.booted) != 0 {
				t.Errorf("launchctl calls = %v, want the agent left loaded", h.booted)
			}
			if err := os.Chmod(path, info.Mode()); err != nil {
				t.Fatal(err)
			}
			if got := h.run("uninstall"); got != 0 {
				t.Fatalf("retry: status = %d\n%s", got, h.stderr())
			}
			for _, dir := range []string{"Applications", "Library/LaunchAgents"} {
				if left, err := os.ReadDir(filepath.Join(h.home, dir)); err != nil || len(left) != 0 {
					t.Errorf("~/%s holds %v, %v; want nothing", dir, left, err)
				}
			}
		})
	}
}

// Part of an app may have lost what says whose it is, so it is not left where
// the app was, and the command says where it is.
func TestUninstallSaysWhereAnAppItCannotDeleteIs(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	apps := filepath.Join(h.home, "Applications")
	lockInside(t, apps, "onto.app")
	got := h.run("uninstall")
	left, err := os.ReadDir(apps)
	if err != nil || len(left) != 1 || !strings.HasPrefix(left[0].Name(), ".perch-old-") {
		t.Fatalf("~/Applications holds %v, %v; want only what is left of the app", left, err)
	}
	if got != 1 || !strings.Contains(h.stderr(), "still at "+filepath.Join(apps, left[0].Name())) {
		t.Errorf("status = %d, stderr = %q, want it to say where the app is", got, h.stderr())
	}
	if left, err := os.ReadDir(filepath.Join(h.home, "Library", "LaunchAgents")); err != nil || len(left) != 0 {
		t.Errorf("LaunchAgents holds %v, %v; want no plist for an app that is gone", left, err)
	}
}

// lockInside puts a file in a bundle that nothing can delete until the test ends.
func lockInside(t *testing.T, apps, bundle string) {
	t.Helper()
	locked := filepath.Join(apps, bundle, "Contents", "locked")
	if err := os.WriteFile(locked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("chflags", "uchg", locked).CombinedOutput(); err != nil {
		t.Skipf("chflags: %v: %s", err, out)
	}
	t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", apps).Run() })
}

// bootout answers before launchd has let go of the agent, which may be running
// from the app until it does.
func TestUninstallRemovesNothingWhileLaunchdHoldsTheAgent(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	app := filepath.Join(h.home, "Applications", "onto.app")
	h.env.launchd = holding{h, func() bool { return true }}
	if got := h.run("uninstall"); got != 1 || !strings.Contains(h.stderr(), "nothing was removed: launchd still holds dev.onto.menubar") {
		t.Errorf("status = %d, stderr = %q, want it to say launchd holds the agent", got, h.stderr())
	}
	for _, path := range []string{app, filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was removed: %v", path, err)
		}
	}

	checks := 0
	h.env.launchd = holding{h, func() bool {
		if _, err := os.Stat(app); err != nil {
			t.Errorf("the app was removed first: %v", err)
		}
		checks++
		return checks < 3
	}}
	if got := h.run("uninstall"); got != 0 || checks != 3 {
		t.Errorf("status = %d after %d checks, want 0 after 3\n%s", got, checks, h.stderr())
	}
}

// holding is a launchd that has the label for as long as held says.
type holding struct {
	*harness
	held func() bool
}

func (l holding) Loaded(string, time.Duration) (bool, error) { return l.held(), nil }

// Removing an app needs only where it went, so source artwork that has moved
// since the install does not keep it on the machine.
func TestUninstallSurvivesMissingSourceArtwork(t *testing.T) {
	h := newHarness(t, "app: {name: onto, id: dev.onto.menubar, icon: {asset: gone}, interval: 5s}\nuse: [{template: nowhere}]\n")
	if got := h.run("uninstall"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if !strings.Contains(h.stdout(), "onto is uninstalled") {
		t.Errorf("stdout = %q", h.stdout())
	}
}

type notLoaded struct{}

func (notLoaded) Loaded(string, time.Duration) (bool, error) { return false, nil }
func (notLoaded) Bootout(string) error                       { return errors.New("no such process") }
func (notLoaded) Bootstrap(string) error                     { return nil }
func (notLoaded) Disabled(string) (bool, error)              { return false, nil }
func (notLoaded) Enable(string) error                        { return nil }
func (notLoaded) Disable(string) error                       { return nil }

// uninstall reads the spec for the two paths it removes, so a spec it cannot
// read has to stop it rather than have it guess.
func TestUninstallRefusesWithoutASpec(t *testing.T) {
	h := newHarness(t, "")
	if got := h.run("uninstall"); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), project.SpecFile) {
		t.Errorf("stderr = %q, want it to name the file", h.stderr())
	}
}

func TestRunCompilesAndStartsTheBinary(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("run"); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if len(h.booted) != 1 {
		t.Fatalf("started %v, want one binary", h.booted)
	}
	if filepath.Base(h.booted[0]) != "onto" {
		t.Errorf("started %q, want the app's executable", h.booted[0])
	}
	// perch run must not install anything.
	if _, err := os.Stat(filepath.Join(h.home, "Applications", "onto.app")); err == nil {
		t.Error("perch run wrote into ~/Applications")
	}
	if _, err := os.Stat(filepath.Join(h.home, "Library", "LaunchAgents")); err == nil {
		t.Error("perch run wrote a LaunchAgent")
	}
}

func TestSchemaWritesToStdoutOrAFile(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"schema"}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if !strings.HasPrefix(h.stdout(), "{") || !strings.Contains(h.stdout(), `"menubar.yaml"`) {
		t.Errorf("stdout = %.60q, want the schema", h.stdout())
	}

	h.out.Reset()
	out := filepath.Join(h.dir, "menubar.schema.json")
	if got := run([]string{"schema", "-o", out}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("no schema written: %v", err)
	}
	if len(body) == 0 || h.stdout() != "" {
		t.Errorf("with -o the schema still went to stdout: %.60q", h.stdout())
	}
}

// An editor reads the schema that is there, so it is replaced whole and never
// emptied to be filled again. A reader that opened the old one still has all of it.
func TestSchemaReplacesAFileWhole(t *testing.T) {
	for _, linked := range []bool{false, true} {
		h := newHarness(t, "")
		path := "menubar.schema.json"
		if linked {
			path = "shared/mine.json"
		}
		h.write(path, "old")
		if linked {
			if err := os.Symlink(path, filepath.Join(h.dir, "menubar.schema.json")); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
		old, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer old.Close()
		if got := h.run("schema", "-o", "menubar.schema.json"); got != 0 {
			t.Fatalf("linked %v: status = %d\n%s", linked, got, h.stderr())
		}
		if was, err := io.ReadAll(old); err != nil || string(was) != "old" {
			t.Errorf("linked %v: the old file was written over: %.60q, %v", linked, was, err)
		}
		if body, err := os.ReadFile(path); err != nil || string(body) != schema.JSON() {
			t.Errorf("linked %v: the file holds %.60q, %v", linked, body, err)
		}
		if info, err := os.Stat(path); err != nil || info.Mode() != 0o600 {
			t.Errorf("linked %v: %v, %v; want its mode kept", linked, info.Mode(), err)
		}
		if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".perch-*")); len(left) != 0 {
			t.Errorf("linked %v: left %v", linked, left)
		}
	}
}

// full is a file on a volume with no room left.
type full struct{}

func (full) Write([]byte) (int, error) { return 0, syscall.ENOSPC }

// What these print is redirected into a file, and the exit status is all that
// says the file is whole.
func TestShapeAndSchemaFailWhenTheirOutputCannotBeWritten(t *testing.T) {
	h := newHarness(t, "")
	h.write("one.json", `{"a": 1}`)
	h.env.out = full{}
	for _, args := range [][]string{{"shape", "-sample", "one.json"}, {"schema"}, {"schema", "-template"}} {
		h.errOut.Reset()
		if got := run(args, h.env); got != 1 || !strings.Contains(h.stderr(), "no space left") {
			t.Errorf("%v: status = %d, stderr = %q, want the failed write", args, got, h.stderr())
		}
	}
}

func TestShapeReadsSamplesAndRunsCommands(t *testing.T) {
	h := newHarness(t, "")
	sample := filepath.Join(h.dir, "one.json")
	if err := os.WriteFile(sample, []byte(`{"jobs": [{"id": "j1"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"shape", "-sample", sample}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	want := "shape:\n  jobs: [{id: string}]\n"
	if h.stdout() != want {
		t.Errorf("\n got %q\nwant %q", h.stdout(), want)
	}

	// Two sources union, which is the reason both flags repeat.
	h.out.Reset()
	second := filepath.Join(h.dir, "two.json")
	if err := os.WriteFile(second, []byte(`{"pruned": 3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"shape", "-sample", sample, "-sample", second, "-from", `echo '{"extra":true}'`}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	for _, field := range []string{"jobs:", "pruned: int", "extra: bool"} {
		if !strings.Contains(h.stdout(), field) {
			t.Errorf("stdout = %q, want it to include %q", h.stdout(), field)
		}
	}
}

// A run watch repairs bytes that are not UTF-8 and an http watch drops the whole
// body, which is what a sample file may be.
func TestShapeRepairsACommandsBytesButNotAFiles(t *testing.T) {
	h := newHarness(t, "")
	h.write("latin1.json", "{\"name\": \"Andr\xe9\"}")
	sample := filepath.Join(h.dir, "latin1.json")
	if got := run([]string{"shape", "-from", `cat "` + sample + `"`}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if want := "shape:\n  name: string\n"; h.stdout() != want {
		t.Errorf("stdout = %q, want %q", h.stdout(), want)
	}
	if got := run([]string{"shape", "-sample", sample}, h.env); got == 0 || !strings.Contains(h.stderr(), "not UTF-8") {
		t.Errorf("a file: status = %d, stderr = %q, want it refused as not UTF-8", got, h.stderr())
	}
}

// -C is git's: the command works as if it had been started there.
func TestShapeAndSchemaWorkInTheDirectoryGiven(t *testing.T) {
	h := newHarness(t, "")
	h.write("widget/sample.json", `{"a": 1}`)
	h.write("widget/from here.json", `{"b": 1}`)
	widget := filepath.Join(h.dir, "widget")
	if got := run([]string{"shape", "-C", "widget", "-sample", "sample.json", "-from", `cat "from here.json"`}, h.env); got != 0 {
		t.Fatalf("shape: status = %d, want 0\n%s", got, h.stderr())
	}
	for _, field := range []string{"a: int", "b: int"} {
		if !strings.Contains(h.stdout(), field) {
			t.Errorf("stdout = %q, want it to include %q", h.stdout(), field)
		}
	}
	if got := run([]string{"schema", "-C", widget, "-o", "out.json"}, h.env); got != 0 {
		t.Fatalf("schema: status = %d, want 0\n%s", got, h.stderr())
	}
	if _, err := os.Stat(filepath.Join(h.dir, "widget", "out.json")); err != nil {
		t.Errorf("no schema in the directory given: %v", err)
	}
	// An absolute path is itself wherever the command starts.
	if got := run([]string{"shape", "-C", widget, "-sample", filepath.Join(widget, "sample.json")}, h.env); got != 0 {
		t.Errorf("absolute sample: status = %d, want 0\n%s", got, h.stderr())
	}
}

// The file system follows a link before the .. after it, and so does a command
// started in the directory; joining the two paths as text would not.
func TestShapeAndSchemaFollowALinkBeforeDotDot(t *testing.T) {
	h := newHarness(t, "")
	h.write("shared/fleet/x", "")
	h.write("shared/healthy.json", `{"right": 1}`)
	h.write("project/healthy.json", `{"wrong": 1}`)
	if err := os.Symlink("../shared/fleet", filepath.Join(h.dir, "project", "fixtures")); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"shape", "-C", "project", "-sample", "fixtures/../healthy.json"}, h.env); got != 0 {
		t.Fatalf("shape: status = %d, want 0\n%s", got, h.stderr())
	}
	if want := "shape:\n  right: int\n"; h.stdout() != want {
		t.Errorf("stdout = %q, want %q", h.stdout(), want)
	}
	if got := run([]string{"schema", "-C", filepath.Join(h.dir, "project"), "-o", "fixtures/../out.json"}, h.env); got != 0 {
		t.Fatalf("schema: status = %d, want 0\n%s", got, h.stderr())
	}
	if _, err := os.Stat(filepath.Join(h.dir, "shared", "out.json")); err != nil {
		t.Errorf("the schema is not where the link leads: %v", err)
	}
	// The same holds for -C itself.
	h.out.Reset()
	if got := run([]string{"shape", "-C", h.dir + "/project/fixtures/..", "-sample", "healthy.json"}, h.env); got != 0 || !strings.Contains(h.stdout(), "right") {
		t.Errorf("-C through the link: status = %d, stdout = %q, stderr = %q", got, h.stdout(), h.stderr())
	}
}

// A project keeps its own tools on PATH as bin, which is the project's bin
// however perch got there.
func TestShapeFindsACommandThroughARelativePATHEntry(t *testing.T) {
	h := newHarness(t, "")
	h.write("project/bin/status", "#!/bin/sh\necho '{\"a\": 1}'\n")
	if err := os.Chmod(filepath.Join(h.dir, "project", "bin", "status"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "bin:/usr/bin:/bin")
	if got := run([]string{"shape", "-C", "project", "-from", "status"}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	if want := "shape:\n  a: int\n"; h.stdout() != want {
		t.Errorf("stdout = %q, want %q", h.stdout(), want)
	}
}

// A watch's relative command is read against the app's working directory, so
// the app has to start in the project, as it does when perch is run from there.
func TestRunStartsTheAppInTheDirectoryGiven(t *testing.T) {
	h := newHarness(t, "")
	h.write("project/"+project.SpecFile, exampleSpec)
	h.env.start = nil
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		return os.WriteFile(out, []byte("#!/bin/sh\n{ /bin/pwd -P; echo \"$PWD\"; } > \"$HOME/where\"\n"), 0o755)
	}
	if got := run([]string{"run", "-C", "project"}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	dir := filepath.Join(h.dir, "project")
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	where, err := os.ReadFile(filepath.Join(h.home, "where"))
	if want := real + "\n" + dir + "\n"; err != nil || string(where) != want {
		t.Errorf("the app ran in %q, %v; want %q", where, err, want)
	}
}

// The block is meant to be pasted under a watch, so it comes out indented by
// the two spaces that puts it at.
func TestShapeIndentsForPasting(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"shape", "-from", `echo '{"a":{"b":1}}'`}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	want := "shape:\n  a: {b: int}\n"
	if h.stdout() != want {
		t.Errorf("\n got %q\nwant %q", h.stdout(), want)
	}

	// A block that does not fit on one line is indented under its own key, so
	// every line past the first still lands under a watch at two spaces.
	h.out.Reset()
	if got := run([]string{"shape", "-from", `echo '{"a":{"b":{"c":1}},"d":2}'`}, h.env); got != 0 {
		t.Fatalf("status = %d, want 0\n%s", got, h.stderr())
	}
	want = "shape:\n  a:\n    b: {c: int}\n  d: int\n"
	if h.stdout() != want {
		t.Errorf("\n got %q\nwant %q", h.stdout(), want)
	}
}

func TestShapeNeedsASource(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"shape"}, h.env); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), "--from") || !strings.Contains(h.stderr(), "--sample") {
		t.Errorf("stderr = %q, want it to name both flags", h.stderr())
	}
}

// A command that fails writes its complaint to stderr, which is the only place
// the reason there is nothing to read is ever stated.
func TestShapeCarriesTheCommandsComplaint(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"shape", "-from", "sh -c exit1"}, h.env); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	h.errOut.Reset()
	if got := run([]string{"shape", "-from", `sh -c echo_this_is_not_a_command`}, h.env); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), "not found") && !strings.Contains(h.stderr(), "echo_this_is_not_a_command") {
		t.Errorf("stderr = %q, want the shell's own complaint", h.stderr())
	}
}

// A script may leave a helper running that holds its output open. The watch
// gives that a second and reads what the script printed, so shape does too.
func TestShapeDoesNotWaitForWhatTheCommandLeftRunning(t *testing.T) {
	h := newHarness(t, "")
	h.write("status.sh", "sleep 30 &\necho $! > pid\necho '{\"a\": 1}'\nexit $1\n")
	stopSleep := func() {
		if body, err := os.ReadFile(filepath.Join(h.dir, "pid")); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(body))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	}
	began := time.Now()
	got := run([]string{"shape", "-from", "sh status.sh 0"}, h.env)
	stopSleep()
	if want := "shape:\n  a: int\n"; got != 0 || h.stdout() != want {
		t.Errorf("status = %d, stdout = %q, stderr = %q, want %q", got, h.stdout(), h.stderr(), want)
	}
	got = run([]string{"shape", "-from", "sh status.sh 3"}, h.env)
	stopSleep()
	if got != 1 || !strings.Contains(h.stderr(), "exit status 3") {
		t.Errorf("a failure: status = %d, stderr = %q, want it reported", got, h.stderr())
	}
	if took := time.Since(began); took > 20*time.Second {
		t.Errorf("took %v, as long as the helpers", took)
	}
}

func TestShapeReportsAMissingSample(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"shape", "-sample", filepath.Join(h.dir, "nope.json")}, h.env); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), "nope.json") {
		t.Errorf("stderr = %q, want it to name the missing file", h.stderr())
	}
}

func TestShapeRejectsAnEmptyCommand(t *testing.T) {
	h := newHarness(t, "")
	if got := run([]string{"shape", "-from", "   "}, h.env); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if !strings.Contains(h.stderr(), "argv") {
		t.Errorf("stderr = %q, want it to say what --from takes", h.stderr())
	}
}

// A bad flag reports rather than exiting the process, so the status is the
// usage one and nothing is emitted.
func TestBadFlagsFailWithoutRunning(t *testing.T) {
	for _, args := range [][]string{
		{"build", "-nope"},
		{"schema", "-nope"},
		{"shape", "-nope"},
		{"install", "-nope"},
	} {
		h := newHarness(t, exampleSpec)
		if got := run(append(args, "-C", h.dir), h.env); got != 2 {
			t.Errorf("%v: status = %d, want 2", args, got)
		}
		if h.stdout() != "" {
			t.Errorf("%v: stdout = %q, want nothing to have run", args, h.stdout())
		}
	}
}

// The flag package stops at the first positional argument, so a -C after one
// would otherwise go unread and the command act on the current directory.
func TestAStrayArgumentFailsWithoutRunning(t *testing.T) {
	for _, cmd := range []string{"init", "build", "run", "install", "uninstall", "shape", "schema"} {
		h := newHarness(t, exampleSpec)
		t.Chdir(h.dir)
		if got := run([]string{cmd, "widget", "-C", "../widget"}, h.env); got != 2 {
			t.Errorf("%s: status = %d, want 2", cmd, got)
		}
		if h.stdout() != "" || len(h.booted) != 0 {
			t.Errorf("%s: stdout = %q, launched %v, want nothing to have run", cmd, h.stdout(), h.booted)
		}
		if !strings.Contains(h.stderr(), "unexpected argument: widget") {
			t.Errorf("%s: stderr = %q, want it to name the argument", cmd, h.stderr())
		}
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// Everything above replaces these, so nothing else would notice a default left
// nil — which reaches the user as a crash on the one path tests never take.
func TestUnsetSeamsFallBackToTheRealThing(t *testing.T) {
	e := &env{out: &strings.Builder{}, err: &strings.Builder{}}
	if _, ok := e.launchctl().(*install.CLI); !ok {
		t.Errorf("launchctl() = %T, want the real launchctl", e.launchctl())
	}
	if w := e.waiter(); w.For == 0 || w.Now == nil || w.Sleep == nil {
		t.Errorf("waiter() = %+v, want DefaultWait", w.For)
	}

	dir := t.TempDir()
	bin := filepath.Join(dir, "prog")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := catchStops()
	defer s.release()
	if err := e.run(bin, s); err != nil {
		t.Errorf("run(%s): %v", bin, err)
	}
	if err := e.run(filepath.Join(dir, "not-there"), s); err == nil {
		t.Error("running a binary that is not there reported success")
	}
}
