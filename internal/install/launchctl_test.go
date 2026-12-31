package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeLaunchctl models launchd's actual timing: bootout returns before launchd
// has let go of the label, so the label stays loaded for a few more probes.
type fakeLaunchctl struct {
	loaded       bool
	releaseAfter int // probes still reporting the job after bootout
	unanswered   int // probes that fail before one gets an answer
	disabled     bool
	unreadable   error // what Disabled fails with
	refuse       error // what bootstrap fails with
	unstoppable  error // what bootout fails with though the job is loaded
	calls        []string
}

func (f *fakeLaunchctl) Loaded(label string, _ time.Duration) (bool, error) {
	f.calls = append(f.calls, "print")
	if f.unanswered > 0 {
		f.unanswered--
		return false, errors.New("signal: killed")
	}
	if !f.loaded {
		return false, nil
	}
	if f.releaseAfter > 0 {
		f.releaseAfter--
		return true, nil
	}
	return false, nil
}

func (f *fakeLaunchctl) Bootout(label string) error {
	f.calls = append(f.calls, "bootout")
	if !f.loaded {
		return errors.New("no such process")
	}
	return f.unstoppable
}

func (f *fakeLaunchctl) Bootstrap(plist string) error {
	f.calls = append(f.calls, "bootstrap")
	if f.releaseAfter > 0 {
		return errors.New("Input/output error")
	}
	if f.disabled {
		return errors.New("service is disabled")
	}
	if f.refuse != nil {
		return f.refuse
	}
	f.loaded = true
	return nil
}

func (f *fakeLaunchctl) Disabled(string) (bool, error) { return f.disabled, f.unreadable }
func (f *fakeLaunchctl) Enable(string) error           { f.disabled = false; return nil }
func (f *fakeLaunchctl) Disable(string) error          { f.disabled = true; return nil }

// sleeps is a poll with time for n sleeps, on a clock that only they move.
func sleeps(n int) Wait {
	var now time.Time
	return Wait{For: time.Duration(n) * time.Second, Now: func() time.Time { return now }, Sleep: func() { now = now.Add(time.Second) }}
}

func TestReloadWaitsForLaunchdToLetGoBeforeBootstrapping(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, releaseAfter: 3}
	w := sleeps(10)
	began := w.Now()
	if err := Reload(f, "dev.x", "/tmp/x.plist", w); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	got := strings.Join(f.calls, " ")
	if !strings.HasPrefix(got, "bootout print") {
		t.Errorf("calls = %q, want bootout before the first print", got)
	}
	if !strings.HasSuffix(got, "bootstrap") {
		t.Errorf("calls = %q, want bootstrap last", got)
	}
	if strings.Count(got, "bootstrap") != 1 {
		t.Errorf("calls = %q, want exactly one bootstrap (never into the gap)", got)
	}
	if w.Now() == began {
		t.Error("Reload did not wait between print calls")
	}
}

func TestReloadBootstrapsImmediatelyWhenNothingIsLoaded(t *testing.T) {
	f := &fakeLaunchctl{loaded: false}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(10)); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if !f.loaded {
		t.Error("job was not bootstrapped")
	}
}

// Giving up leaves the app stopped, so a label released during the last sleep
// still has to be noticed.
func TestReloadChecksAgainAfterItsLastSleep(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, releaseAfter: 3}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); err != nil {
		t.Errorf("Reload: %v", err)
	}
}

// launchctl's reason for not stopping a job is the only explanation there is
// for a label that never comes free.
func TestReloadSaysWhyTheOldJobWouldNotStop(t *testing.T) {
	for name, unanswered := range map[string]int{"still loaded": 0, "launchd not answering": 100} {
		t.Run(name, func(t *testing.T) {
			refused := errors.New("Operation not permitted")
			f := &fakeLaunchctl{loaded: true, releaseAfter: 100, unanswered: unanswered, unstoppable: refused}
			err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3))
			if !errors.Is(err, refused) {
				t.Errorf("Reload: %v, want it to carry bootout's %q", err, refused)
			}
		})
	}
}

