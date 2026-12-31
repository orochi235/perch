package swiftappkit

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeLaunchctl stands in for launchctl, which cannot be made to fail or stall
// on request. The files in $PERCH_FAKE are launchd's state, <label>.loaded and
// <label>.disabled, and the faults a probe asks for.
const fakeLaunchctl = `#!/bin/sh
cd "$PERCH_FAKE" || exit 99
echo "$*" >> log
label=${2##*/}
case $1 in
print-disabled)
	[ -e fail-lookup ] && exit 1
	for f in *.disabled; do [ -e "$f" ] && echo "		\"${f%.disabled}\" => disabled"; done
	mv stall-lookup stalled 2>/dev/null && sleep 1
	[ -e slow-lookup ] && sleep 0.6
	exit 0 ;;
print)
	[ -e slow-print ] && sleep 0.5
	[ -e hung-print ] && exec sleep 5
	[ -e hung-second-print ] && { [ -e printed ] && exec sleep 5; touch printed; }
	[ -e fail-print ] && { echo "print refused" >&2; exit 1; }
	[ -e "$label.loaded" ] || exit 113
	mv stall-print stalled 2>/dev/null && sleep 1
	printf '\tstate = running\n\tpid = 42\n' ;;
enable) rm -f "$label.disabled" ;;
disable)
	[ -e fail-disable ] && { echo "disable refused" >&2; exit 5; }
	touch "$label.disabled" ;;
bootstrap)
	label=$(basename "$3" .plist)
	[ -e "$label.slow" ] && { sleep 1; echo "slow to start" >&2; }
	[ -e "$label.disabled" ] && { echo "Bootstrap failed: 5: Input/output error" >&2; exit 5; }
	touch "$label.loaded" ;;
bootout)
	[ -e "$label.loaded" ] || { echo "Boot-out failed: 3: No such process" >&2; exit 3; }
	[ -e fail-bootout ] && { echo "bootout refused" >&2; exit 5; }
	[ -e slow-release ] && { (sleep 1; rm -f "$label.loaded") >/dev/null 2>&1 & exit 0; }
	[ -e held ] || rm -f "$label.loaded" ;;
esac
`

// fakeProbe is what each of the agentCases runs after, as a case of one switch.
const fakeProbe = `
import AppKit

let state = ProcessInfo.processInfo.environment["PERCH_FAKE"]! + "/"
func on(_ files: String...) { files.forEach { _ = FileManager.default.createFile(atPath: state + $0, contents: nil) } }
func has(_ file: String) -> Bool { FileManager.default.fileExists(atPath: state + file) }
func reset() { try! FileManager.default.contentsOfDirectory(atPath: state).forEach { try! FileManager.default.removeItem(atPath: state + $0) } }
func log() -> [String] { ((try? String(contentsOfFile: state + "log", encoding: .utf8)) ?? "").split(separator: "\n").map(String.init) }

let agents = Launchd.expand("~/Library/LaunchAgents")
/// Takes the lock an install takes, on a descriptor of its own, or -1 while
/// something else has it.
func lockAgents() -> Int32 {
    let dir = open(agents, O_RDONLY | O_CLOEXEC)
    if flock(dir, LOCK_EX | LOCK_NB) == 0 { return dir }
    close(dir)
    return -1
}

var alerts: [String] = []
Act.alert = { _, detail in alerts.append(detail) }

var finished: [String] = []
func begin(_ label: String, _ verb: LaunchAgentVerb) {
    Act.agent(label: label, plist: "/" + label + ".plist", verb: verb) { ok in finished.append("\(label).\(verb)=\(ok)") }
}
/// Waits for n actions, then says how each finished, in the order they did.
func settle(_ n: Int) -> String {
    let until = Date().addingTimeInterval(40)
    while finished.count < n && Date() < until { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
    defer { finished = [] }
    return finished.joined(separator: ",")
}

switch CommandLine.arguments[1] {
`

