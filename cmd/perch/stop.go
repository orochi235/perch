package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"syscall"
)

// stopped is a command ended by a signal, Ctrl-C above all. It is what the user
// asked for, so run reports it only in the exit status.
type stopped struct{ sig syscall.Signal }

func (s stopped) Error() string { return fmt.Sprintf("stopped: %v", s.sig) }

// stopSignals are the signals that ask a command to stop. Any other that ends
// one is a crash.
var stopSignals = []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP}

// stops holds the signals that would otherwise kill perch before its deferred
// cleanup runs. The first one cancels ctx, which ends whatever was given it.
type stops struct {
	ctx  context.Context
	ch   chan os.Signal
	pass chan os.Signal // each signal again, for runChild to send on
}

func catchStops() *stops {
	ctx, cancel := context.WithCancelCause(context.Background())
	s := &stops{ctx: ctx, ch: make(chan os.Signal, 1), pass: make(chan os.Signal, 1)}
	for _, sig := range stopSignals {
		// Asking for an ignored signal would undo a nohup.
		if !signal.Ignored(sig) {
			signal.Notify(s.ch, sig)
		}
	}
	go func() {
		for sig := range s.ch {
			cancel(stopped{sig.(syscall.Signal)}) // only the first is kept
			select {
			case s.pass <- sig:
			default:
			}
		}
	}()
	return s
}

// release gives the signals back their usual effect.
func (s *stops) release() {
	signal.Stop(s.ch)
	close(s.ch)
}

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
		case sig := <-s.pass:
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
	if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() && slices.Contains(stopSignals, ws.Signal()) {
		return stopped{ws.Signal()}
	}
	return err
}
