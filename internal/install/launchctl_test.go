package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeLaunchctl models launchd's actual timing: bootout returns before launchd
// has let go of the label, so the label stays loaded for a few more probes.
type fakeLaunchctl struct {
	loaded       bool
	releaseAfter int // probes still reporting the job after bootout
	unanswered   int // probes that fail before one gets an answer
	disabled     bool
	refuse       error // what bootstrap fails with
	unstoppable  error // what bootout fails with though the job is loaded
	calls        []string
}

func (f *fakeLaunchctl) Loaded(label string) (bool, error) {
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

func (f *fakeLaunchctl) Disabled(string) (bool, error) { return f.disabled, nil }
func (f *fakeLaunchctl) Enable(string) error           { f.disabled = false; return nil }
func (f *fakeLaunchctl) Disable(string) error          { f.disabled = true; return nil }

func TestReloadWaitsForLaunchdToLetGoBeforeBootstrapping(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, releaseAfter: 3}
	var slept int
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 10, Sleep: func() { slept++ }}); err != nil {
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
	if slept == 0 {
		t.Error("Reload did not wait between print calls")
	}
}

func TestReloadBootstrapsImmediatelyWhenNothingIsLoaded(t *testing.T) {
	f := &fakeLaunchctl{loaded: false}
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 10, Sleep: func() {}}); err != nil {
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
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}}); err != nil {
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
			err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}})
			if !errors.Is(err, refused) {
				t.Errorf("Reload: %v, want it to carry bootout's %q", err, refused)
			}
		})
	}
}

func TestReloadGivesUpRatherThanBootstrappingIntoTheGap(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, releaseAfter: 100}
	err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}})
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
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 10, Sleep: func() {}}); err != nil {
		t.Errorf("Reload: %v", err)
	}
}

func TestReloadReportsWhyItsProbesFailed(t *testing.T) {
	f := &fakeLaunchctl{loaded: true, unanswered: 100}
	err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}})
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
		{"unloaded", "exit 0", true, false},
		{"was not loaded", `[ "$1" = bootout ] && exit 3; exit 113`, false, false},
		{"still loaded", `[ "$1" = bootout ] && exit 5; exit 0`, true, true},
		{"no answer", "exit 1", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubLaunchctl(t, tc.script)
			was, err := Unload(NewCLI(), "dev.x")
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
			loaded, err := NewCLI().Loaded("dev.x")
			if loaded != tc.loaded || (err != nil) != tc.wantErr {
				t.Errorf("Loaded = %v, %v; want %v, error %v", loaded, err, tc.loaded, tc.wantErr)
			}
		})
	}
}

func TestReloadStartsAnAgentOffAtLoginAndLeavesItOff(t *testing.T) {
	f := &fakeLaunchctl{disabled: true}
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}}); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if !f.loaded {
		t.Error("the agent was left stopped")
	}
	if !f.disabled {
		t.Error("the agent now loads at login")
	}
}

func TestReloadLeavesAnAgentOffAtLoginWhenBootstrapFails(t *testing.T) {
	refused := errors.New("bad plist")
	f := &fakeLaunchctl{disabled: true, refuse: refused}
	if err := Reload(f, "dev.x", "/tmp/x.plist", Wait{Tries: 3, Sleep: func() {}}); !errors.Is(err, refused) {
		t.Errorf("error = %v, want bootstrap's", err)
	}
	if !f.disabled {
		t.Error("the agent now loads at login")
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
