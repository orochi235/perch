package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Launchctl is the launchd surface install needs. It is an interface so the
// wait loop can be tested without loading anything.
type Launchctl interface {
	// Loaded reports whether launchd still knows the label. An error means the
	// question went unanswered, which says nothing about the label either way;
	// it is errNoAnswer when limit ran out first.
	Loaded(label string, limit time.Duration) (bool, error)
	Bootout(label string) error
	Bootstrap(plist string) error
	// Disabled reports whether the label is kept from loading at login.
	Disabled(label string) (bool, error)
	Enable(label string) error
	Disable(label string) error
}

// Wait tunes the poll between bootout and bootstrap: how long it goes on, on
// what clock, and the sleep between two checks. The last sleep is followed by a
// check too.
type Wait struct {
	For   time.Duration
	Now   func() time.Time
	Sleep func()
}

// DefaultWait polls for two seconds, as the emitted runtime's restart does.
func DefaultWait() Wait {
	return Wait{For: 2 * time.Second, Now: time.Now, Sleep: func() { time.Sleep(50 * time.Millisecond) }}
}

// lastCheck is how long the check after the last sleep has, when the time to
// poll is up. launchctl print takes some ten milliseconds.
const lastCheck = 250 * time.Millisecond

// Reload replaces a running agent. bootout returns before launchd has let go of
// the label, and bootstrapping into that gap fails with Input/output error — so
// this polls until launchd says the label is gone, and reports rather than
// bootstrapping blind if it never does. A bootout that failed is only worth
// reporting then: until launchd says otherwise the label may not have been loaded.
func Reload(lc Launchctl, label, plist string, w Wait) error {
	failed := lc.Bootout(label)

	deadline := w.Now().Add(w.For)
	var unanswered error // why the last check that ran its course got no answer
	for first := true; ; first = false {
		left := deadline.Sub(w.Now())
		loaded, err := lc.Loaded(label, max(left, lastCheck))
		if err == nil && !loaded {
			return bootstrap(lc, label, plist)
		}
		// A check the deadline cut short says less than the one before it.
		if first || !errors.Is(err, errNoAnswer) {
			unanswered = err
		}
		if left <= 0 {
			if unanswered != nil {
				return fmt.Errorf("cannot tell whether launchd still holds %s after %v; not bootstrapping into the gap: %w", label, w.For, errors.Join(failed, unanswered))
			}
			err = fmt.Errorf("launchd still holds %s after %v; not bootstrapping into the gap", label, w.For)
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
	loaded, err := lc.Loaded(label, launchctlLimit)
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
	err = lc.Enable(label)
	if err == nil {
		err = lc.Bootstrap(plist)
	}
	// Even when enabling failed: one that got no answer may have landed.
	if off := lc.Disable(label); off != nil {
		err = errors.Join(err, fmt.Errorf("%s was off at login and may now be on: %w", label, off))
	}
	return err
}

// CLI runs the real launchctl against the caller's GUI domain, each command in
// a process group of its own: Ctrl-C must not end one halfway through Reload.
// What ends one that hangs is limit, which every command has.
type CLI struct {
	UID   int
	limit time.Duration
}

func NewCLI() *CLI { return &CLI{UID: os.Getuid(), limit: launchctlLimit} }

// launchctlLimit is how long one launchctl may take, as in the emitted runtime.
const launchctlLimit = 10 * time.Second

// errNoAnswer is a launchctl stopped for taking too long. What it was asked to
// do may or may not have been done.
var errNoAnswer = errors.New("launchctl did not answer")

func (c *CLI) domain() string { return "gui/" + strconv.Itoa(c.UID) }

// noSuchService is what launchctl print exits with for a label launchd does not
// have. Any other failure is launchctl's own.
const noSuchService = 113

func (c *CLI) Loaded(label string, limit time.Duration) (bool, error) {
	err := c.launchctl(min(limit, c.limit), nil, nil, "print", c.domain()+"/"+label)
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
	var out bytes.Buffer
	if err := c.launchctl(c.limit, &out, nil, "print-disabled", c.domain()); err != nil {
		return false, fmt.Errorf("launchctl print-disabled: %w", err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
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
	var out bytes.Buffer
	if err := c.launchctl(c.limit, &out, &out, args...); err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, out.Bytes())
	}
	return nil
}

// launchctl runs one command to its end, or stops it after limit and returns
// errNoAnswer.
func (c *CLI) launchctl(limit time.Duration, stdout, stderr io.Writer, args ...string) error {
	ctx, cancel := context.WithTimeoutCause(context.Background(), limit, fmt.Errorf("%w in %v", errNoAnswer, limit.Round(time.Millisecond)))
	defer cancel()
	cmd := grouped("launchctl", args...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return runTool(ctx, cmd)
}
