// Package stop turns the signals that ask a command to stop into the end of a
// context, so that the command cleans up before it exits.
package stop

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
)

// Stopped is a command ended by a signal, Ctrl-C above all. It is what the user
// asked for, so a command reports it only in its exit status.
type Stopped struct{ Sig syscall.Signal }

func (s Stopped) Error() string { return fmt.Sprintf("stopped: %v", s.Sig) }

// Status is the exit status a shell reports for the signal.
func (s Stopped) Status() int { return 128 + int(s.Sig) }

// signals are the ones that ask a command to stop. SIGQUIT is Ctrl-\, which
// reaches the command alone like the rest, since its children are in groups of
// their own.
var signals = []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

// Asks reports whether sig is one that asks a command to stop. Any other that
// ends one is a crash.
func Asks(sig syscall.Signal) bool { return slices.Contains(signals, sig) }

// Signals holds the signals that would otherwise kill the process before its
// deferred cleanup runs.
type Signals struct {
	Ctx    context.Context // canceled by the first signal, a Stopped its cause
	cancel context.CancelCauseFunc
	// One for each kind of signal, since a full channel drops what comes next:
	// only a repeat of the same kind can be lost.
	chs  []chan os.Signal
	done sync.WaitGroup
}

// Catch holds the signals until Release. Each one is given to each, unless that
// is nil, once it has canceled Ctx. Two kinds may be given at once.
func Catch(each func(syscall.Signal)) *Signals {
	ctx, cancel := context.WithCancelCause(context.Background())
	s := &Signals{Ctx: ctx, cancel: cancel}
	for _, sig := range signals {
		// Asking for an ignored signal would undo a nohup.
		if signal.Ignored(sig) {
			continue
		}
		ch := make(chan os.Signal, 1)
		s.chs = append(s.chs, ch)
		signal.Notify(ch, sig)
		s.done.Add(1)
		go func() {
			defer s.done.Done()
			for range ch {
				s.cancel(Stopped{sig}) // only the first is kept
				if each != nil {
					each(sig)
				}
			}
		}()
	}
	return s
}

// Release gives the signals back their usual effect. One that came before it
// has canceled Ctx by the time it returns.
func (s *Signals) Release() {
	for _, ch := range s.chs {
		signal.Stop(ch)
		close(ch)
	}
	s.done.Wait()
}
