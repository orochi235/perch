package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/project"
)

// Ctrl-C is how perch run says to stop it, so it has to take the temporary
// bundle with it.
func TestStoppingRunRemovesTheBundle(t *testing.T) {
	h := newHarness(t, exampleSpec)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	h.env.start = nil
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		return os.WriteFile(out, []byte("#!/bin/sh\nkill -INT $PPID\nexec sleep 20\n"), 0o755)
	}
	if got := h.run("run"); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "perch-run-*")); len(left) != 0 {
		t.Errorf("left %v behind", left)
	}
}

// Ctrl-C reaches the app and perch at once, and the app may be gone before perch
// hears of it. A crash is also a signal, but not one the user sent.
func TestTheAppsOwnSignalTellsAStopFromACrash(t *testing.T) {
	for sig, want := range map[string]int{"INT": 130, "TERM": 143, "ABRT": 1} {
		h := newHarness(t, exampleSpec)
		h.env.start = nil
		h.env.compile = func(_ context.Context, _ []string, out string) error {
			return os.WriteFile(out, []byte("#!/bin/sh\nkill -"+sig+" $$\n"), 0o755)
		}
		if got := h.run("run"); got != want || (h.stderr() == "") != (want > 1) {
			t.Errorf("%s: status = %d, stderr = %q, want %d", sig, got, h.stderr(), want)
		}
	}
}

// stopsAt is a stdout that sends perch a Ctrl-C when at is first written to it.
type stopsAt struct {
	t    *testing.T
	at   string
	done bool
}

func (s *stopsAt) Write(b []byte) (int, error) {
	if !s.done && strings.Contains(string(b), s.at) {
		s.done = true
		interrupt(s.t)
		time.Sleep(200 * time.Millisecond)
	}
	return len(b), nil
}

// Generated/ is meant to be committed, so from the wait for another build until
// its last file is listed, a stop ends perch only once its staging is gone.
func TestStoppingEmissionLeavesNothingStaged(t *testing.T) {
	for _, cmd := range []string{"build", "run", "install"} {
		for _, at := range []string{"waiting for another build", "main.swift"} {
			h := newHarness(t, exampleSpec)
			menubar := filepath.Join(h.dir, "menubar")
			if err := os.Mkdir(menubar, 0o755); err != nil {
				t.Fatal(err)
			}
			if at != "main.swift" {
				unlock, err := files.LockDir(t.Context(), menubar, func() {})
				if err != nil {
					t.Fatal(err)
				}
				defer unlock()
			}
			h.env.out = &stopsAt{t: t, at: at}
			if got := h.run(cmd); got != 130 || h.stderr() != "" {
				t.Errorf("%s: %s: status = %d, stderr = %q, want a quiet 130", cmd, at, got, h.stderr())
			}
			if left, _ := filepath.Glob(filepath.Join(menubar, ".perch-build-*")); len(left) != 0 {
				t.Errorf("%s: %s: left %v behind", cmd, at, left)
			}
			if len(h.booted) != 0 {
				t.Errorf("%s: %s: went on to %v", cmd, at, h.booted)
			}
		}
	}
}

func TestStoppingABuildRemovesWhatItStaged(t *testing.T) {
	for _, cmd := range []string{"run", "install"} {
		for _, during := range []string{"compile", "sign"} {
			h := newHarness(t, exampleSpec)
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			// As the real tools do: end with the build, and complain of it.
			tool := func(ctx context.Context) error {
				interrupt(t)
				<-ctx.Done()
				return errors.New("signal: terminated")
			}
			if during == "compile" {
				h.env.compile = func(ctx context.Context, _ []string, _ string) error { return tool(ctx) }
			} else {
				h.env.sign = func(ctx context.Context, _, _ string) error { return tool(ctx) }
			}
			if got := h.run(cmd); got != 130 || h.stderr() != "" {
				t.Errorf("%s: %s: status = %d, stderr = %q, want a quiet 130", cmd, during, got, h.stderr())
			}
			if len(h.booted) != 0 || len(h.loaded) != 0 {
				t.Errorf("%s: %s: went on to launch %v %v", cmd, during, h.booted, h.loaded)
			}
			for _, pattern := range []string{filepath.Join(tmp, "perch-run-*"), filepath.Join(h.home, "Applications", ".perch-build-*")} {
				if left, _ := filepath.Glob(pattern); len(left) != 0 {
					t.Errorf("%s: %s: left %v behind", cmd, during, left)
				}
			}
		}
	}
}

// Generated/ is committed, so Ctrl-C while it is replaced has to leave a whole
// build there and nothing beside it.
func TestStoppingAWriteFinishesIt(t *testing.T) {
	for _, cmd := range []string{"build", "run", "install"} {
		h := newHarness(t, exampleSpec)
		h.write("menubar/Generated/old.swift", "// old")
		h.env.write = func(p *project.Project, files []backend.File) error {
			interrupt(t)
			time.Sleep(50 * time.Millisecond)
			return p.WriteGenerated(files)
		}
		if got := h.run(cmd); got != 130 || h.stderr() != "" {
			t.Errorf("%s: status = %d, stderr = %q, want a quiet 130", cmd, got, h.stderr())
		}
		if len(h.sources) != 0 {
			t.Errorf("%s: went on to compile %v", cmd, h.sources)
		}
		beside, err := os.ReadDir(filepath.Join(h.dir, "menubar"))
		if err != nil || len(beside) != 1 {
			t.Errorf("%s: menubar/ holds %v, %v, want only Generated", cmd, beside, err)
		}
		if _, err := os.Stat(filepath.Join(h.dir, "menubar", "Generated", "main.swift")); err != nil {
			t.Errorf("%s: the new build is not in place: %v", cmd, err)
		}
		if _, err := os.Stat(filepath.Join(h.dir, "menubar", "Generated", "old.swift")); err == nil {
			t.Errorf("%s: Generated still holds the old build's file", cmd)
		}
	}
}

