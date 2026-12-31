package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/orochi235/perch/v2/internal/proc"
)

// Launchctl is the launchd surface install needs. It is an interface so the
// wait loop can be tested without loading anything.
type Launchctl interface {
	// Loaded reports whether launchd still knows the label. An error means the
	// question went unanswered, which says nothing about the label either way.
	Loaded(label string) (bool, error)
	Bootout(label string) error
	Bootstrap(plist string) error
	// Disabled reports whether the label is kept from loading at login.
	Disabled(label string) (bool, error)
	Enable(label string) error
	Disable(label string) error
}

// Wait tunes the poll between bootout and bootstrap: how many times to sleep
// before giving up. Every sleep is followed by a check.
type Wait struct {
	Tries int
	Sleep func()
}

// DefaultWait polls for about two seconds.
func DefaultWait() Wait {
	return Wait{Tries: 40, Sleep: func() { time.Sleep(50 * time.Millisecond) }}
}

// Reload replaces a running agent. bootout returns before launchd has let go of
// the label, and bootstrapping into that gap fails with Input/output error — so
// this polls until launchd says the label is gone, and reports rather than
// bootstrapping blind if it never does. A bootout that failed is only worth
// reporting then: until launchd says otherwise the label may not have been loaded.
func Reload(lc Launchctl, label, plist string, w Wait) error {
	failed := lc.Bootout(label)

	for slept := 0; ; slept++ {
		loaded, err := lc.Loaded(label)
		if err == nil && !loaded {
			return bootstrap(lc, label, plist)
		}
		if slept == w.Tries {
			if err != nil {
				return fmt.Errorf("cannot tell whether launchd still holds %s after %d checks; not bootstrapping into the gap: %w", label, slept+1, errors.Join(failed, err))
			}
			err = fmt.Errorf("launchd still holds %s after %d checks; not bootstrapping into the gap", label, slept+1)
			if failed != nil {
				err = fmt.Errorf("%w: %w", err, failed)
			}
			return err
		}
		w.Sleep()
	}
}

// Unload stops an agent and reports whether launchd had it. A bootout that
// failed is an agent that was not loaded only when launchd says so; otherwise it
// may still be running, and that is an error.
func Unload(lc Launchctl, label string) (was bool, err error) {
	failed := lc.Bootout(label)
	if failed == nil {
		return true, nil
	}
	loaded, err := lc.Loaded(label)
	if err != nil {
		return false, fmt.Errorf("cannot tell whether launchd still holds %s: %w", label, errors.Join(failed, err))
	}
	if loaded {
		return true, fmt.Errorf("launchd still holds %s: %w", label, failed)
	}
	return false, nil
}

// bootstrap starts an agent, even one turned off at login. launchd refuses to
// bootstrap a disabled label, so that one is enabled for the bootstrap and
// disabled again after, which leaves it running.
func bootstrap(lc Launchctl, label, plist string) error {
	disabled, err := lc.Disabled(label)
	if err != nil {
		// The app is already stopped and most labels are enabled, so try; if
		// launchd refuses, this may be why.
		if failed := lc.Bootstrap(plist); failed != nil {
			return errors.Join(failed, err)
		}
		return nil
	}
	if !disabled {
		return lc.Bootstrap(plist)
	}
	if err := lc.Enable(label); err != nil {
		return err
	}
	err = lc.Bootstrap(plist)
	if off := lc.Disable(label); off != nil {
		err = errors.Join(err, fmt.Errorf("%s was off at login and is now on: %w", label, off))
	}
	return err
}

// CLI runs the real launchctl against the caller's GUI domain, each command in
// a process group of its own: Ctrl-C must not end one halfway through Reload.
type CLI struct{ UID int }

func NewCLI() *CLI { return &CLI{UID: os.Getuid()} }

func (c *CLI) domain() string { return "gui/" + strconv.Itoa(c.UID) }

// noSuchService is what launchctl print exits with for a label launchd does not
// have. Any other failure is launchctl's own.
const noSuchService = 113

func (c *CLI) Loaded(label string) (bool, error) {
	err := proc.Grouped("launchctl", "print", c.domain()+"/"+label).Run()
	if err == nil {
		return true, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == noSuchService {
		return false, nil
	}
	return false, fmt.Errorf("launchctl print: %w", err)
}

func (c *CLI) Bootout(label string) error {
	return c.run("bootout", c.domain()+"/"+label)
}

func (c *CLI) Bootstrap(plist string) error {
	return c.run("bootstrap", c.domain(), plist)
}

// Disabled reads launchd's disabled database, where a label with no entry is
// enabled. Older macOS writes `=> true` where 27 writes `=> disabled`.
func (c *CLI) Disabled(label string) (bool, error) {
	out, err := proc.Grouped("launchctl", "print-disabled", c.domain()).Output()
	if err != nil {
		return false, fmt.Errorf("launchctl print-disabled: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), `"`+label+`" => `); ok {
			return value == "disabled" || value == "true", nil
		}
	}
	return false, nil
}

func (c *CLI) Enable(label string) error {
	return c.run("enable", c.domain()+"/"+label)
}

func (c *CLI) Disable(label string) error {
	return c.run("disable", c.domain()+"/"+label)
}

// run reports a failure with launchctl's own output, the only place its reason
// is written down.
func (c *CLI) run(args ...string) error {
	out, err := proc.Grouped("launchctl", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, out)
	}
	return nil
}