func TestReloadGivesUpRatherThanBootstrappingIntoTheGap(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, releaseAfter: 100}
	err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3))
	if err == nil {
		t.Fatal("want an error when launchd never lets go, got nil")
	}
	if !strings.Contains(err.Error(), "dev.x") {
		t.Errorf("error = %q, want it to name the label", err)
	}
	if strings.Contains(strings.Join(f.calls, " "), "bootstrap") {
		t.Error("Reload bootstrapped anyway; that is the Input/output error this loop exists to avoid")
	}
}

// A probe that failed is not launchd saying the label is gone.
func TestReloadKeepsPollingPastAProbeThatFails(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, unanswered: 1, releaseAfter: 2}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(10)); err != nil {
		t.Errorf("Reload: %v", err)
	}
}

func TestReloadReportsWhyItsProbesFailed(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, unanswered: 100}
	err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3))
	if err == nil || !strings.Contains(err.Error(), "signal: killed") {
		t.Errorf("error = %v, want the last probe's", err)
	}
	if strings.Contains(strings.Join(f.calls, " "), "bootstrap") {
		t.Error("Reload bootstrapped without knowing the label was gone")
	}
}

func TestUnloadTakesOnlyLaunchdsWordThatNothingWasLoaded(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		was, wantErr bool
	}{
		{"unloaded", `[ "$1" = bootout ] && exit 0; exit 113`, true, false},
		{"unloaded after a few checks", `[ "$1" = bootout ] && exit 0; echo >> "$0.asked"; [ $(wc -l < "$0.asked") -gt 2 ] && exit 113; exit 0`, true, false},
		{"never let go", "exit 0", true, true},
		{"was not loaded", `[ "$1" = bootout ] && exit 3; exit 113`, false, false},
		{"already stopping", `[ "$1" = bootout ] && exit 36; [ -e "$0.asked" ] && exit 113; touch "$0.asked"`, true, false},
		{"still loaded", `[ "$1" = bootout ] && exit 5; exit 0`, true, true},
		{"no answer", "exit 1", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubLaunchctl(t, tc.script)
			was, err := Unload(NewCLI(), "dev.x", sleeps(3))
			if was != tc.was || (err != nil) != tc.wantErr {
				t.Errorf("Unload = %v, %v; want %v, error %v", was, err, tc.was, tc.wantErr)
			}
		})
	}
}

// stubLaunchctl puts a shell script on PATH as launchctl.
func stubLaunchctl(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "launchctl"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
}

func TestLoadedTakesOnlyLaunchctlsOwnAnswerForGone(t *testing.T) {
	for _, tc := range []struct {
		name, script    string
		loaded, wantErr bool
	}{
		{"loaded", "exit 0", true, false},
		{"gone", "exit 113", false, false},
		{"another failure", "exit 1", false, true},
		{"killed", "kill -9 $$", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubLaunchctl(t, tc.script)
			loaded, err := NewCLI().Loaded("dev.x", time.Minute)
			if loaded != tc.loaded || (err != nil) != tc.wantErr {
				t.Errorf("Loaded = %v, %v; want %v, error %v", loaded, err, tc.loaded, tc.wantErr)
			}
		})
	}
}

func TestReloadStartsAnAgentOffAtLoginAndLeavesItOff(t *testing.T) {
	f := &fakeLaunchctl{disabled: true}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if !f.loaded {
		t.Error("the agent was left stopped")
	}
	if !f.disabled {
		t.Error("the agent now loads at login")
	}
}

// Bootstrap refuses a disabled label, so an agent stopped without knowing that
// could not be started again.
func TestReloadStopsNothingItMayNotBeAbleToStart(t *testing.T) {
	unread := errors.New("print-disabled failed")
	f := &fakeLaunchctl{loaded: true, releaseAfter: 1, disabled: true, unreadable: unread}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); !errors.Is(err, unread) {
		t.Errorf("error = %v, want why the setting is unknown", err)
	}
	if got := strings.Join(f.calls, " "); strings.Contains(got, "boot") {
		t.Errorf("calls = %q, want the running agent left alone", got)
	}
	f = &fakeLaunchctl{unreadable: unread}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); err != nil || !f.loaded {
		t.Errorf("with none running: %v, loaded = %v, want it started", err, f.loaded)
	}
}