// A signature is the last thing before the old app is replaced, so a stop there
// is the latest one that has to leave everything as it was.
func TestStoppingASignatureKeepsTheOldInstall(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	bin := filepath.Join(h.home, "Applications", "onto.app", "Contents", "MacOS", "onto")
	plist := filepath.Join(h.home, "Library", "LaunchAgents", "dev.onto.menubar.plist")
	was, err := os.ReadFile(plist)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", os.Getenv("PATH")+":/another") // so a new plist would differ
	h.env.compile = func(_ context.Context, _ []string, out string) error {
		return os.WriteFile(out, []byte("NEWER"), 0o755)
	}
	// The signature itself is finished, and reports no error.
	h.env.sign = func(ctx context.Context, _, _ string) error {
		interrupt(t)
		<-ctx.Done()
		return nil
	}
	if got := h.run("install"); got != 130 {
		t.Errorf("status = %d, want 130\n%s", got, h.stderr())
	}
	if body, err := os.ReadFile(bin); err != nil || string(body) != "BINARY" {
		t.Errorf("installed binary = %q, %v; want the old one", body, err)
	}
	if body, err := os.ReadFile(plist); err != nil || string(body) != string(was) {
		t.Errorf("the plist changed, %v:\n%s", err, body)
	}
}

// By the time the new app is in place the old one is gone, and launchd still
// starts that one until it is told otherwise.
func TestStoppingAPublishedInstallStillLoadsIt(t *testing.T) {
	h := newHarness(t, exampleSpec)
	if got := h.run("install"); got != 0 {
		t.Fatalf("install: %d\n%s", got, h.stderr())
	}
	h.write(project.SpecFile, strings.Replace(exampleSpec, "name: onto", "name: renamed", 1))
	lc := &interrupted{harness: h}
	h.env.launchd = lc
	h.env.out = &stopsAt{t: t, at: "renamed.app"} // said once it is published
	if got := h.run("install"); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if got := strings.Join(lc.calls, " "); got != "bootout enable bootstrap disable" {
		t.Errorf("launchctl calls = %q, want the whole reload", got)
	}
	if left, err := os.ReadDir(filepath.Join(h.home, "Applications")); err != nil || len(left) != 1 || left[0].Name() != "renamed.app" {
		t.Errorf("~/Applications holds %v, %v; want only the renamed app", left, err)
	}
}

// The app must not flash up after the user has already stopped perch.
func TestAStopBeforeTheChildKeepsItFromStarting(t *testing.T) {
	s := catchStops()
	defer s.release()
	interrupt(t)
	<-s.ctx.Done()
	c := exec.Command("true")
	if err := s.runChild(c); err != (stopped{syscall.SIGINT}) {
		t.Errorf("runChild = %v, want the stop", err)
	}
	if c.Process != nil {
		t.Error("the child was started")
	}
}

// interrupt sends perch a Ctrl-C and returns once it has been delivered.
// Where there is no context to wait on, stops hears of it a moment later.
func interrupt(t *testing.T) {
	t.Helper()
	seen := make(chan os.Signal, 1)
	signal.Notify(seen, syscall.SIGINT)
	defer signal.Stop(seen)
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	<-seen
}

// interrupted is a launchd that has the label off at login, and a Ctrl-C that
// lands during one of its calls.
type interrupted struct {
	*harness
	during string
	calls  []string
}

func (i *interrupted) call(name string) error {
	i.calls = append(i.calls, name)
	if name == i.during {
		interrupt(i.t)
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

func (i *interrupted) Bootout(string) error          { return i.call("bootout") }
func (i *interrupted) Disabled(string) (bool, error) { return true, nil }
func (i *interrupted) Enable(string) error           { return i.call("enable") }
func (i *interrupted) Bootstrap(string) error        { return i.call("bootstrap") }
func (i *interrupted) Disable(string) error          { return i.call("disable") }

// Once the old agent is out, a stop would leave the app not running, or on at
// login when its owner turned that off.
func TestStoppingAReloadFinishesIt(t *testing.T) {
	for _, during := range []string{"bootout", "enable", "bootstrap"} {
		h := newHarness(t, exampleSpec)
		lc := &interrupted{harness: h, during: during}
		h.env.launchd = lc
		if got := h.run("install"); got != 130 || h.stderr() != "" {
			t.Errorf("%s: status = %d, stderr = %q, want a quiet 130", during, got, h.stderr())
		}
		if got := strings.Join(lc.calls, " "); got != "bootout enable bootstrap disable" {
			t.Errorf("%s: launchctl calls = %q, want the whole reload", during, got)
		}
		if !strings.Contains(h.stdout(), "onto is running") {
			t.Errorf("%s: stdout = %q, want it to say the app is running", during, h.stdout())
		}
	}
}