// agentCases are what an agent action and the launchagent watch do when launchd
// is slow, busy or refusing.
var agentCases = []struct{ name, probe, want string }{
	// A launchd too busy to answer has not said a job loads at login: the menu
	// would check Start at Login on a job that is off, and Start would change
	// the setting on a guess.
	{"a failed login lookup is not an answer", `
func enabled(_ label: String) -> Bool { Watcher.launchAgent(label: label, plist: "").enabled }
on("off.disabled")
print("off=\(enabled("off")) on=\(enabled("on"))")
on("fail-lookup")
print("busy off=\(enabled("off")) on=\(enabled("on")) never=\(enabled("never"))")
begin("off", .start)
print("start \(settle(1)) touched=\(log().contains { $0.hasPrefix("enable") || $0.hasPrefix("disable") })")
`, `off=false on=true
busy off=false on=true never=true
start off.start=false touched=false`},
	// Start enables a disabled job to bootstrap it. If the setting cannot be
	// put back, the job will load at login, and only this says so.
	{"a login setting not restored", `
on("a.disabled", "fail-disable")
begin("a", .start)
print(settle(1), "loaded=\(has("a.loaded")) alerts=\(alerts.count)")
print("says=\(alerts.first?.contains("at login") == true && alerts.first?.contains("disable refused") == true)")
`, `a.start=false loaded=true alerts=1
says=true`},
	// Start enables a disabled job for as long as launchd takes to bootstrap it.
	// A poll in between says off, as it was and will be, and so does one that
	// read the setting then and lands after it was put back.
	{"a poll during Start", `
func enabled() -> Bool { Watcher.launchAgent(label: "a", plist: "").enabled }
on("a.disabled", "a.slow")
print("before=\(enabled())")
begin("a", .start)
while has("a.disabled") { usleep(10_000) }
print("during=\(enabled())")
print(settle(1), "after=\(enabled())")
reset()
on("a.disabled", "a.slow")
begin("a", .start)
while has("a.disabled") { usleep(10_000) }
Thread.sleep(forTimeInterval: 0.7)
on("slow-lookup")
let late = Launchd.lookUpDisabled("a", endsWithApp: true)
print(settle(1), "overlapping=\(late.map(String.init) ?? "discarded")")
reset()
on("a.disabled", "fail-disable")
begin("a", .start)
print(settle(1), "left on=\(enabled())")
`, `before=false
during=false
a.start=true after=false
a.start=true overlapping=discarded
a.start=false left on=true`},
	// A stop launchctl refused is why Restart failed, not a slow release. One
	// refused because the job was already stopped is no failure.
	{"a stop that failed", `
on("a.loaded", "fail-bootout")
begin("a", .restart)
print(settle(1), alerts)
reset()
begin("a", .restart)
print(settle(1), "loaded=\(has("a.loaded"))")
`, `a.restart=false ["bootout refused\n"]
a.restart=true loaded=true`},
	// Two watches can name one job, for two places its plist may be. The one that
	// asked first may hear last, and what launchd said since is what stands.
	{"two watches on one label", `
func poll() -> LaunchAgentOutcome { Watcher.launchAgent(label: "a", plist: "") }
func overlap(_ stall: String, change: String, then fail: String) -> LaunchAgentOutcome {
    on(stall)
    let group = DispatchGroup()
    DispatchQueue.global().async(group: group) { _ = poll() }
    while !has("stalled") { usleep(5_000) }
    try! FileManager.default.removeItem(atPath: state + change)
    DispatchQueue.global().async(group: group) { _ = poll() }
    group.wait()
    on(fail)
    defer { reset() }
    return poll()
}
on("a.loaded")
print("loaded=\(overlap("stall-print", change: "a.loaded", then: "fail-print").loaded)")
on("a.disabled")
print("enabled=\(overlap("stall-lookup", change: "a.disabled", then: "fail-lookup").enabled)")
`, `loaded=false
enabled=true`},
	// Only launchd saying it has no such label lets Restart bootstrap: any other
	// failed look may be about a job still holding it.
	{"a look that failed is not a job gone", `
func look() -> String { let o = Watcher.launchAgent(label: "a", plist: ""); return "\(o.loaded) \(o.running) \(o.pid)" }
on("a.loaded")
print(look())
on("fail-print")
print(look())
begin("a", .restart)
print(settle(1), "says=\(alerts.first?.contains("print refused") == true) bootstrapped=\(log().contains { $0.hasPrefix("bootstrap") })")
reset()
print(look())
`, `true true 42
true true 42
a.restart=false says=true bootstrapped=false
false false 0`},
	// The wait for launchd to let go is two seconds, whatever each look costs.
	{"a slow launchd", `
on("a.loaded", "held", "slow-print")
let started = Date()
begin("a", .restart)
print(settle(1), "prompt=\(Date().timeIntervalSince(started) < 6) says=\(alerts.first ?? "")")
for hang in ["hung-print", "hung-second-print"] {
    reset()
    alerts = []
    on("a.loaded", "held", hang)
    let started = Date()
    begin("a", .restart)
    print(settle(1), "prompt=\(Date().timeIntervalSince(started) < 4) bootstrapped=\(log().contains { $0.hasPrefix("bootstrap") }) says=\(alerts.first ?? "")")
}
`, `a.restart=false prompt=true says=launchd was not seen to let go of a within two seconds, so it was not bootstrapped again.
a.restart=false prompt=true bootstrapped=false says=launchd was not seen to let go of a within two seconds, so it was not bootstrapped again.
a.restart=false prompt=true bootstrapped=false says=launchd was not seen to let go of a within two seconds, so it was not bootstrapped again.`},
	// Start's enabling is a loan, paid back even when the app quits before the
	// bootstrap is done.
	{"an app that quits during Start", `
on("a.disabled", "a.slow")
begin("a", .start)
while has("a.disabled") { usleep(10_000) }
exit(0)
`, ``},
	{"a quit during Start", `
let app = Watcher.run([CommandLine.arguments[0], "an app that quits during Start"])
print("quit=\(app.ok) disabled=\(has("a.disabled")) locked=\(lockAgents() < 0)")
for _ in 0..<500 where !has("a.disabled") { usleep(10_000) }
print("then loaded=\(has("a.loaded")) disabled=\(has("a.disabled"))")
var freed = false
for _ in 0..<500 where !freed { freed = lockAgents() >= 0; usleep(10_000) }
print("freed=\(freed)")
`, `quit=true disabled=false locked=true
then loaded=true disabled=true
freed=true`},
	// An install takes the agent down and up again with the lock held, and what a
	// menu does in between would undo part of it. With no directory to lock, as
	// before anything is installed, there is no install either.
	{"an install under way", `
on("a.disabled")
let install = lockAgents()
begin("a", .start)
Thread.sleep(forTimeInterval: 0.5)
print("during=\(log().count)")
close(install)
print(settle(1), "loaded=\(has("a.loaded")) disabled=\(has("a.disabled"))")
try! FileManager.default.removeItem(atPath: agents)
begin("a", .stop)
print(settle(1))
`, `during=0
a.start=true loaded=true disabled=true
a.stop=true`},
	// A quit stops a poll's lookup and leaves an action's, which would take one cut
	// short for launchd not answering.
	{"a lookup as the app ends", `
Watcher.stopWithApp()
on("a.loaded", "a.disabled", "slow-print", "slow-lookup")
var answers: [String: String] = [:]
let group = DispatchGroup(), lock = NSLock()
for ends in [true, false] {
    let who = ends ? "poll" : "action"
    func ask(_ what: String, _ body: @escaping () -> String) {
        DispatchQueue.global().async(group: group) {
            let answer = body()
            lock.lock()
            answers[who + " " + what] = answer
            lock.unlock()
        }
    }
    ask("print") { if case .loaded = Launchd.lookUp("a", timeout: 10, endsWithApp: ends) { return "loaded" } else { return "stopped" } }
    ask("disabled") { Launchd.lookUpDisabled("a", endsWithApp: ends).map(String.init) ?? "stopped" }
}
while log().count < 4 { usleep(5_000) }
NotificationCenter.default.post(name: NSApplication.willTerminateNotification, object: nil)
group.wait()
print(answers.sorted { $0.key < $1.key }.map { "\($0.key)=\($0.value)" }.joined(separator: " "))
`, `action disabled=true action print=loaded poll disabled=stopped poll print=stopped`},
	// A job somebody asked to restart is not left stopped by a quit in between.
	{"an app that quits during Restart", `
begin("a", .restart)
while !log().contains(where: { $0.hasPrefix("print ") }) { usleep(10_000) }
exit(0)
`, ``},
	{"a quit during Restart", `
for off in [false, true] {
    reset()
    on("a.loaded", "slow-release")
    if off { on("a.disabled") }
    let app = Watcher.run([CommandLine.arguments[0], "an app that quits during Restart"])
    func done() -> Bool { log().last?.hasPrefix(off ? "disable " : "bootstrap ") == true && has("a.loaded") && has("a.disabled") == off }
    print("quit=\(app.ok) done=\(done()) locked=\(lockAgents() < 0)")
    for _ in 0..<1000 where !done() { usleep(10_000) }
    print("then done=\(done())")
}
`, `quit=true done=false locked=true
then done=true
quit=true done=false locked=true
then done=true`},
	// A choice made while Start is still running outlasts Start putting the old
	// setting back, and a slow job does not hold up another.
	{"overlapping actions", `
on("a.disabled", "a.slow")
begin("a", .start)
Thread.sleep(forTimeInterval: 0.3)
begin("a", .enable)
begin("b", .start)
print(settle(3))
print("a loaded=\(has("a.loaded")) disabled=\(has("a.disabled"))")
`, `b.start=true,a.start=true,a.enable=true
a loaded=true disabled=false`},
}

func TestAgentActionsWhenLaunchdMisbehaves(t *testing.T) {
	var source strings.Builder
	source.WriteString(fakeProbe)
	for _, c := range agentCases {
		fmt.Fprintf(&source, "case %q:%s", c.name, c.probe)
	}
	source.WriteString("default: fatalError()\n}\n")
	bin := buildProbe(t, source.String())
	path := t.TempDir()
	if err := os.WriteFile(filepath.Join(path, "launchctl"), []byte(fakeLaunchctl), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range agentCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, c.name)
			home := t.TempDir()
			if err := os.MkdirAll(filepath.Join(home, "Library", "LaunchAgents"), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd.Env = append(os.Environ(), "PERCH_FAKE="+t.TempDir(), "CFFIXED_USER_HOME="+home, "PATH="+path+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("probe: %v\n%s", err, out)
			}
			if got := strings.TrimSpace(string(out)); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
