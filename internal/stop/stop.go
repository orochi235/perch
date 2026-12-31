// Package stop turns the signals that ask a command to stop into the end of a
// context, so that the command cleans up before it exits.
package stop

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
)

// Stopped is a command ended by a signal, Ctrl-C above all. It is what the user
// asked for, so a command reports it only in its exit status.
type Stopped struct{ Sig syscall.Signal }

func (s Stopped) Error() string { return fmt.Sprintf("stopped: %v", s.Sig) }

// Status is the exit status a shell reports for the signal.
func (s Stopped) Status() int { return 128 + int(s.Sig) }

var signals = []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP}

// Asks reports whether sig is one that asks a command to stop. Any other that
// ends one is a crash.
func Asks(sig syscall.Signal) bool { return slices.Contains(signals, sig) }

// Signals holds the signals that would otherwise kill the process before its
// deferred cleanup runs.
type Signals struct {
	Ctx   context.Context  // canceled by the first signal, a Stopped its cause
	Again <-chan os.Signal // each signal, for a caller to send on to a child
	ch    chan os.Signal
	done  chan struct{}
}

// Catch holds the signals until Release.
func Catch() *Signals {
	ctx, cancel := context.WithCancelCause(context.Background())
	again := make(chan os.Signal, 1)
	s := &Signals{Ctx: ctx, Again: again, ch: make(chan os.Signal, 1), done: make(chan struct{})}
	for _, sig := range signals {
		// Asking for an ignored signal would undo a nohup.
		if !signal.Ignored(sig) {
			signal.Notify(s.ch, sig)
		}
	}
	go func() {
		defer close(s.done)
		for sig := range s.ch {
			cancel(Stopped{sig.(syscall.Signal)}) // only the first is kept
			select {
			case again <- sig:
			default:
			}
		}
	}()
	return s
}

// Release gives the signals back their usual effect. One that came before it
// has canceled Ctx by the time it returns.
func (s *Signals) Release() {
	signal.Stop(s.ch)
	close(s.ch)
	<-s.done
}