func TestReloadLeavesAnAgentOffAtLoginWhenBootstrapFails(t *testing.T) {
	refused := errors.New("bad plist")
	f := &fakeLaunchctl{disabled: true, refuse: refused}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); !errors.Is(err, refused) {
		t.Errorf("error = %v, want bootstrap's", err)
	}
	if !f.disabled {
		t.Error("the agent now loads at login")
	}
}

// An enable that launchctl never answered may have landed all the same.
func TestReloadLeavesAnAgentOffAtLoginWhenEnablingFails(t *testing.T) {
	f := &unansweredEnable{fakeLaunchctl{disabled: true}}
	if err := Reload(f, "dev.x", "/tmp/x.plist", sleeps(3)); !errors.Is(err, errNoAnswer) {
		t.Errorf("error = %v, want enable's", err)
	}
	if !f.disabled {
		t.Error("the agent now loads at login")
	}
}

type unansweredEnable struct{ fakeLaunchctl }

func (u *unansweredEnable) Enable(label string) error {
	return errors.Join(u.fakeLaunchctl.Enable(label), errNoAnswer)
}

// Nothing else ends a reload: a Ctrl-C waits for it.
func TestReloadEndsWhenLaunchctlHangs(t *testing.T) {
	for _, tc := range []struct{ name, script, want string }{
		{"bootout", `[ "$1" = bootout ] && exec sleep 60; exit 0`, "launchd still holds dev.x"},
		{"print", `[ "$1" = print ] && exec sleep 60; exit 0`, "cannot tell whether launchd still holds dev.x"},
		// The answer the poll did get is worth more than the check it cut short.
		{"a later print", `[ "$1" = print ] || exit 0; [ -e "$0.asked" ] && exec sleep 60; touch "$0.asked"`, "launchd still holds dev.x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran := filepath.Join(t.TempDir(), "ran")
			stubLaunchctl(t, `echo "$1" >> '`+ran+"'\n"+tc.script)
			c := NewCLI()
			c.limit = 3 * time.Second
			w := DefaultWait()
			w.For = 3 * time.Second
			began := time.Now()
			err := Reload(c, "dev.x", "/tmp/x.plist", w)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Reload = %v, want %q", err, tc.want)
			}
			if took := time.Since(began); took > 40*time.Second {
				t.Errorf("took %v, as long as the hung launchctl", took)
			}
			if calls, err := os.ReadFile(ran); err != nil || strings.Contains(string(calls), "bootstrap") {
				t.Errorf("launchctl ran %q, %v, want no bootstrap", calls, err)
			}
		})
	}
}

func TestDisabledReadsEitherSpellingOfTheDatabase(t *testing.T) {
	stubLaunchctl(t, `cat <<'END'
	disabled services = {
		"dev.off" => disabled
		"dev.old.off" => true
		"dev.on" => enabled
		"dev.old.on" => false
	}
END`)
	for label, want := range map[string]bool{
		"dev.off": true, "dev.old.off": true, "dev.on": false, "dev.old.on": false, "dev": false,
	} {
		if got, err := NewCLI().Disabled(label); err != nil || got != want {
			t.Errorf("Disabled(%q) = %v, %v; want %v", label, got, err, want)
		}
	}
}

// Ctrl-C goes to the terminal's whole foreground process group, so a launchctl
// left in perch's would be ended halfway through a reload perch is finishing.
func TestCLIRunsLaunchctlInItsOwnProcessGroup(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho \"pid $$ group $(ps -o pgid= -p $$ | tr -d ' ')\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "launchctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	err := NewCLI().Bootout("dev.x")
	if err == nil {
		t.Fatal("want the script's failure")
	}
	var pid, group int
	if _, scan := fmt.Sscanf(err.Error()[strings.Index(err.Error(), "pid"):], "pid %d group %d", &pid, &group); scan != nil {
		t.Fatalf("%v: %v", err, scan)
	}
	if pid != group {
		t.Errorf("launchctl %d ran in group %d, want its own", pid, group)
	}
}
