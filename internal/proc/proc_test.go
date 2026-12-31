package proc

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// swiftc compiles in children of its own, so ending swiftc alone would leave
// them at work on a build nobody wants.
// One can also put itself out of reach of what ends the command's group.
func TestAStoppedCommandTakesItsChildrenWithIt(t *testing.T) {
	for name, script := range map[string]string{
		"willing":   `sleep 60 & echo $! > "$1.new"; mv "$1.new" "$1"; wait`,
		"unwilling": `(trap "" TERM; sleep 60) & echo $! > "$1.new"; mv "$1.new" "$1"; wait`,
		// As a shell with job control puts each job in a group of its own.
		"in a session of its own": `perl -MPOSIX -e 'setsid(); open F, ">$ARGV[0].new"; print F $$; close F; rename "$ARGV[0].new", $ARGV[0]; sleep 60' "$1" & wait`,
		"leaving as it is told":   `perl -e '$SIG{TERM} = sub { setpgrp(0, 0); sleep 60 }; open F, ">$ARGV[0].new"; print F $$; close F; rename "$ARGV[0].new", $ARGV[0]; sleep 60' "$1" & wait`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "pid")
			why := errors.New("stopped")
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			child := 0
			go func() {
				for ctx.Err() == nil {
					if body, err := os.ReadFile(pidFile); err == nil {
						child, _ = strconv.Atoi(strings.TrimSpace(string(body)))
						cancel(why)
					}
					time.Sleep(10 * time.Millisecond)
				}
			}()
			began := time.Now()
			if err := Run(ctx, Grouped("sh", "-c", script, "sh", pidFile)); err != why {
				t.Errorf("err = %v, want the cause of the stop", err)
			}
			if took := time.Since(began); took > 20*time.Second {
				t.Errorf("took %v to stop", took)
			}
			// A killed child is a zombie until launchd reaps it.
			gone := false
			for range 100 {
				if gone = child != 0 && syscall.Kill(child, 0) != nil; gone {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !gone {
				t.Errorf("the tool's child %d outlived it", child)
				if child != 0 {
					_ = syscall.Kill(child, syscall.SIGKILL)
				}
			}
		})
	}
}

// When a command ends and when its deadline comes can both be seen at once, and
// then which came first decides.
func TestACommandIsLateByWhenItEnded(t *testing.T) {
	why := errors.New("too late")
	for range 20 {
		for name, c := range map[string]struct {
			spare time.Duration
			want  error
		}{
			"in time": {time.Millisecond, nil},
			"late":    {-time.Millisecond, why},
		} {
			cmd := Grouped("true")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			end := awaitExit(cmd.Process.Pid)
			ctx, cancel := context.WithDeadlineCause(t.Context(), end.Add(c.spare), why)
			<-ctx.Done()
			if err := Wait(ctx, cmd); err != c.want {
				t.Errorf("%s: err = %v, want %v", name, err, c.want)
			}
			cancel()
		}
	}
}

// A stop asked for by hand ends what the command was for, finished or not.
func TestACanceledCommandReportsTheCauseThoughItFinished(t *testing.T) {
	why := errors.New("stopped")
	for range 20 {
		cmd := Grouped("true")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		awaitExit(cmd.Process.Pid)
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(why)
		if err := Wait(ctx, cmd); err != why {
			t.Fatalf("err = %v, want the cause", err)
		}
	}
}

// A daemon holds the pipes it was started with for as long as it runs, and
// nothing ties it to the command by then.
func TestADaemonHoldingTheOutputDoesNotHoldUpWait(t *testing.T) {
	why := errors.New("stopped")
	for name, c := range map[string]struct {
		then string
		want error
	}{
		"the command ends": {"exit 0", nil},
		"it is stopped":    {"sleep 60", why},
	} {
		t.Run(name, func(t *testing.T) {
			pidFile := filepath.Join(t.TempDir(), "pid")
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			var out bytes.Buffer
			cmd := Grouped("sh", "-c", `echo said
				(perl -MPOSIX -e 'setsid; open F, ">", shift; print F $$; close F; sleep 60' "$1" &)
				while ! [ -s "$1" ]; do sleep 0.01; done; `+c.then, "sh", pidFile)
			cmd.Stdout, cmd.Stderr = &out, &out
			daemon := 0
			t.Cleanup(func() {
				if daemon != 0 {
					_ = syscall.Kill(daemon, syscall.SIGKILL)
				}
			})
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			for daemon == 0 {
				body, _ := os.ReadFile(pidFile)
				daemon, _ = strconv.Atoi(string(body))
				time.Sleep(10 * time.Millisecond)
			}
			time.AfterFunc(100*time.Millisecond, func() {
				if c.want != nil {
					cancel(why)
				}
			})
			began := time.Now()
			if err := Wait(ctx, cmd); err != c.want {
				t.Errorf("err = %v, want %v", err, c.want)
			}
			if took := time.Since(began); took > 20*time.Second {
				t.Errorf("took %v", took)
			}
			if out.String() != "said\n" {
				t.Errorf("output = %q", out.String())
			}
			if err := syscall.Kill(daemon, 0); err != nil {
				t.Errorf("the daemon was stopped: %v", err)
			}
		})
	}
}
