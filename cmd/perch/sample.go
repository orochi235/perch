package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/orochi235/perch/v2/internal/proc"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// outputCap is how much of each stream a run watch keeps, Watcher.outputCap.
const outputCap = 4 << 20

// drainGrace is how long a command that has exited leaves what it started to let
// go of its output.
const drainGrace = time.Second

// sample is what argv prints, run as a run watch would run it: this is
// Watcher.run in internal/backend/swiftappkit/runtime/Runtime.swift, and a change
// there goes here too. It differs where a sample has to be whole to be of use:
// output past the cap, a failure and a timeout are errors, with what the command
// said on stderr. Canceling ctx stops the command and returns the cause.
func sample(ctx context.Context, argv []string, timeout time.Duration) ([]byte, error) {
	if err := node.CheckArgv("--from", argv); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, fmt.Errorf("stopped after %v, a run watch's default timeout; --sample takes output captured another way", timeout))
	defer cancel()
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}

	// Pipes of our own, since exec's would keep Wait from returning when the
	// command exits, and the timeout is only for the command.
	var stdout, stderr capture
	for _, c := range []*capture{&stdout, &stderr} {
		if err := c.open(); err != nil {
			return nil, err
		}
		defer c.close()
	}
	c, err := start(argv, stdout.w, stderr.w)
	if err != nil {
		return nil, err
	}
	stdout.read()
	stderr.read()
	err = proc.Wait(ctx, c)
	grace := time.Now().Add(drainGrace) // for both
	for _, c := range []*capture{&stdout, &stderr} {
		select {
		case <-c.done:
		case <-time.After(time.Until(grace)):
		}
		c.close()
	}

	if err != nil {
		if msg := strings.TrimSpace(stderr.kept.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	if stdout.cut {
		return nil, fmt.Errorf("it printed more than the %d MiB a run watch keeps, so a watch could not read it", outputCap>>20)
	}
	// Watcher.run repairs bytes that are not UTF-8, so a run watch can read them.
	return repairUTF8(stdout.kept.Bytes()), nil
}

// repairUTF8 is b with bytes that are not UTF-8 replaced as Swift's
// String(decoding:as:) does: one U+FFFD for each byte, but only one for as much
// of a sequence as was started well. bytes.ToValidUTF8 gives one for a whole run.
func repairUTF8(b []byte) []byte {
	if utf8.Valid(b) {
		return b
	}
	fixed := make([]byte, 0, len(b)+len(b)/8)
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r == utf8.RuneError && n == 1 {
			n = startedWell(b)
		}
		fixed = utf8.AppendRune(fixed, r)
		b = b[n:]
	}
	return fixed
}

// startedWell is how many bytes of b, which starts with no whole rune, could
// have begun one, and at least 1.
func startedWell(b []byte) int {
	more, lo, hi := 0, byte(0x80), byte(0xbf)
	switch c := b[0]; {
	case c >= 0xc2 && c <= 0xdf:
		more = 1
	case c >= 0xe0 && c <= 0xef:
		more = 2
	case c >= 0xf0 && c <= 0xf4:
		more = 3
	}
	// The second byte rules out overlong forms, surrogates and what is past U+10FFFF.
	switch b[0] {
	case 0xe0:
		lo = 0xa0
	case 0xed:
		hi = 0x9f
	case 0xf0:
		lo = 0x90
	case 0xf4:
		hi = 0x8f
	}
	n := 1
	for n <= more && n < len(b) && b[n] >= lo && b[n] <= hi {
		n++
		lo, hi = 0x80, 0xbf
	}
	return n
}

// start starts argv, with the settings ahead of its command in its environment.
func start(argv []string, stdout, stderr *os.File) (*exec.Cmd, error) {
	at := node.CommandAt(argv)
	command := argv[at:]
	env := append(os.Environ(), argv[:at]...) // the last of a name is the one used
	try := func(file string, args []string) (*exec.Cmd, error) {
		c := proc.Grouped(file, args[1:]...)
		c.Args[0] = args[0]
		c.Env, c.Stdout, c.Stderr = env, stdout, stderr
		return c, c.Start()
	}

	var failed error = &exec.Error{Name: command[0], Err: exec.ErrNotFound}
	for _, file := range filesNamed(command[0], env) {
		c, err := try(file, command)
		// A script with no #! line is the shell's to run. Behind --, since its
		// path can start with a dash.
		if errors.Is(err, syscall.ENOEXEC) {
			c, err = try("/bin/sh", slices.Concat([]string{"sh", "--", file}, command[1:]))
		}
		if err == nil {
			return c, nil
		}
		// A later directory may hold one that runs.
		missing := errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR)
		if !missing || file == command[0] {
			failed = err
		}
		if !missing && !errors.Is(err, syscall.EACCES) {
			break
		}
	}
	return nil, failed
}

// filesNamed is where a command may be: itself when it is a path, or in each
// directory of env's PATH, relative ones included.
func filesNamed(command string, env []string) []string {
	if strings.Contains(command, "/") {
		return []string{command}
	}
	path := "/usr/bin:/bin"
	for _, setting := range env {
		if value, ok := strings.CutPrefix(setting, "PATH="); ok {
			path = value
		}
	}
	var files []string
	for _, dir := range strings.Split(path, ":") {
		if dir == "" {
			dir = "."
		}
		files = append(files, dir+"/"+command)
	}
	return files
}

// capture is one stream of a command: the first outputCap bytes, and whether
// there were more. The rest is read and dropped, so the command never stalls on
// a full pipe. kept and cut are for after close.
type capture struct {
	kept bytes.Buffer
	cut  bool
	r, w *os.File
	done chan struct{} // closed at the end of the stream
}

func (c *capture) open() (err error) {
	c.r, c.w, err = os.Pipe()
	return err
}

// read starts reading, once the command holds the other end.
func (c *capture) read() {
	_ = c.w.Close()
	c.done = make(chan struct{})
	go func() {
		defer close(c.done)
		_, _ = io.Copy(c, c.r)
	}()
}

// close stops reading, whoever still holds the other end. It may be called twice.
func (c *capture) close() {
	_ = c.w.Close()
	_ = c.r.Close()
	if c.done != nil {
		<-c.done
	}
}

func (c *capture) Write(b []byte) (int, error) {
	room := min(outputCap-c.kept.Len(), len(b))
	c.kept.Write(b[:room])
	c.cut = c.cut || room < len(b)
	return len(b), nil
}
