// Command perch generates a macOS menu bar app from a menubar.yaml.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/install"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/schema"
	"github.com/orochi235/perch/v2/internal/shape"
)

const usage = `perch generates a macOS menu bar app from a menubar.yaml.

  perch init          write a starter menubar.yaml and its editor schema
  perch build         emit Swift into menubar/Generated/
  perch run           build, compile, run in the foreground
  perch install       build, compile, bundle, write the plist, bootstrap
  perch uninstall     bootout and remove
  perch shape         run a command once and write its shape declaration
  perch schema        write the JSON Schema for menubar.yaml, or with -template for a template file

Flags come after the command; -C sets the directory to work in.
`

// env is everything a command reaches the outside world through, so a test can
// drive the whole of install without compiling Swift or loading a LaunchAgent.
type env struct {
	out, err io.Writer
	compile  install.Compiler       // nil compiles with swiftc
	sign     install.Signer         // nil signs with codesign
	launchd  install.Launchctl      // nil drives the real launchctl
	wait     install.Wait           // zero polls for about two seconds
	start    func(bin string) error // nil runs the binary in the foreground
}

func (e *env) launchctl() install.Launchctl {
	if e.launchd != nil {
		return e.launchd
	}
	return install.NewCLI()
}

func (e *env) waiter() install.Wait {
	if e.wait.Sleep != nil {
		return e.wait
	}
	return install.DefaultWait()
}

func (e *env) run(bin string, s *stops) error {
	if e.start != nil {
		return e.start(bin)
	}
	c := exec.Command(bin)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return s.runChild(c)
}

func main() {
	os.Exit(run(os.Args[1:], &env{out: os.Stdout, err: os.Stderr}))
}

// run is main without the process: it returns the exit status rather than
// taking it, so every command is reachable from a test.
func run(args []string, e *env) int {
	if len(args) == 0 {
		fmt.Fprint(e.err, usage)
		return 2
	}
	cmd, rest := args[0], args[1:]

	var err error
	switch cmd {
	case "init":
		err = runInit(rest, e)
	case "build":
		err = runBuild(rest, e)
	case "run":
		err = runRun(rest, e)
	case "install":
		err = runInstall(rest, e)
	case "uninstall":
		err = runUninstall(rest, e)
	case "shape":
		err = runShape(rest, e)
	case "schema":
		err = runSchema(rest, e)
	case "-h", "--help", "help":
		fmt.Fprint(e.out, usage)
		return 0
	default:
		fmt.Fprintf(e.err, "perch: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		// The flag package has already printed the complaint and the flags the
		// command takes; saying it again just buries the usage.
		var bad badFlag
		if errors.As(err, &bad) {
			return 2
		}
		var stop stopped
		if errors.As(err, &stop) {
			return 128 + int(stop.sig) // what a shell reports for the signal
		}
		fmt.Fprintf(e.err, "perch: %v\n", err)
		return 1
	}
	return 0
}

// badFlag is a flag the command does not take, which is a usage failure rather
// than a failure of the work.
type badFlag struct{ error }

// parse reads a command's flags. Asked for help, it prints the command's usage
// to stdout and returns flag.ErrHelp; any other failure is a badFlag, with the
// same usage on stderr. No command takes a positional argument, and the flag
// package stops at the first one, so a -C after it would go unread and the
// command act on the wrong project: that is refused too.
func parse(fs *flag.FlagSet, args []string, e *env) error {
	var said bytes.Buffer
	fs.SetOutput(&said)
	err := fs.Parse(args)
	if err == nil && fs.NArg() > 0 {
		err = fmt.Errorf("unexpected argument: %s", fs.Arg(0))
		fmt.Fprintln(&said, err)
		fs.Usage()
	}
	switch {
	case err == nil:
		return nil
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprint(e.out, said.String())
		return err
	default:
		fmt.Fprint(e.err, said.String())
		return badFlag{err}
	}
}

// newFlags reports a bad flag rather than exiting, so a test sees the status
// run would have returned.
func newFlags(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ContinueOnError)
}

func flags(name string) (*flag.FlagSet, *string) {
	fs := newFlags(name)
	dir := fs.String("C", ".", "project directory holding menubar.yaml")
	return fs, dir
}

// flagsAnywhere is flags for a command that needs no project.
func flagsAnywhere(name string) (*flag.FlagSet, *string) {
	fs := newFlags(name)
	dir := fs.String("C", ".", "directory to work in")
	return fs, dir
}

