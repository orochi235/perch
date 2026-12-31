package main

import (
	"context"
	"errors"
	"os/exec"
	"syscall"

	"github.com/orochi235/perch/v2/internal/stop"
)

type stopped = stop.Stopped

// stops holds the signals that would otherwise kill perch before its deferred
// cleanup runs. The first one cancels ctx, which ends whatever was given it.
type stops struct {
	ctx  context.Context
	held *stop.Signals
}

func catchStops() *stops {
	held := stop.Catch()
	return &stops{ctx: held.Ctx, held: held}
}

// release gives the signals back their usual effect.
func (s *stops) release() { s.held.Release() }

// caught is a stopped error once a signal has arrived, and nil until then.
func (s *stops) caught() error { return context.Cause(s.ctx) }

// runChild runs c to its end, passing on each signal perch is sent: Ctrl-C in a
// terminal reaches both, but a kill reaches only perch. A stop that came first
// keeps c from starting.
func (s *stops) runChild(c *exec.Cmd) error {
	if stop := s.caught(); stop != nil {
		return stop
	}
	if err := c.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- c.Wait() }()
	for {
		select {
		case sig := <-s.held.Again:
			_ = c.Process.Signal(sig)
		case err := <-exited:
			if stop := s.caught(); stop != nil {
				return stop
			}
			return stopOf(err)
		}
	}
}

// stopOf is err as a stop where err is a child ended by one. Ctrl-C reaches the
// child and perch at once, and the child can be gone before perch hears of it.
func stopOf(err error) error {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return err
	}
	if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() && stop.Asks(ws.Signal()) {
		return stopped{Sig: ws.Signal()}
	}
	return err
}
