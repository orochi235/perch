// Package proc runs a command in a process group of its own, so that stopping it
// stops what it started, descendants that have left the group included.
package proc

import (
	"bytes"
	"context"
	"os/exec"
	"syscall"
	"time"
)

// Grouped is a command that leads its own process group, so Ctrl-C in a
// terminal reaches perch alone, and perch decides what becomes of the command.
func Grouped(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return c
}

// stopGrace is how long a stopped command has to end before it is killed, the same
// as the emitted runtime gives a watch in Watcher.run.
const stopGrace = 2 * time.Second

// Run runs a Grouped command to its end, or until ctx is canceled. Then it
// stops everything the command started, swiftc's frontends above all, and
// returns the cause of the cancellation.
func Run(ctx context.Context, c *exec.Cmd) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err := c.Start(); err != nil {
		return err
	}
	return Wait(ctx, c)
}

// CombinedOutput is Run, and what the command wrote to stdout and stderr.
func CombinedOutput(ctx context.Context, c *exec.Cmd) ([]byte, error) {
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	err := Run(ctx, c)
	return out.Bytes(), err
}

// Wait is Run for a command already started.
func Wait(ctx context.Context, c *exec.Cmd) error {
	exited := make(chan error, 1)
	go func() { exited <- c.Wait() }()
	select {
	case err := <-exited:
		return err
	case <-ctx.Done():
	}

	f := familyOf(c.Process.Pid)
	f.signal(syscall.SIGTERM)
	grace := time.After(stopGrace)
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()
	for reaped := false; ; {
		select {
		case <-exited:
			reaped = true
		case <-poll.C:
			if !reaped {
				f.look()
			} else if f.ended() {
				return context.Cause(ctx)
			}
		case <-grace:
			f.signal(syscall.SIGKILL)
			if !reaped {
				<-exited
			}
			return context.Cause(ctx)
		}
	}
}