// enter moves perch into the directory -C names, so that everything after it,
// each program perch starts included, works as if perch had been started there.
// It returns the project's root, which is absolute after a move so that errors
// name a path the caller can use.
func enter(dir string) (string, error) {
	if dir == "" || dir == "." {
		return ".", nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	// The path as given: cleaning it first would lose a link before a "..".
	if err := os.Chdir(dir); err != nil {
		return "", err
	}
	// Getwd believes PWD only where it names this directory, so a link in the
	// path keeps its name, as cd has it, and a wrong abs is put right.
	if err := os.Setenv("PWD", abs); err != nil {
		return "", err
	}
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return root, os.Setenv("PWD", root)
}

// emit loads the project and rewrites menubar/Generated/. No other build of the
// project touches that until unlock is called, which a command that compiles it
// does once it has.
func emit(dir string, e *env) (p *project.Project, unlock func(), err error) {
	p, err = project.Load(dir)
	if err != nil {
		return nil, nil, err
	}
	files, err := swiftappkit.New().Emit(p.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", p.SpecPath(), err)
	}
	unlock, err = p.Lock(func() {
		fmt.Fprintln(e.out, "waiting for another build of this project…")
	})
	if err != nil {
		return nil, nil, err
	}
	if err := p.WriteGenerated(files); err != nil {
		unlock()
		return nil, nil, err
	}
	for _, f := range files {
		fmt.Fprintf(e.out, "  %s\n", filepath.Join("menubar", "Generated", f.Name))
	}
	return p, unlock, nil
}

func runBuild(args []string, e *env) error {
	fs, dir := flags("build")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	root, err := enter(*dir)
	if err != nil {
		return err
	}
	p, unlock, err := emit(root, e)
	if err != nil {
		return err
	}
	defer unlock()
	fmt.Fprintf(e.out, "built %s\n", p.Spec.App.Name)
	return nil
}

func runRun(args []string, e *env) error {
	fs, dir := flags("run")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	root, err := enter(*dir)
	if err != nil {
		return err
	}
	p, unlock, err := emit(root, e)
	if err != nil {
		return err
	}
	defer unlock()
	s := catchStops()
	defer s.release()
	tmp, err := os.MkdirTemp("", "perch-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	dest := filepath.Join(tmp, p.Spec.App.Name+".app")
	app := appOf(p)
	err = bundleApp(p, app, dest, nil, e, s)
	unlock() // the app runs until Ctrl-C, and builds go on meanwhile
	if err != nil {
		return err
	}
	bin := executable(dest, app)
	fmt.Fprintf(e.out, "running %s (ctrl-c to stop)\n", bin)
	return e.run(bin, s)
}

func runInstall(args []string, e *env) error {
	fs, dir := flags("install")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	root, err := enter(*dir)
	if err != nil {
		return err
	}
	p, unlock, err := emit(root, e)
	if err != nil {
		return err
	}
	defer unlock()
	bundle, err := p.BundlePath()
	if err != nil {
		return err
	}
	plistPath, err := p.PlistPath()
	if err != nil {
		return err
	}

	s := catchStops()
	defer s.release()
	app := appOf(p)
	// The directory -C moved perch into, as perch run gives the app. It is
	// unknown only when it has been deleted, and then there is none to give.
	wd, _ := os.Getwd()
	agent, err := install.StageAgent(plistPath, app.ID, install.AgentPlist(app.ID, executable(bundle, app), install.InstallPATH(), wd))
	if err != nil {
		return err
	}
	letOthersIn := func() {}
	defer func() { letOthersIn() }()
	defer agent.Discard()
	ready := func() error {
		unlock() // compiled, so builds of this project go on while this waits
		unlock, err := lockInstalls(s.ctx, plistPath, e)
		if err != nil {
			return err
		}
		letOthersIn = unlock
		// The plist goes in just before the app does, so one that cannot be
		// replaced fails the install while the app already there still stands.
		return agent.Publish()
	}
	if err := bundleApp(p, app, bundle, ready, e, s); err != nil {
		if back := agent.PutBack(); back != nil {
			return fmt.Errorf("%v; %w", err, back) // not as a stop, which goes unreported
		}
		return err
	}
	// LaunchServices caches icons per bundle, so a changed icon does not appear
	// until the bundle's mtime moves.
	now := time.Now()
	_ = os.Chtimes(bundle, now, now)
	fmt.Fprintf(e.out, "  %s\n", bundle)
	fmt.Fprintf(e.out, "  %s\n", plistPath)
	// A stop too late to keep the old app still leaves the new one and its
	// plist agreeing.
	if stop := s.caught(); stop != nil {
		return stop
	}

	// Between the bootout and the end of the bootstrap the agent is stopped, or
	// on at login when it was off, so a stop from here waits for Reload.
	fmt.Fprintln(e.out, "loading…")
	if err := install.Reload(e.launchctl(), app.ID, plistPath, e.waiter()); err != nil {
		return err
	}
	fmt.Fprintf(e.out, "%s is running\n", app.Name)
	fmt.Fprint(e.out, networkNote(p.Spec))
	return s.caught()
}

// lockInstalls keeps other installs and uninstalls out until unlock is called.
func lockInstalls(ctx context.Context, plistPath string, e *env) (unlock func(), err error) {
	return install.Lock(ctx, filepath.Dir(plistPath), func() {
		fmt.Fprintln(e.out, "waiting for another install or uninstall…")
	})
}

func runUninstall(args []string, e *env) error {
	fs, dir := flags("uninstall")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	root, err := enter(*dir)
	if err != nil {
		return err
	}
	p, err := project.LoadIdentity(root)
	if err != nil {
		return err
	}
	bundle, err := p.BundlePath()
	if err != nil {
		return err
	}
	id := p.Spec.App.ID
	plistPath, err := p.PlistPath()
	if err != nil {
		return err
	}
	unlock, err := lockInstalls(context.Background(), plistPath, e)
	if err != nil {
		return fmt.Errorf("nothing was removed: %w", err)
	}
	defer unlock()
	if err := install.CheckAgent(plistPath, id); err != nil {
		return fmt.Errorf("nothing was removed: %w", err)
	}
	// The spec's app.name may have changed since the install; the plist still
	// says where the app went.
	recorded, unknown := install.AgentBundle(plistPath, filepath.Dir(bundle))
	was, err := install.Unload(e.launchctl(), id, e.waiter())
	if err != nil {
		return fmt.Errorf("nothing was removed: %w", err)
	}
	if !was {
		fmt.Fprintf(e.out, "  %s was not loaded\n", id)
	}
	if unknown != nil {
		fmt.Fprintf(e.out, "  cannot tell which app was installed, so going by app.name: %v\n", unknown)
	}
	named := recorded != ""
	if !named {
		recorded = bundle
	}
	err = install.CheckOwner(recorded, id)
	// An uninstall that failed partway may have taken Info.plist already. The
	// plist still says the rest is this app's; app.name alone would be a guess.
	if named && errors.Is(err, install.ErrUnidentified) {
		err = nil
	}
	if err != nil {
		fmt.Fprintf(e.out, "  left the app in place: %v\n", err)
	} else if err := remove(recorded, os.RemoveAll, e); err != nil {
		return err
	}
	if recorded != bundle && install.Owns(bundle, id) {
		if err := remove(bundle, os.RemoveAll, e); err != nil {
			return err
		}
	}
	// Last, because it is what finds the app if removing that has to be retried.
	if err := remove(plistPath, os.Remove, e); err != nil {
		return err
	}
	fmt.Fprintf(e.out, "%s is uninstalled\n", p.Spec.App.Name)
	return nil
}

// remove removes path with rm and says so, or does nothing when it is not there.
func remove(path string, rm func(string) error, e *env) error {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := rm(path); err != nil {
		return err
	}
	fmt.Fprintf(e.out, "  removed %s\n", path)
	return nil
}

// repeated collects a flag given more than once.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

func runShape(args []string, e *env) error {
	fs, dir := flagsAnywhere("shape")
	var from, samples repeated
	fs.Var(&from, "from", "command to run once, as argv: quotes and backslashes group words, but no shell runs and nothing is expanded; repeatable")
	fs.Var(&samples, "sample", "JSON file to read instead of running a command; repeatable")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	if _, err := enter(*dir); err != nil {
		return err
	}
	if len(from) == 0 && len(samples) == 0 {
		return fmt.Errorf("shape needs --from '<command>' or --sample <file>")
	}

	var docs [][]byte
	for _, cmd := range from {
		argv, err := splitArgv(cmd)
		if err != nil {
			return fmt.Errorf("--from: %w in %s", err, cmd)
		}
		if len(argv) == 0 {
			return fmt.Errorf("--from: empty; it takes the argv of a command")
		}
		out, err := runOnce(argv)
		if err != nil {
			return fmt.Errorf("running %s: %w", cmd, err)
		}
		docs = append(docs, out)
	}
	for _, path := range samples {
		out, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		docs = append(docs, out)
	}

	body, err := shape.InferAll(docs)
	if err != nil {
		return err
	}
	fmt.Fprint(e.out, "shape:\n")
	for _, line := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
		fmt.Fprintf(e.out, "  %s\n", line)
	}
	return nil
}

// runOnce captures a sample from a command. stderr goes into the error because a
// command that prints its complaint there is the usual reason shape has nothing
// to read.
func runOnce(argv []string) ([]byte, error) {
	var stderr bytes.Buffer
	c := exec.Command(argv[0], argv[1:]...)
	// Go refuses a command found through a relative PATH entry. The user put it
	// there, and the app's own lookup, /usr/bin/env, takes it.
	if errors.Is(c.Err, exec.ErrDot) {
		c.Err = nil
	}
	c.Stderr = &stderr
	// What the command left running may hold its pipes open. As the emitted
	// Watcher.run does, give that a second and take what was printed.
	c.WaitDelay = time.Second
	out, err := c.Output()
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	// Watcher.run repairs bytes that are not UTF-8, so a run watch can read them.
	return bytes.ToValidUTF8(out, []byte("\ufffd")), nil
}

func runSchema(args []string, e *env) error {
	fs, dir := flagsAnywhere("schema")
	out := fs.String("o", "", "write to a file instead of stdout")
	template := fs.Bool("template", false, "write the schema for a template file instead")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	if _, err := enter(*dir); err != nil {
		return err
	}
	body := schema.JSON()
	if *template {
		body = schema.TemplateJSON()
	}
	if *out == "" {
		fmt.Fprint(e.out, body)
		return nil
	}
	return os.WriteFile(*out, []byte(body), 0o644)
}
