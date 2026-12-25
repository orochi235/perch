package install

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
func TestAStoppedToolTakesItsChildrenWithIt(t *testing.T) {
	for name, script := range map[string]string{
		"willing":   `sleep 60 & echo $! > "$1.new"; mv "$1.new" "$1"; wait`,
		"unwilling": `(trap "" TERM; sleep 60) & echo $! > "$1.new"; mv "$1.new" "$1"; wait`,
	} {
		t.Run(name, func(t *testing.T) {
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
			if _, err := toolOutput(ctx, "sh", "-c", script, "sh", pidFile); err != why {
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
			}
		})
	}
}
