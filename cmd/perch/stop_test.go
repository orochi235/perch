package main

import (
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Ctrl-C is how perch run says to stop it, so it has to take the temporary
// bundle with it.
func TestStoppingRunRemovesTheBundle(t *testing.T) {
	h := newHarness(t, exampleSpec)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	h.env.start = nil
	h.env.compile = func(_ []string, out string) error {
		return os.WriteFile(out, []byte("#!/bin/sh\nkill -INT $PPID\nexec sleep 20\n"), 0o755)
	}
	if got := h.run("run"); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "perch-run-*")); len(left) != 0 {
		t.Errorf("left %v behind", left)
	}
}

func TestStoppingACompileRemovesWhatItStaged(t *testing.T) {
	for _, cmd := range []string{"run", "install"} {
		h := newHarness(t, exampleSpec)
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		h.env.compile = func([]string, string) error {
			seen := make(chan os.Signal, 1)
			signal.Notify(seen, syscall.SIGINT)
			defer signal.Stop(seen)
			if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
				return err
			}
			<-seen
			return nil
		}
		if got := h.run(cmd); got != 130 {
			t.Errorf("%s: status = %d, want 130\n%s", cmd, got, h.stderr())
		}
		if len(h.booted) != 0 || len(h.loaded) != 0 {
			t.Errorf("%s: went on to launch %v %v", cmd, h.booted, h.loaded)
		}
		for _, pattern := range []string{filepath.Join(tmp, "perch-run-*"), filepath.Join(h.home, "Applications", ".perch-build-*")} {
			if left, _ := filepath.Glob(pattern); len(left) != 0 {
				t.Errorf("%s: left %v behind", cmd, left)
			}
		}
	}
}

// interrupt sends perch a Ctrl-C and returns once it has been delivered.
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
