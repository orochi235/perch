package install

import (
	"bytes"
	"context"
	"os/exec"
	"syscall"
	"time"
)

// grouped is a command that leads its own process group, so Ctrl-C in a
// terminal reaches perch alone, and perch decides what becomes of the command.
func grouped(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return c
}

// stopGrace is how long a stopped tool has to end before it is killed, the same
// as the emitted runtime gives a watch in Watcher.run.
const stopGrace = 2 * time.Second

// runTool runs a grouped command to its end, or until ctx is canceled. Then it
// stops everything the command started, swiftc's frontends above all, and
// returns the cause of the cancellation.
func runTool(ctx context.Context, c *exec.Cmd) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err := c.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- c.Wait() }()
	select {
	case err := <-exited:
		return err
	case <-ctx.Done():
	}

	group := -c.Process.Pid
	_ = syscall.Kill(group, syscall.SIGTERM)
	grace := time.After(stopGrace)
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()
	for reaped := false; ; {
		select {
		case <-exited:
			reaped = true
		case <-poll.C:
			// The group outlives its leader for as long as anything is in it.
			if reaped && syscall.Kill(group, 0) != nil {
				return context.Cause(ctx)
			}
		case <-grace:
			_ = syscall.Kill(group, syscall.SIGKILL)
			if !reaped {
				<-exited
			}
			return context.Cause(ctx)
		}
	}
}

// toolOutput is runTool with what the command printed, for its error.
func toolOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	var out bytes.Buffer
	c := grouped(name, args...)
	c.Stdout, c.Stderr = &out, &out
	err := runTool(ctx, c)
	return out.Bytes(), err
}
