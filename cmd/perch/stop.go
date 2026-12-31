package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"sync"
	"syscall"
)

// stopped is a command ended by a signal, Ctrl-C above all. It is what the user
// asked for, so run reports it only in the exit status.
type stopped struct{ sig syscall.Signal }

func (s stopped) Error() string { return fmt.Sprintf("stopped: %v", s.sig) }

// stopSignals are the signals that ask a command to stop. Any other that ends
// one is a crash. SIGQUIT is Ctrl-\, which reaches perch alone like the rest.
var stopSignals = []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

// stops holds the signals that would otherwise kill perch before its deferred
// cleanup runs. The first one cancels ctx, which ends whatever was given it.
type stops struct {
	ctx    context.Context
	cancel context.CancelCauseFunc
	// One for each kind of signal, since a full channel drops what comes next:
	// only a repeat of the same kind can be lost.
	chs []chan os.Signal

	mu    sync.Mutex  // orders a stop and the start of child
	child *os.Process // what runChild is running, to be sent each signal
}

func catchStops() *stops {
	ctx, cancel := context.WithCancelCause(context.Background())
	s := &stops{ctx: ctx, cancel: cancel}
	for _, sig := range stopSignals {
		// Asking for an ignored signal would undo a nohup.
		if signal.Ignored(sig) {
			continue
		}
		ch := make(chan os.Signal, 1)
		s.chs = append(s.chs, ch)
		signal.Notify(ch, sig)
		go func() {
			for range ch {
				s.mu.Lock()
				s.cancel(stopped{sig}) // only the first is kept
				if s.child != nil {
					_ = s.child.Signal(sig) // an error once it has ended
				}
				s.mu.Unlock()
			}
		}()
	}
	return s
}

// release gives the signals back their usual effect.
func (s *stops) release() {
	for _, ch := range s.chs {
		signal.Stop(ch)
		close(ch)
	}
}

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
	if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() && slices.Contains(stopSignals, ws.Signal()) {
		return stopped{ws.Signal()}
	}
	return err
}
