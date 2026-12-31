// Package proc runs a command in a process group of its own, and stops what it
// started along with it.
package proc

import (
	"context"
	"errors"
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

// drainGrace is how long what a finished command started has to let go of its
// output, again as in Watcher.run.
const drainGrace = time.Second

// Wait is Run for a command already started. It times, stops and drains a
// command as Watcher.run in internal/backend/swiftappkit/runtime/Runtime.swift
// does, and a change there goes here too:
//
// A command is late by when it ended, not by when that was seen, so one that beat
// ctx's deadline has its own result however busy the machine. A cancellation that
// is no deadline has no such time to compare, and always wins.
//
// A stop reaches the command's process group, and each descendant that left it.
// One that left and whose parent had exited before the stop belongs to launchd,
// with nothing to say this command started it, so it is left running.
//
// Output that c copies, as into a bytes.Buffer, is taken for drainGrace after the
// command ends, and a daemon that still holds it then is no error.
func Wait(ctx context.Context, c *exec.Cmd) error {
	pid := c.Process.Pid
	c.WaitDelay = drainGrace
	reap := func() error {
		if err := c.Wait(); !errors.Is(err, exec.ErrWaitDelay) {
			return err
		}
		return nil
	}
	exited := make(chan time.Time, 1)
	go func() { exited <- awaitExit(pid) }()
	var end time.Time
	ended := true
	select {
	case end = <-exited:
	case <-ctx.Done():
		end, ended = exitOf(pid)
	}
	if deadline, ok := ctx.Deadline(); ok && ended && !end.Before(deadline) {
		<-ctx.Done() // it is due, if it has not come
	}
	late := ctx.Err() != nil
	if ended && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		deadline, _ := ctx.Deadline()
		late = !end.Before(deadline)
	}
	if !late {
		return reap()
	}

	// Made before the command is reaped, while its pid is no other process's.
	f := newFamily(pid)
	f.signal(syscall.SIGTERM)
	reaped := make(chan struct{})
	go func() {
		defer close(reaped)
		_ = reap()
	}()
	grace := time.After(stopGrace)
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()
	for {
		select {
		case <-poll.C:
			f.look()
			select {
			case <-reaped:
				if !f.isRunning() {
					return context.Cause(ctx)
				}
			default:
			}
		case <-grace:
			f.signal(syscall.SIGKILL)
			<-reaped
			return context.Cause(ctx)
		}
	}
}
