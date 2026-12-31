package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/orochi235/perch/v2/internal/stop"
)

type stopped = stop.Stopped

// stops holds the signals that would otherwise kill perch before its deferred
// cleanup runs. The first one cancels ctx, which ends whatever was given it.
type stops struct {
	ctx  context.Context
	held *stop.Signals

	mu    sync.Mutex  // orders a stop and the start of child
	child *os.Process // what runChild is running, to be sent each signal
}

func catchStops() *stops {
	s := &stops{}
	s.held = stop.Catch(s.pass)
	s.ctx = s.held.Ctx
	return s
}

// pass sends the child a signal that has already canceled ctx, so a child that
// startChild has yet to start does not.
func (s *stops) pass(sig syscall.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.child != nil {
		_ = s.child.Signal(sig) // an error once it has ended
	}
}

// release gives the signals back their usual effect.
func (s *stops) release() { s.held.Release() }

// caught is a stopped error once a signal has arrived, and nil until then.
func (s *stops) caught() error { return context.Cause(s.ctx) }

// runChild runs c, a proc.Grouped command, to its end, passing on each signal
// perch is sent. In a group of its own c hears a terminal's Ctrl-C from perch
// alone, and so once, as it does a kill. A stop that came first keeps c from
// starting.
func (s *stops) runChild(c *exec.Cmd) error {
	if err := s.startChild(c); err != nil {
		return err
	}
	err := c.Wait()
	if stop := s.caught(); stop != nil {
		return stop
	}
	return stopOf(err)
}

// startChild starts c unless a stop has come, and has every later one sent to it.
func (s *stops) startChild(c *exec.Cmd) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if stop := s.caught(); stop != nil {
		return stop
	}
	if err := c.Start(); err != nil {
		return err
	}
	s.child = c.Process
	return nil
}

// stopOf is err as a stop where err is a child ended by one that perch was not
// sent, such as a kill of the child itself.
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
