package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// stopped is a command ended by a signal, Ctrl-C above all. It is what the user
// asked for, so run reports it only in the exit status.
type stopped struct{ sig syscall.Signal }

func (s stopped) Error() string { return fmt.Sprintf("stopped: %v", s.sig) }

// stops holds the signals that would otherwise kill perch before its deferred
// cleanup runs. Whoever catches them has to look at caught and return.
type stops struct {
	ch  chan os.Signal
	got os.Signal
}

func catchStops() *stops {
	s := &stops{ch: make(chan os.Signal, 1)}
	for _, sig := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		// Asking for an ignored signal would undo a nohup.
		if !signal.Ignored(sig) {
			signal.Notify(s.ch, sig)
		}
	}
	return s
}

// release gives the signals back their usual effect.
func (s *stops) release() { signal.Stop(s.ch) }

// caught is a stopped error once a signal has arrived, and nil until then.
func (s *stops) caught() error {
	select {
	case s.got = <-s.ch:
	default:
	}
	if sig, ok := s.got.(syscall.Signal); ok {
		return stopped{sig}
	}
	return nil
}

// runChild runs c to its end, passing on each signal perch is sent: Ctrl-C in a
// terminal reaches both, but a kill reaches only perch.
func (s *stops) runChild(c *exec.Cmd) error {
	if err := c.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- c.Wait() }()
	for {
		select {
		case s.got = <-s.ch:
			_ = c.Process.Signal(s.got)
		case err := <-exited:
			if stop := s.caught(); stop != nil {
				return stop
			}
			return err
		}
	}
}
