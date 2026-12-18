package main

import (
	"os"
	"os/signal"
	"path/filepath"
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
