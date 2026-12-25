package install

import (
	"strings"
	"testing"
)

func TestInfoPlistMarksTheAppAsAgent(t *testing.T) {
	got := InfoPlist(App{Name: "onto", ID: "dev.onto.menubar", Executable: "onto"})
	for _, want := range []string{
		"<key>LSUIElement</key>",
		"<key>CFBundleIdentifier</key>",
		"<string>dev.onto.menubar</string>",
		"<string>onto</string>",
		"<key>CFBundlePackageType</key>",
		"<string>APPL</string>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Info.plist missing %s\n%s", want, got)
		}
	}
	// LSUIElement is what keeps the app out of the Dock and the app switcher.
	if !strings.Contains(got, "<key>LSUIElement</key>\n\t<true/>") {
		t.Errorf("LSUIElement is not set true:\n%s", got)
	}
}

func TestAgentPlistRunsTheBundledBinary(t *testing.T) {
	got := AgentPlist("dev.onto.menubar", "/Users/x/Applications/onto.app/Contents/MacOS/onto", "/usr/bin", "/work")
	for _, want := range []string{
		"<string>dev.onto.menubar</string>",
		"<string>/Users/x/Applications/onto.app/Contents/MacOS/onto</string>",
		"<key>RunAtLoad</key>",
		"<key>KeepAlive</key>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("agent plist missing %s\n%s", want, got)
		}
	}
}

func TestPlistEscapesText(t *testing.T) {
	got := InfoPlist(App{Name: "a&b", ID: "x<y", Executable: "e"})
	if strings.Contains(got, "a&b") || strings.Contains(got, "x<y") {
		t.Errorf("plist did not escape XML text:\n%s", got)
	}
	if !strings.Contains(got, "a&amp;b") || !strings.Contains(got, "x&lt;y") {
		t.Errorf("plist escaping is wrong:\n%s", got)
	}
}

// A LaunchAgent inherits launchd's minimal PATH, so a bare command in run:
// cannot resolve and the widget sits there looking broken. The plist is the
// only artifact written per machine and never committed, so PATH belongs here.
func TestAgentPlistCarriesAPath(t *testing.T) {
	got := AgentPlist("dev.onto.menubar", "/x/onto", "/Users/x/.local/bin:/usr/bin", "/work")
	for _, want := range []string{
		"<key>EnvironmentVariables</key>",
		"<key>PATH</key>",
		"<string>/Users/x/.local/bin:/usr/bin</string>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("agent plist missing %s\n%s", want, got)
		}
	}
}

func TestAgentPlistEscapesThePath(t *testing.T) {
	got := AgentPlist("dev.x", "/x", "/a&b:/c", "/work")
	if strings.Contains(got, "/a&b") {
		t.Errorf("PATH was not escaped:\n%s", got)
	}
}

// launchd starts an agent in /, where run: [./bin/health] finds nothing.
func TestAgentPlistCarriesTheWorkingDirectory(t *testing.T) {
	got := AgentPlist("dev.x", "/x", "/usr/bin", "/Users/x/a&b")
	if !strings.Contains(got, "<key>WorkingDirectory</key>\n\t<string>/Users/x/a&amp;b</string>") {
		t.Errorf("agent plist does not run in the directory given:\n%s", got)
	}
	// launchd refuses to start a job whose directory is not there.
	if got := AgentPlist("dev.x", "/x", "/usr/bin", ""); strings.Contains(got, "WorkingDirectory") {
		t.Errorf("agent plist names an empty working directory:\n%s", got)
	}
}

// perch run execs the binary with perch's own environment, so the installed
// agent has to resolve commands the same way or the two diverge.
func TestInstallPATHMatchesTheInstallingProcess(t *testing.T) {
	t.Setenv("PATH", "/custom/bin:/usr/bin")
	if got := InstallPATH(); got != "/custom/bin:/usr/bin" {
		t.Errorf("InstallPATH = %q, want the installing process's PATH", got)
	}
}

// The agent runs where perch did, so an entry is read there the same way.
// Rewriting one is not the same: cleaning toolchain/.. skips the symlink that
// toolchain may be.
func TestInstallPATHLeavesRelativeEntriesAlone(t *testing.T) {
	const path = "./bin:/usr/bin::toolchain/../bin"
	t.Setenv("PATH", path)
	if got := InstallPATH(); got != path {
		t.Errorf("InstallPATH = %q, want %q", got, path)
	}
}

func TestInstallPATHFallsBackWhenUnset(t *testing.T) {
	t.Setenv("PATH", "")
	got := InstallPATH()
	if got == "" {
		t.Fatal("InstallPATH returned empty; a plist with no PATH is the bug this exists to prevent")
	}
	if !strings.Contains(got, "/usr/bin") {
		t.Errorf("fallback PATH = %q, want the system directories", got)
	}
}

func TestAgentPlistKeepsAliveOnlyOnCrash(t *testing.T) {
	got := AgentPlist("dev.example.w", "/tmp/w", "/usr/bin", "/work")
	if !strings.Contains(got, "<key>SuccessfulExit</key>") {
		t.Error("KeepAlive is unconditional, so Quit exits 0 and launchd restarts the app immediately")
	}
	if strings.Contains(got, "<key>KeepAlive</key>\n\t<true/>") {
		t.Error("KeepAlive is still a bare <true/>")
	}
}
