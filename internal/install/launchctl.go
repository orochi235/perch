package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// Launchctl is the launchd surface install needs. It is an interface so the
// wait loop can be tested without loading anything.
type Launchctl interface {
	// Loaded reports whether launchd still knows the label. An error means the
	// question went unanswered, which says nothing about the label either way.
	Loaded(label string) (bool, error)
	Bootout(label string) error
	Bootstrap(plist string) error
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
// bootstrapping blind if it never does.
func Reload(lc Launchctl, label, plist string, w Wait) error {
	_ = lc.Bootout(label) // not loaded is not a failure

	for slept := 0; ; slept++ {
		loaded, err := lc.Loaded(label)
		if err == nil && !loaded {
			return lc.Bootstrap(plist)
		}
		if slept == w.Tries {
			if err != nil {
				return fmt.Errorf("cannot tell whether launchd still holds %s after %d checks; not bootstrapping into the gap: %w", label, slept+1, err)
			}
			return fmt.Errorf("launchd still holds %s after %d checks; not bootstrapping into the gap", label, slept+1)
		}
		w.Sleep()
	}
}

// CLI runs the real launchctl against the caller's GUI domain.
type CLI struct{ UID int }

func NewCLI() *CLI { return &CLI{UID: os.Getuid()} }

func (c *CLI) domain() string { return "gui/" + strconv.Itoa(c.UID) }

// noSuchService is what launchctl print exits with for a label launchd does not
// have. Any other failure is launchctl's own.
const noSuchService = 113

func (c *CLI) Loaded(label string) (bool, error) {
	err := exec.Command("launchctl", "print", c.domain()+"/"+label).Run()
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
	return exec.Command("launchctl", "bootout", c.domain()+"/"+label).Run()
}

func (c *CLI) Bootstrap(plist string) error {
	out, err := exec.Command("launchctl", "bootstrap", c.domain(), plist).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl bootstrap: %w: %s", err, out)
	}
	return nil
}
