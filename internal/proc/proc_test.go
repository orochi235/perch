package proc

import (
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
				_ = syscall.Kill(child, syscall.SIGKILL)
				t.Errorf("the tool's child %d outlived it", child)
			}
		})
	}
}
