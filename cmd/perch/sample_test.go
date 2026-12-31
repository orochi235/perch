package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A sample is only worth having when the watch would get the same, so each case
// is something Watcher.run in Runtime.swift does with a command.
func TestSampleRunsACommandAsARunWatchDoes(t *testing.T) {
	h := newHarness(t, "")
	for name, body := range map[string]string{
		"bin/greet":     "#!/bin/sh\necho \"$GREETING, $1\"\n",
		"bin/plain":     "echo \"plain $1\"\n", // no #! line
		"bin/a=b":       "#!/bin/sh\necho ran\n",
		"shadow/greet":  "",
		"bin/noisy":     "#!/bin/sh\nhead -c 5000000 /dev/zero >&2\necho quiet\n",
		"bin/long":      "#!/bin/sh\nhead -c 4194304 /dev/zero | tr '\\0' x\nprintf \"$1\"\n",
		"bin/stuck":     "#!/bin/sh\necho waiting for the daemon >&2\nsleep 60 & echo $! > \"$1\"\nwait\n",
		"bin/complains": "#!/bin/sh\necho no such job >&2\nexit 3\n",
	} {
		h.write(name, body)
		mode := os.FileMode(0o755)
		if strings.HasPrefix(name, "shadow/") {
			mode = 0o644
		}
		if err := os.Chmod(filepath.Join(h.dir, name), mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("GREETING", "hello")

	for name, c := range map[string]struct {
		argv    []string
		out     string
		wantErr string
	}{
		"settings ahead of the command": {argv: []string{"GREETING=hi", "A=", "bin/greet", "B=1"}, out: "hi, B=1\n"},
		"a PATH set for the command":    {argv: []string{"PATH=shadow:bin:/usr/bin:/bin", "greet", "you"}, out: "hello, you\n"},
		"an empty PATH entry":           {argv: []string{"PATH=nowhere:", "bin/greet", "you"}, out: "hello, you\n"},
		"a brace is only text":          {argv: []string{"{{name=value}}", "printenv", "{{name"}, out: "value}}\n"},
		"a brace setting alone":         {argv: []string{"{{name=value}}"}, wantErr: "names no command"},
		"a path holding =":              {argv: []string{filepath.Join(h.dir, "bin", "a=b")}, out: "ran\n"},
		"no #! line":                    {argv: []string{"PATH=bin:/usr/bin:/bin", "plain", "text"}, out: "plain text\n"},
		"a loud stderr":                 {argv: []string{"bin/noisy"}, out: "quiet\n"},
		"stdout at the cap":             {argv: []string{"bin/long", ""}, out: strings.Repeat("x", outputCap)},
		"stdout past the cap":           {argv: []string{"bin/long", "y"}, wantErr: "more than the 4 MiB a run watch keeps"},
		"settings alone":                {argv: []string{"A=1", "B=2"}, wantErr: "names no command"},
		"no such command":               {argv: []string{"A=1", "nosuchcommand"}, wantErr: "not found"},
		"not executable":                {argv: []string{"PATH=shadow", "greet"}, wantErr: "permission denied"},
		"a failure":                     {argv: []string{"bin/complains"}, wantErr: "exit status 3: no such job"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := sample(t.Context(), c.argv, time.Minute)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("err = %v, want %q", err, c.wantErr)
				}
			} else if err != nil || string(out) != c.out {
				t.Errorf("sample = %.80q, %v, want %.80q", out, err, c.out)
			}
		})
	}

	// Both ends of a wait take what the command started with them.
	for name, during := range map[string]func(context.CancelCauseFunc) time.Duration{
		"stopped after 1s, a run watch's default timeout": func(context.CancelCauseFunc) time.Duration { return time.Second },
		"stopped: interrupt": func(cancel context.CancelCauseFunc) time.Duration {
			time.AfterFunc(time.Second, func() { cancel(stopped{Sig: syscall.SIGINT}) })
			return time.Minute
		},
	} {
		t.Run(name, func(t *testing.T) {
			pidFile := filepath.Join(t.TempDir(), "pid")
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			_, err := sample(ctx, []string{"bin/stuck", pidFile}, during(cancel))
			if err == nil || !strings.HasPrefix(err.Error(), name) || !strings.HasSuffix(err.Error(), ": waiting for the daemon") {
				t.Errorf("err = %v, want %s, and what the command said", err, name)
			}
			body, err := os.ReadFile(pidFile)
			if err != nil {
				t.Fatal(err)
			}
			child, err := strconv.Atoi(strings.TrimSpace(string(body)))
			if err != nil {
				t.Fatal(err)
			}
			// A killed child is a zombie until launchd reaps it.
			for range 100 {
				if syscall.Kill(child, 0) != nil {
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Errorf("the command's child %d outlived it", child)
		})
	}
}

// Swift's answers, which TestRuntimeBehavior in internal/backend/swiftappkit gets
// from the same bytes, so that an inferred key is the one the watch's data has.
func TestRepairUTF8AsTheWatchDoes(t *testing.T) {
	for in, want := range map[string]string{
		"\xe9\xe8":         "\ufffd\ufffd",
		"\xe2\x82\x41":     "\ufffdA",
		"\xf0\x9f\x98\x41": "\ufffdA",
		"\xed\xa0\x80":     "\ufffd\ufffd\ufffd",
		"\xc0\xaf":         "\ufffd\ufffd",
		"\xf5":             "\ufffd",
		"\x80":             "\ufffd",
		"\x41\xe2\x82":     "A\ufffd",
		"\xf0\x80\x80\x41": "\ufffd\ufffd\ufffdA",
		"\xf4\x90\x80\x80": "\ufffd\ufffd\ufffd\ufffd",
		"\xe0\x80\x41":     "\ufffd\ufffdA",
		"\xe2\xe2\x82\xac": "\ufffd\u20ac",
	} {
		if got := string(repairUTF8([]byte(in))); got != want {
			t.Errorf("repairUTF8(%x) = %+q, want %+q", in, got, want)
		}
	}
}

// The command is in a process group of its own, so perch passes Ctrl-C on.
func TestStoppingShapeEndsTheCommand(t *testing.T) {
	h := newHarness(t, "")
	h.write("stuck.sh", "kill -INT $PPID\nexec sleep 60\n")
	began := time.Now()
	if got := run([]string{"shape", "-from", "sh stuck.sh"}, h.env); got != 130 || h.stderr() != "" {
		t.Errorf("status = %d, stderr = %q, want a quiet 130", got, h.stderr())
	}
	if took := time.Since(began); took > 30*time.Second {
		t.Errorf("took %v, as long as the command", took)
	}
}
