// Command perch generates a macOS menu bar app from a menubar.yaml.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/install"
	"github.com/orochi235/perch/v2/internal/proc"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/schema"
	"github.com/orochi235/perch/v2/internal/shape"
	"github.com/orochi235/perch/v2/internal/spec/watch"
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
	compile  install.Compiler                             // nil compiles with swiftc
	sign     install.Signer                               // nil signs with codesign
	launchd  install.Launchctl                            // nil drives the real launchctl
	wait     install.Wait                                 // zero polls for about two seconds
	start    func(bin string) error                       // nil runs the binary in the foreground
	write    func(*project.Project, []backend.File) error // nil replaces menubar/Generated/
}

func (e *env) writeGenerated(p *project.Project, generated []backend.File) error {
	if e.write != nil {
		return e.write(p, generated)
	}
	return p.WriteGenerated(generated)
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
	c := proc.Grouped(bin)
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
			return stop.Status()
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

// lower loads the project and is the Swift for it.
func lower(dir string) (*project.Project, []backend.File, error) {
	p, err := project.Load(dir)
	if err != nil {
		return nil, nil, err
	}
	generated, err := swiftappkit.New().Emit(p.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", p.SpecPath(), err)
	}
	return p, generated, nil
}

// emit loads the project and rewrites menubar/Generated/. No other build of the
// project touches that until unlock is called, which a command that compiles it
// does once it has. Stops are caught from before the first file is written, so
// that one leaves nothing half done in a directory meant to be committed, and
// the caller releases them.
func emit(dir string, e *env) (p *project.Project, unlock func(), s *stops, err error) {
	waiting := func() { fmt.Fprintln(e.out, "waiting for another build of this project…") }
	leftover := func(left *project.Leftover) { fmt.Fprintf(e.out, "  %v\n", left) }
	if err := recoverGenerated(dir, waiting, leftover); err != nil {
		return nil, nil, nil, err
	}
	p, _, err = lower(dir)
	if err != nil {
		return nil, nil, nil, err
	}
	s = catchStops()
	unlock, err = p.Lock(s.ctx, waiting, leftover)
	if err != nil {
		s.release()
		return nil, nil, nil, err
	}
	// Read again now that no other build can write: one that began later, with a
	// newer spec, may have been here first, and this must not put the older one
	// back. The first reading is so that a project that cannot be built neither
	// waits nor gets a menubar/.
	p, generated, err := lower(dir)
	if err == nil {
		swiftappkit.Stamp(generated, release())
		err = e.writeGenerated(p, generated)
	}
	var left *project.Leftover
	if errors.As(err, &left) {
		leftover(left)
		err = nil
	}
	if err == nil {
		err = s.caught()
	}
	if err != nil {
		unlock()
		s.release()
		return nil, nil, nil, err
	}
	for _, f := range generated {
		fmt.Fprintf(e.out, "  %s\n", filepath.Join("menubar", "Generated", f.Name))
	}
	return p, unlock, s, nil
}

// recoverGenerated is project.Recover, whole or not at all when a stop comes.
func recoverGenerated(dir string, waiting func(), leftover func(*project.Leftover)) error {
	s := catchStops()
	defer s.release()
	if err := project.Recover(s.ctx, dir, waiting, leftover); err != nil {
		return err
	}
	return s.caught()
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
	p, unlock, s, err := emit(root, e)
	if err != nil {
		return err
	}
	defer s.release()
	defer unlock()
	if stop := s.caught(); stop != nil {
		return stop
	}
	fmt.Fprintf(e.out, "built %s\n", p.Spec.App.Name)
	return s.caught()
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
	p, unlock, s, err := emit(root, e)
	if err != nil {
		return err
	}
	defer s.release()
	defer unlock()
	tmp, err := os.MkdirTemp("", "perch-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	dest := filepath.Join(tmp, p.Spec.App.Name+".app")
	app := appOf(p)
	built, err := stageApp(p, app, dest, nil, e, s)
	if err == nil {
		err = publishApp(built, e)
	}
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
	p, unlock, s, err := emit(root, e)
	if err != nil {
		return err
	}
	defer s.release()
	defer unlock()
	bundle, err := p.BundlePath()
	if err != nil {
		return err
	}
	plistPath, err := p.PlistPath()
	if err != nil {
		return err
	}

	// Staged first, so a plist that cannot be written fails the install before
	// the compile, and published as part of replacing the app, so one that cannot
	// be put in place then leaves the app already there.
	app := appOf(p)
	// The directory -C moved perch into, as perch run gives the app. It is
	// unknown only when it has been deleted, and then there is none to give.
	wd, _ := os.Getwd()
	agent, err := install.StageAgent(plistPath, app.ID, install.AgentPlist(app.ID, executable(bundle, app), install.InstallPATH(), wd))
	if err != nil {
		return err
	}
	defer agent.Discard()
	built, err := stageApp(p, app, bundle, agent.Publish, e, s)
	if err != nil {
		return err
	}
	defer built.Discard()
	done, err := lockAgents(plistPath, bundle, app.ID, e, s)
	if err != nil {
		return err
	}
	defer done()
	// Read before the new plist takes the place of the only record of it. One
	// that names no app of perch's has nothing here to remove; one that cannot be
	// read may name an app nothing would then find.
	was, err := install.AgentBundle(plistPath, filepath.Dir(bundle))
	var unread *os.PathError
	if errors.As(err, &unread) {
		return fmt.Errorf("nothing was installed: %w", err)
	}
	if err := publishApp(built, e); err != nil {
		return err
	}
	unlock() // only now, so that a later build of this project is published later
	// LaunchServices caches icons per bundle, so a changed icon does not appear
	// until the bundle's mtime moves.
	now := time.Now()
	_ = os.Chtimes(bundle, now, now)
	fmt.Fprintf(e.out, "  %s\n  %s\n", bundle, plistPath)
	if was != "" {
		removeRenamed(was, bundle, app.ID, e)
	}

	// Once the new app is in place a stop waits for Reload: until then launchd
	// runs the replaced one, which may be deleted by now, and between the bootout
	// and the end of the bootstrap the agent is stopped, or on at login when it was
	// off.
	fmt.Fprintln(e.out, "loading…")
	if err := install.Reload(e.launchctl(), app.ID, plistPath, e.waiter()); err != nil {
		return err
	}
	fmt.Fprintf(e.out, "%s is running\n", app.Name)
	fmt.Fprint(e.out, networkNote(p.Spec))
	return s.caught()
}

// removeRenamed deletes the app an install replaced where that had another
// app.name. The new one is in place by now, so one that cannot be deleted is only
// reported.
func removeRenamed(was, bundle, id string, e *env) {
	// Asked of the volume: one that ignores case has both names for the new app.
	old, err := os.Lstat(was)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if now, statErr := os.Lstat(bundle); err == nil && statErr == nil && os.SameFile(old, now) {
		return
	}
	claim, err := install.CheckOwner(was, id)
	if claim == install.Ours {
		var left error
		if left, err = removeApp(was, id, e); left != nil {
			err = left
		}
	}
	if err != nil {
		fmt.Fprintf(e.out, "  the app under its earlier name was not removed: %v\n", err)
	}
}

// lockAgents is install.LockAgents for one app. What a killed install left and
// cannot be cleared away is only reported.
func lockAgents(plistPath, bundle, id string, e *env, s *stops) (unlock func(), err error) {
	return install.LockAgents(s.ctx, plistPath, filepath.Dir(bundle), id, func() {
		fmt.Fprintln(e.out, "waiting for another perch install or uninstall…")
	}, func(left error) {
		fmt.Fprintf(e.out, "  %v\n", left)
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
	s := catchStops() // so that Ctrl-C does not end this halfway
	defer s.release()
	done, err := lockAgents(plistPath, bundle, id, e, s)
	if err != nil {
		return err
	}
	defer done()
	if err := install.CheckAgent(plistPath, id); err != nil {
		return fmt.Errorf("nothing was removed: %w", err)
	}
	// The spec's app.name may have changed since the install; the plist still
	// says where the app went.
	recorded, unknown := install.AgentBundle(plistPath, filepath.Dir(bundle))
	var unread *os.PathError
	if errors.As(unknown, &unread) {
		return fmt.Errorf("nothing was removed: %w", unknown)
	}
	byPlist := recorded != ""
	if !byPlist {
		recorded = bundle
	}
	// Asked before anything is touched: the plist is what finds the app on a
	// retry, so it stays until every app here is known for ours or not.
	claim, theirs := install.CheckOwner(recorded, id)
	// An app deleted only in part may have lost its Info.plist. The LaunchAgent
	// plist still says the rest is this app's; app.name alone would be a guess.
	if byPlist && errors.Is(theirs, install.ErrUnidentified) {
		claim = install.Ours
	}
	named := install.Absent
	if recorded != bundle {
		var err error
		if named, err = install.CheckOwner(bundle, id); named == install.Unknown {
			return fmt.Errorf("nothing was removed: %w", err)
		}
	}
	if claim == install.Unknown {
		return fmt.Errorf("nothing was removed: %w", theirs)
	}

	if stop := s.caught(); stop != nil {
		return stop
	}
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
	if claim == install.Foreign {
		fmt.Fprintf(e.out, "  left in place: %v\n", theirs)
	}
	var left error
	if claim == install.Ours {
		if left, err = removeApp(recorded, id, e); err != nil {
			return err
		}
	}
	// On a volume that ignores case, both names can be the one just removed.
	if _, err := os.Lstat(bundle); err == nil && named == install.Ours {
		more, err := removeApp(bundle, id, e)
		if err != nil {
			return err
		}
		left = errors.Join(left, more)
	}
	// Last, because it is what finds the app if removing that has to be retried.
	if err := os.Remove(plistPath); err == nil {
		fmt.Fprintf(e.out, "  removed %s\n", plistPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.Join(left, err)
	}
	if left != nil {
		return left
	}
	fmt.Fprintf(e.out, "%s is uninstalled\n", p.Spec.App.Name)
	return s.caught()
}

// removeApp deletes an app and says so. left is an app that is out of its place
// and only partly deleted, which a retry could do no more about.
func removeApp(bundle, id string, e *env) (left, err error) {
	err = install.RemoveBundle(bundle, id)
	var leftover *install.Leftover
	if errors.As(err, &leftover) {
		return leftover, nil
	}
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(e.out, "  removed %s\n", bundle)
	return nil, nil
}

// repeated collects a flag given more than once.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

func runShape(args []string, e *env) error {
	fs, dir := flagsAnywhere("shape")
	var from, samples repeated
	fs.Var(&from, "from", "command to run once, as a run watch would: its argv, with any NAME=value ahead of it set as a variable. Quotes and backslashes group words, but no shell runs and nothing is expanded. One still going after a minute, or printing over 4 MiB to stdout, fails; repeatable")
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

	docs, err := sampleAll(from)
	if err != nil {
		return err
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
	// One write, whose error is the command's: a script redirecting this has only
	// the exit status to tell it the file is short.
	body = strings.ReplaceAll(strings.TrimRight(body, "\n"), "\n", "\n  ")
	_, err = fmt.Fprintf(e.out, "shape:\n  %s\n", body)
	return err
}

// sampleAll is what each command prints. Every one runs in a process group that
// the terminal's Ctrl-C does not reach, so perch catches it for them.
func sampleAll(commands []string) ([][]byte, error) {
	s := catchStops()
	defer s.release()
	var docs [][]byte
	for _, cmd := range commands {
		argv, err := splitArgv(cmd)
		if err != nil {
			return nil, fmt.Errorf("--from: %w in %s", err, cmd)
		}
		out, err := sample(s.ctx, argv, watch.DefaultRunTimeout)
		if err != nil {
			return nil, fmt.Errorf("running %s: %w", cmd, err)
		}
		docs = append(docs, out)
	}
	return docs, s.caught()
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
		_, err := io.WriteString(e.out, body)
		return err
	}
	s := catchStops() // so that Ctrl-C leaves no staged file behind
	defer s.release()
	if err := rewrite(*out, []byte(body)); err != nil {
		return err
	}
	return s.caught()
}

// rewrite is os.WriteFile for a file someone is using: one already at path is
// whole there, old or new, whatever stops the write. The new one takes its place
// and its mode, at the end of any links to it. What is no file in a directory, a
// pipe or /dev/stdout, has nothing to lose and is written as it is.
func rewrite(path string, body []byte) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return os.WriteFile(path, body, 0o644)
	}
	if err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	// Redirected to a file, /dev/stdout reads as that file.
	if !info.Mode().IsRegular() || strings.HasPrefix(real, "/dev/") {
		return os.WriteFile(path, body, 0o644)
	}
	// A rename asks nothing of the file it replaces, which may be read-only.
	f, err := os.OpenFile(real, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_ = f.Close()
	staged, err := files.Stage(filepath.Dir(real), ".perch-schema-", body)
	if err != nil {
		return err
	}
	err = os.Chmod(staged, info.Mode().Perm())
	if err == nil {
		err = os.Rename(staged, real)
	}
	if err != nil {
		return errors.Join(err, os.Remove(staged))
	}
	return nil
}
