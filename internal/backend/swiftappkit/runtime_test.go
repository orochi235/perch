package swiftappkit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runtimeProbe drives Runtime.swift from a command line. The golden and
// typecheck tests both stay green while the runtime hangs or traps, which is
// what this covers: a wedged poll freezes the menu at the last good results,
// and a trap takes the whole status item down.
const runtimeProbe = `
import Foundation

// A child that fills the stderr pipe before it finishes writing stdout.
let noisy = Watcher.run(["sh", "-c", "head -c 300000 /dev/zero | tr '\\0' 'x' >&2; echo done"])
print("noisy ok=\(noisy.ok) out=\(noisy.out.trimmingCharacters(in: .whitespacesAndNewlines)) err=\(noisy.err.count)")

// A watch's output comes through pipes and an action's through files, and both have
// to take one stream filling before the other, and stop at the cap.
let noisyWatch = Watcher.run(["sh", "-c", "head -c 300000 /dev/zero | tr '\\0' 'x' >&2; echo done"], endsWithApp: true)
print("noisy watch ok=\(noisyWatch.ok) out=\(noisyWatch.out.trimmingCharacters(in: .whitespacesAndNewlines)) err=\(noisyWatch.err.count)")
let floodWatch = Watcher.run(["sh", "-c", "head -c 5000000 /dev/zero | tr '\\0' 'x'"], endsWithApp: true)
print("flood watch ok=\(floodWatch.ok) out=\(floodWatch.out.count) said=\(floodWatch.err.contains("stdout cut at"))")

let failed = Watcher.run(["sh", "-c", "echo oops >&2; exit 3"])
print("failed ok=\(failed.ok) code=\(failed.code) err=\(failed.err.trimmingCharacters(in: .whitespacesAndNewlines))")

// An argument ends at its first NUL, so the command would get only "a".
let cut = Watcher.run(["echo", "a\0b"])
print("nul ok=\(cut.ok) out=\(cut.out) said=\(cut.err.contains("NUL"))")

// cmd/perch's repairUTF8 has to give the same for each of these.
for bytes in ["E9E8", "E28241", "F09F9841", "EDA080", "C0AF", "F5", "80", "41E282", "F0808041", "F4908080", "E08041", "E2E282AC"] {
    let octal = stride(from: 0, to: bytes.count, by: 2).map { i in
        "\\" + String(UInt8(bytes.dropFirst(i).prefix(2), radix: 16)!, radix: 8)
    }.joined()
    print("repaired \(bytes) \(Watcher.run(["printf", octal]).out.unicodeScalars.map { String($0.value, radix: 16) }.joined(separator: " "))")
}

// What the command is named says nothing of how it runs, only that a string
// with a = ahead of it sets a variable, unless it is a path.
let dashed = Watcher.run(["-i"])
print("dashed code=\(dashed.code) err=\(dashed.err.trimmingCharacters(in: .whitespacesAndNewlines))")
let missing = Watcher.run(["no-such-command"])
print("missing command code=\(missing.code) err=\(missing.err.trimmingCharacters(in: .whitespacesAndNewlines))")
let assigned = Watcher.run(["PERCH_PROBE=set", "sh", "-c", "echo $PERCH_PROBE"])
let within = Watcher.run(["/usr/bin/true/status"])
print("inside a file code=\(within.code) err=\(within.err.trimmingCharacters(in: .whitespacesAndNewlines))")
print("assigned ok=\(assigned.ok) out=\(assigned.out.trimmingCharacters(in: .whitespacesAndNewlines))")

// How many strings may do that is settled where they are written: a hole's text is
// the command, whatever is in it, and one with a = after it may come out as a path.
let typed = Watcher.run(["TZ=UTC", "echo", "ran"], settings: 0)
print("typed code=\(typed.code) err=\(typed.err.trimmingCharacters(in: .whitespacesAndNewlines))")
let behind = Watcher.run(["PERCH_PROBE=set", "a=b", "echo", "ran"], settings: 1)
print("behind a setting code=\(behind.code) err=\(behind.err.trimmingCharacters(in: .whitespacesAndNewlines))")
print("came out a setting \(Watcher.run(["PERCH_PROBE=C", "printenv", "PERCH_PROBE"], settings: 1).out.trimmingCharacters(in: .whitespacesAndNewlines))")
print("came out a path \(Watcher.run(["/no/such=C", "printenv"], settings: 1).code)")

let bin = NSTemporaryDirectory() + "perch-\(getpid())"
try! FileManager.default.createDirectory(atPath: bin, withIntermediateDirectories: true)
func tool(_ name: String, _ body: String, mode: Int = 0o755) {
    _ = FileManager.default.createFile(atPath: bin + "/" + name, contents: Data(body.utf8), attributes: [.posixPermissions: mode])
}
func said(_ argv: [String]) -> String {
    let o = Watcher.run(argv)
    return "\(o.code) \(o.out)\(o.err)".replacingOccurrences(of: bin, with: "BIN").trimmingCharacters(in: .whitespacesAndNewlines)
}
tool("build=local", "#!/bin/sh\necho built $1 $PERCH_PROBE\n")
tool("-status", "echo no shebang $1\n")
tool("locked", "#!/bin/sh\n", mode: 0o644)
print("path with = \(said([bin + "/build=local", "a=b"]))")
print("after a variable \(said(["PERCH_PROBE=x=y", bin + "/build=local", "z"]))")
print("on its own PATH \(said(["PATH=/nowhere:" + bin, "-status", "now"]))")
print("not executable \(said([bin + "/locked"]))")
print("only variables ok=\(Watcher.run(["PERCH_PROBE=x"]).ok)")
print("no name \(said(["PERCH_PROBE=x", "=C", "echo", "ran"]))")
print("= in an argument \(said(["echo", "=C"]))")

// An accent right behind the = or a colon is one Character with it.
try! FileManager.default.createDirectory(atPath: bin + "/\u{301}dir", withIntermediateDirectories: true)
tool("\u{301}dir/accented", "#!/bin/sh\necho found\n")
print("accent first \(said(["LABEL=\u{301}a", "printenv", "LABEL"]).unicodeScalars.map { String($0.value, radix: 16) })")
let home = FileManager.default.currentDirectoryPath
FileManager.default.changeCurrentDirectoryPath(bin)
print("accent in PATH \(said(["PATH=/nowhere:\u{301}dir", "accented"]))")
try! FileManager.default.createDirectory(atPath: bin + "/-tools", withIntermediateDirectories: true)
tool("-tools/status", "echo ran $1\n")
print("dashed path \(said(["-tools/status", "now"]))")
FileManager.default.changeCurrentDirectoryPath(home)
print("two spellings \(said(["\u{e9}=1", "e\u{301}=2", "sh", "-c", "env | LC_ALL=C grep -c '^[^A-Z_a-df-z]*=[12]$'"]))")
try! FileManager.default.removeItem(atPath: bin)

let empty = Watcher.run([])
print("empty ok=\(empty.ok) code=\(empty.code)")

func timed(_ body: () -> RunOutcome) -> (RunOutcome, Double) {
    let t = Date()
    let o = body()
    return (o, Date().timeIntervalSince(t))
}

let (hung, hungFor) = timed { Watcher.run(["sleep", "30"], timeout: 0.5) }
print("hung ok=\(hung.ok) code=\(hung.code) prompt=\(hungFor < 5) said=\(hung.err.contains("stopped after 0.5s"))")

// One that ends by itself just past its timeout was still too slow.
print("late codes=\(Set((0..<5).map { _ in Watcher.run(["sleep", "0.03"], timeout: 0.005).code }))")

// The app is held up past the timeout, by a helper that outlives the command. What
// decides is when the command ended, not when the app got to look.
for (name, ends) in [("in time", 0.2), ("too late", 1.2)] {
    let seen = Watcher.run(["sh", "-c", "(kill -STOP $PPID; sleep 1.8; kill -CONT $PPID) >/dev/null 2>&1 & sleep $0", "\(ends)"], timeout: 0.8)
    print("looked late, ended \(name): \(seen.code) \(seen.err.contains("its timeout"))")
}

// Ignoring SIGTERM, which the shell's sleep inherits, leaves SIGKILL to end it.
let (stubborn, stubbornFor) = timed { Watcher.run(["sh", "-c", "trap '' TERM; sleep 30"], timeout: 0.5) }
print("stubborn code=\(stubborn.code) prompt=\(stubbornFor < 8)")

// The sleep outlives sh and holds both pipes; the watch must not wait for it.
let (orphan, orphanFor) = timed { Watcher.run(["sh", "-c", "sleep 30 & echo $!"], endsWithApp: true) }
let stray = pid_t(orphan.out.trimmingCharacters(in: .whitespacesAndNewlines)) ?? 0
print("orphan ok=\(orphan.ok) left=\(stray > 0 && kill(stray, 0) == 0) prompt=\(orphanFor < 5)")
if stray > 0 { kill(stray, SIGKILL) }

// A timeout stops the whole group, not only the process it spawned.
let tree = Watcher.run(["sh", "-c", "sleep 31 & echo $!; wait"], timeout: 0.5)
let child = pid_t(tree.out.trimmingCharacters(in: .whitespacesAndNewlines)) ?? 0
usleep(200_000)
print("tree code=\(tree.code) child gone=\(child > 0 && kill(child, 0) != 0)")

// The child exits on SIGTERM but its own child ignores it, so the group still
// needs the SIGKILL after the child is gone.
let survivor = Watcher.run(["sh", "-c", "trap 'exit 0' TERM; (trap '' TERM; exec sleep 32) & echo $!; wait"], timeout: 1)
let kept = pid_t(survivor.out.trimmingCharacters(in: .whitespacesAndNewlines)) ?? 0
usleep(200_000)
print("survivor code=\(survivor.code) gone=\(kept > 0 && kill(kept, 0) != 0)")
if kept > 0 { kill(kept, SIGKILL) }

// A descendant that leaves for a session of its own is out of the group's reach.
// One takes SIGTERM and the other ignores it.
for (name, body) in [("polite", "exec sleep 33"), ("rude", "trap '' TERM; exec sleep 34")] {
    let left = Watcher.run(["/usr/bin/perl", "-MPOSIX", "-e", "$|=1; if (my $p = fork) { print $p; waitpid $p, 0 } else { POSIX::setsid(); exec 'sh', '-c', $ARGV[0] }", body], timeout: 1)
    let away = pid_t(left.out) ?? 0
    usleep(200_000)
    print("\(name) session code=\(left.code) gone=\(away > 0 && kill(away, 0) != 0)")
    if away > 0 { kill(away, SIGKILL) }
}

// This one leaves the group only once it is told to stop, and hangs there, while
// its parent waits for it.
let fleeing = "$|=1; if (my $p = fork) { $SIG{TERM} = 'IGNORE'; print $p; waitpid $p, 0 }"
    + " else { $SIG{TERM} = sub { $SIG{TERM} = 'IGNORE'; setpgrp(0, 0); sleep 35 }; sleep 35 }"
let fled = Watcher.run(["/usr/bin/perl", "-e", fleeing], timeout: 1)
let worker = pid_t(fled.out) ?? 0
usleep(200_000)
print("fled code=\(fled.code) gone=\(worker > 0 && kill(worker, 0) != 0)")
if worker > 0 { kill(worker, SIGKILL) }

// A worker whose own parent has exited is known by the group it is still in. One
// leaves that group as it is told to stop, and hangs. The other has a child that
// left it before.
let hangs = "$SIG{TERM} = sub { $SIG{TERM} = 'IGNORE'; setpgrp(0, 0); sleep 36 }; print $$; sleep 36"
let hides = "if (my $p = fork) { waitpid $p, 0 } else { setpgrp(0, 0); print $$; exec 'sleep', '37' }"
for (name, body) in [("moved", hangs), ("hidden", hides)] {
    let orphaned = "$|=1; if (my $p = fork) { waitpid $p, 0; sleep 38 } elsif (fork) { exit } else { \(body) }"
    let left = Watcher.run(["/usr/bin/perl", "-e", orphaned], timeout: 1)
    let away = pid_t(left.out) ?? 0
    usleep(200_000)
    print("\(name) orphan code=\(left.code) gone=\(away > 0 && kill(away, 0) != 0)")
    if away > 0 { kill(away, SIGKILL) }
}

let ordered = ["2", "2.5", "\"b\"", "true"].map { JSONValue.parse($0) }
print("order=\(ordered[0].order(ordered[1]) ?? 9)|\(ordered[1].order(ordered[0]) ?? 9)|\(ordered[2].order(ordered[2]) ?? 9)|\(ordered[0].order(ordered[2]) ?? 9)|\(ordered[3].order(ordered[3]) ?? 9)")
let keyed = JSONValue.parse("{\"k\": [10, 20]}")
print("dynamic=\(keyed[JSONValue("k")][JSONValue(1)].asInt)|\(keyed[JSONValue("k")][JSONValue(1.0)].asInt)|\(keyed[JSONValue(true)] != .null)")
print("past end=\([String]().at(0))|\([1, 2].at(-1))|\([[3]].at(5).count)|\([1, 2].at(1))")

let flood = Watcher.run(["sh", "-c", "head -c 5000000 /dev/zero | tr '\\0' 'x'"])
print("flood ok=\(flood.ok) out=\(flood.out.count) said=\(flood.err.contains("stdout cut at"))")

let drowned = Watcher.run(["sh", "-c", "head -c 5000000 /dev/zero | tr '\\0' 'x'; sleep 30"], timeout: 2)
print("drowned notes=\(drowned.err.split(separator: "\n").map { $0.contains("cut at") ? "cut" : $0.contains("timeout") ? "timeout" : "?" })")

// Whatever a watch prints reaches these, so neither may trap.
print("huge int=\(JSONValue.parse("1e30").asInt)")
print("huge string=\(JSONValue.parse("{\"v\": 1e30}")["v"].asString)")
print("round string=\(JSONValue.parse("[2.0]")[0].asString)|\(JSONValue(2.0).asString)|\(JSONValue(2.5).asString)")
print("missing=\(JSONValue.parse("{}")["nope"].asString)|\(JSONValue.parse("{}")["nope"] != .null)")
print("garbage=\(JSONValue.parse("not json") != .null)")
print("outofrange=\(JSONValue.parse("[1]")[7] != .null)")

let spelled = JSONValue.parse("{\"at\":null,\"n\":1}")
print("has=\(spelled.has("at"))|\(spelled.has("n"))|\(spelled.has("nope"))|\(JSONValue.parse("[1]").has("at"))")
let accent = JSONValue.parse("{\"e\\u0301\":1}")
print("key spelling=\(["e\u{301}", "\u{e9}"].map { "\(accent.has($0)) \(accent[$0].asInt)" }) equal=\(accent == JSONValue.parse("{\"\\u00e9\":1}"))|\(accent == accent)")
let composed = JSONValue("caf\u{e9}"), combining = JSONValue("cafe\u{301}")
print("text spelling=\(composed == combining)|\(composed.order(combining) ?? 9)|\(combining.order(composed) ?? 9)|\(JSONValue.parse("[\"caf\\u00e9\"]").contains(combining))")
print("text order=\("\u{ffff}".order("\u{10000}"))|\("a".order("ab"))|\("b".order("ab"))")
print("exists=\(Watcher.exists("~"))|\(Watcher.exists("/no/such/path"))")

// Every lowered expression bottoms out in one of these, so a coercion that is
// wrong shows as a widget quietly displaying the wrong thing. asInt rounds
// rather than truncating: 2.5 is 3.
let vals = ["null", "true", "false", "0", "7", "0.0", "2.5", "\"\"", "\"x\"", "[]", "[1]", "{}", "{\"a\":1}"]
for v in vals {
    let j = JSONValue.parse(v)
    print("\(v) bool=\(j.asBool) int=\(j.asInt) double=\(j.asDouble) string=\(j.asString) size=\(j.size) array=\(j.asArray.count)")
}
print("contains=\(JSONValue.parse("[1,2]").contains(JSONValue(2)))|\(JSONValue.parse("[1,2]").contains(JSONValue(3)))|\(JSONValue.parse("{}").contains(JSONValue(1)))")

print("code points=\(JSONValue("Cafe\u{301}").size)")
let crlf = "a\r\nb", accented = "Cafe\u{301}"
print("includes=\(crlf.includes("\n"))|\(accented.includes("Cafe"))|\(accented.includes(""))|\(accented.includes("x"))")
print("begins=\(crlf.begins("a\r"))|\(accented.begins("Cafe"))|\(accented.begins(""))|\(accented.begins("a"))")
let load = JSONValue.parse("2.6")
// An untyped value beside a declared number: 2 and 2.0 answer alike, whichever
// side they are on.
for v in ["true", "0", "2", "2.6", "1e30", "\"2.6\"", "null", "[2]"] {
    let read = JSONValue.parse(v).or(.int(0))
    let answers = [JSONValue(2), JSONValue(2.0)].map { n in
        "\(read == n) \(n == read) \(read.order(n) ?? 9) \(n.order(read) ?? 9)"
    }
    print("\(v) against 2=\(answers[0]) alike=\(answers[0] == answers[1])")
}
print("exact=\(JSONValue.parse("9007199254740993").order(JSONValue(9007199254740992)) ?? 9)")
print("null as zero=\(JSONValue.null.or(.int(0)) == JSONValue(0.0))|\(JSONValue.null.or(.string("")) == JSONValue(""))|\(JSONValue.null.or(.bool(false)) == JSONValue(false))")
print("kinds=\(JSONValue(true).or(.string("")) == JSONValue("true"))|\(JSONValue(1).or(.bool(false)) == JSONValue(true))|\(JSONValue(true).order(JSONValue("a")) ?? 9)")
print("equal=\(JSONValue.parse("[2]").contains(JSONValue(2.0)))|\(load == JSONValue(3))|\(JSONValue("2") == JSONValue(2))")
let tags = ["a", "b"]
print("untyped index=\(tags.at(JSONValue(1)))|\(tags.at(JSONValue(0.6)))|\(tags.at(JSONValue.null))")
let held = JSONValue.parse("[{\"id\":\"a\"},[1],\"a\"]")
print("contains whole=\(held.contains(held[0]))|\(held.contains(held[1]))|\(held.contains(held[2]))")

// An action item carries its own closure; a menu built from one that never
// fires opens and does nothing.
var fired = 0
let item = ActionItem(title: "Go") { fired += 1 }
_ = item.target?.perform(item.action)
print("item title=\(item.title) fired=\(fired)")

// run dispatches and repolls, so acting on the menu visibly changes it.
var repolled = false
Act.run(["echo", "hi"]) { _ in repolled = true }
let until = Date().addingTimeInterval(20)
while !repolled && Date() < until {
    RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
}
print("run repolled=\(repolled)")

// Every action completes exactly once with whether it worked, which is what
// lets a failed quit-button action cancel the quit.
var alerted: [String] = []
Act.alert = { command, _ in alerted.append(command) }
func outcome(_ action: MenuAction) -> String {
    var results: [Bool] = []
    Act.perform(action) { results.append($0) }
    let until = Date().addingTimeInterval(10)
    while results.isEmpty && Date() < until {
        RunLoop.main.run(until: Date().addingTimeInterval(0.05))
    }
    RunLoop.main.run(until: Date().addingTimeInterval(0.1))
    return results.map(String.init).joined(separator: ",")
}
print("done run=\(outcome(.run(["true"]))) fail=\(outcome(.run(["false"]))) open=\(outcome(.open("/no/such/perch/path"))) nowhere=\(outcome(.open(""))) badurl=\(outcome(.post(url: "", body: "{}"))) alerts=\(alerted.count)")
Act.alert = { _, detail in print("alert \(detail.trimmingCharacters(in: .whitespacesAndNewlines))") }
_ = outcome(.run(["sh", "-c", "echo out; echo why >&2; exit 4"]))
`

func TestRuntimeBehavior(t *testing.T) {
	bin := buildProbe(t, runtimeProbe)

	// A deadlocked drain shows up as a test that never returns, so bound it.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin).CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the runtime did not finish; a poll that never returns freezes the menu\n%s", out)
	}
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}

	want := []string{
		"noisy ok=true out=done err=300000",
		"noisy watch ok=true out=done err=300000",
		"flood watch ok=true out=4194304 said=true",
		"failed ok=false code=3 err=oops",
		"nul ok=false out= said=true",
		"repaired E9E8 fffd fffd",
		"repaired E28241 fffd 41",
		"repaired F09F9841 fffd 41",
		"repaired EDA080 fffd fffd fffd",
		"repaired C0AF fffd fffd",
		"repaired F5 fffd",
		"repaired 80 fffd",
		"repaired 41E282 41 fffd",
		"repaired F0808041 fffd fffd fffd 41",
		"repaired F4908080 fffd fffd fffd fffd",
		"repaired E08041 fffd fffd 41",
		"repaired E2E282AC fffd 20ac",
		"dashed code=127 err=perch: -i: No such file or directory",
		"missing command code=127 err=perch: no-such-command: No such file or directory",
		"inside a file code=126 err=perch: /usr/bin/true/status: Not a directory",
		"assigned ok=true out=set",
		"typed code=127 err=perch: TZ=UTC: No such file or directory",
		"behind a setting code=127 err=perch: a=b: No such file or directory",
		"came out a setting C",
		"came out a path 127",
		"path with = 0 built a=b",
		"after a variable 0 built z x=y",
		"on its own PATH 0 no shebang now",
		"not executable 126 perch: BIN/locked: Permission denied",
		"only variables ok=false",
		"no name -1 perch: =C names no variable ahead of its =",
		"= in an argument 0 =C",
		`accent first ["30", "20", "301", "61"]`,
		"accent in PATH 0 found",
		"dashed path 0 ran now",
		"two spellings 0 2",
		"empty ok=false code=-1",
		"hung ok=false code=-1 prompt=true said=true",
		"late codes=[-1]",
		"looked late, ended in time: 0 false",
		"looked late, ended too late: -1 true",
		"stubborn code=-1 prompt=true",
		"orphan ok=true left=true prompt=true",
		"tree code=-1 child gone=true",
		"survivor code=-1 gone=true",
		"polite session code=-1 gone=true",
		"rude session code=-1 gone=true",
		"fled code=-1 gone=true",
		"moved orphan code=-1 gone=true",
		"hidden orphan code=-1 gone=true",
		"order=-1|1|0|9|9",
		"dynamic=20|20|false",
		"past end=|0|0|2",
		"flood ok=true out=4194304 said=true",
		`drowned notes=["cut", "timeout"]`,
		"huge int=0",
		"huge string=1e+30",
		"round string=2|2|2.5",
		"missing=|false",
		"garbage=false",
		"outofrange=false",
		"has=true|true|false|false",
		`key spelling=["true 1", "false 0"] equal=false|true`,
		"text spelling=false|1|-1|false",
		"text order=-1|-1|1",
		"exists=true|false",
		"null bool=false int=0 double=0.0 string= size=0 array=0",
		"true bool=true int=1 double=1.0 string=true size=0 array=0",
		"false bool=false int=0 double=0.0 string=false size=0 array=0",
		"0 bool=false int=0 double=0.0 string=0 size=0 array=0",
		"7 bool=true int=7 double=7.0 string=7 size=0 array=0",
		"0.0 bool=false int=0 double=0.0 string=0 size=0 array=0",
		"2.5 bool=true int=3 double=2.5 string=2.5 size=0 array=0",
		`"" bool=false int=0 double=0.0 string= size=0 array=0`,
		`"x" bool=true int=0 double=0.0 string=x size=1 array=0`,
		"[] bool=false int=0 double=0.0 string= size=0 array=0",
		"[1] bool=true int=0 double=0.0 string= size=1 array=1",
		"{} bool=false int=0 double=0.0 string= size=0 array=0",
		`{"a":1} bool=true int=0 double=0.0 string= size=1 array=0`,
		"contains=true|false|false",
		"code points=5",
		"includes=true|true|true|false",
		"begins=true|true|true|false",
		"true against 2=false false 9 9 alike=true",
		"0 against 2=false false -1 1 alike=true",
		"2 against 2=true true 0 0 alike=true",
		"2.6 against 2=false false 1 -1 alike=true",
		"1e30 against 2=false false 1 -1 alike=true",
		`"2.6" against 2=false false 9 9 alike=true`,
		"null against 2=false false -1 1 alike=true",
		"[2] against 2=false false 9 9 alike=true",
		"exact=1",
		"null as zero=true|true|true",
		"kinds=false|false|9",
		"equal=true|false|false",
		"untyped index=b||",
		"contains whole=false|false|true",
		"item title=Go fired=1",
		"run repolled=true",
		"done run=true fail=false open=false nowhere=false badurl=false alerts=4",
		"alert why",
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(want), out)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i+1, got[i], want[i])
		}
	}
}

// tidyProbe drives the separator pass. A menu is rebuilt from the last poll
// every time it opens, so which items are missing — and therefore which
// dividers have nothing beside them — is not knowable where they are written.
const tidyProbe = `
import Foundation

func show(_ nodes: [MenuNode]) -> String {
    nodes.map { node in
        switch node {
        case .separator: return "-"
        case .item(let t, _, let look, _): return t + (look.badges.isEmpty ? "" : "{" + look.badges.map(\.text).joined() + "}")
        case .toggle(let t, let on, _, _, _): return (on ? "✓" : "") + t
        case .submenu(let t, let items, let look, _):
            let mark = if case .symbol(let name)? = look.icon { "[" + name + "]" } else { "" }
            return t + mark + "(" + show(items) + ")"
        case .field(let t, _, _, _): return "[" + t + "]"
        }
    }.joined(separator: ",")
}

print("empty=\(show(tidy([])))")
print("allseps=\(show(tidy([.separator, .separator])))")
print("leading=\(show(tidy([.separator, .item("a", nil)])))")
print("trailing=\(show(tidy([.item("a", nil), .separator])))")
print("run=\(show(tidy([.item("a", nil), .separator, .separator, .separator, .item("b", nil)])))")
print("kept=\(show(tidy([.item("a", nil), .separator, .item("b", nil)])))")
print("nested=\(show(tidy([.submenu("s", [.separator, .item("x", nil), .separator], origin: .once(1)), .separator])))")
print("icon=\(show(tidy([.submenu("s", [.item("x", nil)], look: Look(icon: .symbol("gear")), origin: .once(1))])))")
print("emptied=\(show(tidy([.submenu("s", [.separator], origin: .once(1)), .item("b", nil)])))")
print("header=\(show(tidy([.submenu("h", [.item("x", nil)], look: Look(header: true), origin: .once(1)), .item("a", .quit, look: Look(header: true)), .submenu("s", [.item("y", nil)], origin: .once(2))])))")
print("badged=\(show(tidy([.submenu("s", [.separator], look: Look(badges: [MenuBadge(text: "x")]), origin: .once(1))])))")

let blank: [(String, Look)] = [
    ("", Look()), (" \n", Look()), ("", Look(icon: .symbol("no.such.symbol"))), ("", Look(badges: [MenuBadge(text: "", symbol: "no.such.symbol")])),
    ("", Look(icon: .symbol("gear"))), ("", Look(badges: [MenuBadge(text: "x")])), ("", Look(subtitle: "s")), ("", Look(subtitle: " ")),
]
print("acts=\(blank.map { tidy([.item($0, .quit, look: $1)]).count })")
print("toggles=\(blank.map { tidy([.toggle($0, on: true, .quit, look: $1)]).count })")
print("labels=\(blank.map { tidy([.item($0, nil, look: $1)]).count })")
print("dropped=\(show(tidy([.item("a", nil), .separator, .item("", .quit), .separator, .submenu("s", [.item("", .quit)], origin: .once(1))])))")
`

func TestSeparatorsWithNothingBesideThemAreDropped(t *testing.T) {
	bin := buildProbe(t, tidyProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := []string{
		"empty=",
		"allseps=",
		"leading=a",
		"trailing=a",
		"run=a,-,b",
		"kept=a,-,b",
		"nested=s(x)",
		"icon=s[gear](x)",
		"emptied=s,b",
		"header=h,a,s(y)",
		"badged=s{x}",
		"acts=[0, 0, 0, 0, 1, 1, 1, 0]",
		"toggles=[0, 0, 0, 0, 1, 1, 1, 0]",
		"labels=[1, 1, 1, 1, 1, 1, 1, 1]",
		"dropped=a,-,s",
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(want), out)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i+1, got[i], want[i])
		}
	}
}

// applicationShouldTerminate under a real logout cannot be tested without
// logging out, so this drives the discriminator it hangs on. Getting it wrong
// means either a helper that blocks someone's logout with a modal nobody is
// there to dismiss, or one that stops asking at all.
const quitReasonProbe = `
import AppKit

func withReason(_ code: OSType) -> NSAppleEventDescriptor {
    let event = NSAppleEventDescriptor.appleEvent(
        withEventClass: OSType(kCoreEventClass),
        eventID: OSType(kAEQuitApplication),
        targetDescriptor: nil,
        returnID: 0,
        transactionID: 0)
    event.setAttribute(NSAppleEventDescriptor(enumCode: code), forKeyword: AEKeyword(kAEQuitReason))
    return event
}

print("logout=\(Quit.isUserInitiated(withReason(OSType(kAELogOut))))")
print("shutdown=\(Quit.isUserInitiated(withReason(OSType(kAEShutDown))))")
print("restart=\(Quit.isUserInitiated(withReason(OSType(kAERestart))))")
print("quitall=\(Quit.isUserInitiated(withReason(OSType(kAEQuitAll))))")
print("noevent=\(Quit.isUserInitiated(nil))")

let bare = NSAppleEventDescriptor.appleEvent(
    withEventClass: OSType(kCoreEventClass),
    eventID: OSType(kAEQuitApplication),
    targetDescriptor: nil,
    returnID: 0,
    transactionID: 0)
print("noreason=\(Quit.isUserInitiated(bare))")
`

func TestQuitReasonSeparatesLogoutFromAQuit(t *testing.T) {
	bin := buildProbe(t, quitReasonProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := []string{
		"logout=false",
		"shutdown=false",
		"restart=false",
		"quitall=false",
		// NSApp.terminate from our own menus and from the Dock tile carries no
		// reason at all, so an absent one has to read as a deliberate quit.
		"noevent=true",
		"noreason=true",
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(want), out)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i+1, got[i], want[i])
		}
	}
}

// quitProbe answers the prompt and records when the reply comes. AppKit takes
// one only after applicationShouldTerminate has returned .terminateLater, and
// hangs the quit if none ever comes.
const quitProbe = `
import AppKit

_ = NSApplication.shared
var hooked = false
let prompt = QuitPrompt(message: "Quit?", detail: "", buttons: [
    QuitChoice(text: "Hook", action: .swift { hooked = true }),
    QuitChoice(text: "Fails", action: .run(["false"])),
    QuitChoice(text: "Quit", action: nil),
])
Act.alert = { _, _ in }

func answer(_ button: Int) -> String {
    Quit.ask = { _ in NSApplication.ModalResponse(rawValue: NSApplication.ModalResponse.alertFirstButtonReturn.rawValue + button) }
    var replies: [Bool] = []
    let decided = Quit.should(prompt, event: nil) { replies.append($0) }
    let early = replies.count
    let until = Date().addingTimeInterval(decided == .terminateLater ? 10 : 0.1)
    while replies.isEmpty && Date() < until { RunLoop.main.run(mode: .modalPanel, before: Date().addingTimeInterval(0.05)) }
    let name = decided == .terminateLater ? "later" : decided == .terminateNow ? "now" : "cancel"
    return "\(name) early=\(early) replies=\(replies)"
}

print("hook \(answer(0)) ran=\(hooked)")
print("fails \(answer(1))")
print("quit \(answer(2))")
print("cancel \(answer(3))")

// A block on the main queue may be what quits, and nothing else on that queue
// runs until it returns.
var queued: String?
DispatchQueue.main.async { queued = answer(1) }
let until = Date().addingTimeInterval(15)
while queued == nil && Date() < until { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
print("queued \(queued ?? "never")")

// Only Cancel may be called that, whatever a watch says.
for labels in [["cancel ", " ", "Stop"], ["Cancel"]] {
    Quit.ask = { print($0.buttons.map(\.title)); return .alertFirstButtonReturn }
    let named = QuitPrompt(message: "Quit?", detail: "", buttons: labels.map { QuitChoice(text: $0, action: nil) })
    print("first quits=\(Quit.should(named, event: nil) { _ in } == .terminateNow)")
}
`

// quitLabelsProbe prints the buttons each prompt offers, and picks the first.
const quitLabelsProbe = `
import AppKit

_ = NSApplication.shared
func quit(_ labels: String...) {
    Quit.ask = { print($0.buttons.map(\.title)); return .alertFirstButtonReturn }
    let buttons = labels.map { label in QuitChoice(text: label, action: .swift({ print("ran", label) })) }
    let reply = Quit.should(QuitPrompt(message: "Quit?", detail: "", buttons: buttons), event: nil) { _ in }
    print(["cancel", "now", "later"][Int(reply.rawValue)])
}
quit(" \n", "cancel ", "Stop", "Cancel jobs")
quit("", "CANCEL")
`

// A hole can make a label blank or Cancel, and a button that quits says neither.
func TestAQuitButtonReadingAsCancelIsLeftOut(t *testing.T) {
	out, err := exec.Command(buildProbe(t, quitLabelsProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `["Stop", "Cancel jobs", "Cancel"]
ran Stop
later
["Quit", "Cancel"]
now
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

func TestAQuitButtonRepliesOnceAfterTheDelegateReturns(t *testing.T) {
	bin := buildProbe(t, quitProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `hook later early=0 replies=[true] ran=true
fails later early=0 replies=[false]
quit now early=0 replies=[]
cancel cancel early=0 replies=[]
queued later early=0 replies=[false]
["Stop", "Cancel"]
first quits=true
["Quit", "Cancel"]
first quits=true
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// quitReplyProbe answers the prompt with its nth button and prints, in order,
// what AppKit would see.
const quitReplyProbe = `
import AppKit

_ = NSApplication.shared
Act.alert = { _, _ in print("alerted") }

func quit(_ label: String, pick: Int, _ action: MenuAction?) {
    Quit.ask = { _ in NSApplication.ModalResponse(rawValue: 1000 + pick) }
    let prompt = QuitPrompt(message: "Quit?", detail: "", buttons: [QuitChoice(text: "Go", action: action)])
    print(label)
    let reply = Quit.should(prompt, event: nil) { print("reply \($0)") }
    print(["cancel", "now", "later"][Int(reply.rawValue)])
    RunLoop.main.run(until: Date().addingTimeInterval(0.2))
}

quit("swift", pick: 0, .swift({ print("ran") }))
quit("bad url", pick: 0, .post(url: "", body: ""))
quit("no action", pick: 0, nil)
quit("canceled", pick: 1, .swift({ print("ran") }))
`

// AppKit takes a reply only after it is told to wait for one, and a quit that
// is never replied to hangs, so each deferred quit replies once, afterwards.
func TestAQuitButtonRepliesAfterTheAppIsToldToWait(t *testing.T) {
	out, err := exec.Command(buildProbe(t, quitReplyProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `swift
ran
later
reply true
bad url
alerted
later
reply false
no action
now
canceled
cancel
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// drawProbe hands Draw.menu one of each node that can carry an icon, and says
// what AppKit was left holding.
const drawProbe = `
import AppKit

func describe(_ item: NSMenuItem) -> String {
    guard let image = item.image else { return item.title + "=none" }
    return item.title + "=" + (image.isTemplate ? "template" : "art")
}

let menu = NSMenu()
Draw.menu([
    .item("plain", nil),
    .item("label", nil, look: Look(icon: .symbol("gearshape"))),
    .item("action", .quit, look: Look(icon: .symbol("power"))),
    .submenu("sub", [.item("inner", nil, look: Look(icon: .symbol("star")))], look: Look(icon: .symbol("folder")), origin: .once(1)),
], into: menu, repoll: {})
for item in menu.items { print(describe(item)) }
if let inner = menu.items.last?.submenu?.items.first { print(describe(inner)) }
`

func TestDrawGivesAMenuItemItsIcon(t *testing.T) {
	bin := buildProbe(t, drawProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := "plain=none\nlabel=template\naction=template\nsub=template\ninner=template\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// assetProbe loads artwork by a name only known at run time. A CLI's main
// bundle is the directory it runs from, so ok.png is found and ../evil.png is
// one step outside it.
const assetProbe = `
import AppKit

_ = NSApplication.shared
for name in ["ok", "../evil", "ok/..", ""] {
    print(name + "=" + (MenuIcon.asset(name).menuImage() == nil ? "none" : "image"))
}
`

func TestAssetNameResolvedAtRunTimeStaysInTheBundle(t *testing.T) {
	bin := buildProbe(t, assetProbe)
	dir := filepath.Dir(bin)
	png, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "recipes", "icons", "ci-pass.png"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(dir, "ok.png"), filepath.Join(dir, "..", "evil.png")} {
		if err := os.WriteFile(p, png, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := "ok=image\n../evil=none\nok/..=none\n=none\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// endingProbe ends the app, by a quit or a signal, with a watch's command and an
// action's both running, each with a child of its own.
const endingProbe = `
import AppKit

let how = CommandLine.arguments[1], dir = CommandLine.arguments[2]
Watcher.stopWithApp()
func start(_ name: String, watch: Bool) {
    let script = "sleep 60 & echo $$ $! > \(dir)/\(name).new; mv \(dir)/\(name).new \(dir)/\(name); wait"
    DispatchQueue.global().async { _ = Watcher.run(["sh", "-c", script], timeout: watch ? 60 : nil, endsWithApp: watch) }
    while !FileManager.default.fileExists(atPath: dir + "/" + name) { usleep(10_000) }
}
start("watch", watch: true)
start("action", watch: false)
if how == "quit" {
    NotificationCenter.default.post(name: NSApplication.willTerminateNotification, object: nil)
    print("after=\(Watcher.run(["echo", "ran"], endsWithApp: true).ok)")
    exit(0)
}
kill(getpid(), SIGTERM)
sleep(20)
`

func TestQuittingStopsWatchesAndLeavesActions(t *testing.T) {
	bin := buildProbe(t, endingProbe)
	for how, want := range map[string]string{"quit": "exit status 0", "signal": "signal: terminated"} {
		t.Run(how, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(bin, how, dir)
			out, _ := cmd.Output()
			if got := cmd.ProcessState.String(); got != want {
				t.Errorf("the app ended with %q, want %q", got, want)
			}
			if how == "quit" && string(out) != "after=false\n" {
				t.Errorf("a watch started while quitting: %q", out)
			}
			running := func(name string) int {
				b, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				n := 0
				for _, f := range strings.Fields(string(b)) {
					pid, _ := strconv.Atoi(f)
					if syscall.Kill(pid, 0) == nil {
						n++
					}
				}
				return n
			}
			action, err := os.ReadFile(filepath.Join(dir, "action"))
			if err != nil {
				t.Fatal(err)
			}
			leader, _ := strconv.Atoi(strings.Fields(string(action))[0])
			t.Cleanup(func() { _ = syscall.Kill(-leader, syscall.SIGKILL) })
			for end := time.Now().Add(5 * time.Second); running("watch") > 0 && time.Now().Before(end); {
				time.Sleep(20 * time.Millisecond)
			}
			if n := running("watch"); n != 0 {
				t.Errorf("%d of the watch's processes outlived the app", n)
			}
			if n := running("action"); n != 2 {
				t.Errorf("%d of the action's 2 processes outlived the app", n)
			}
		})
	}
}

// quitLabelProbe prints the buttons each prompt offers and what the nth does.
const quitLabelProbe = `
import AppKit

_ = NSApplication.shared
Act.alert = { _, _ in print("alerted") }

func quit(_ labels: [String], pick: Int) {
    var offered = ""
    Quit.ask = { alert in
        offered = alert.buttons.map(\.title).joined(separator: "|")
        return NSApplication.ModalResponse(rawValue: 1000 + pick)
    }
    var ran = "nothing"
    let buttons = labels.map { label in QuitChoice(text: label, action: .swift { ran = label }) }
    let reply = Quit.should(QuitPrompt(message: "Quit?", detail: "", buttons: buttons), event: nil) { _ in }
    RunLoop.main.run(until: Date().addingTimeInterval(0.1))
    print("\(offered): \(["cancel", "now", "later"][Int(reply.rawValue)]) ran \(ran)")
}

quit(["", "Stop"], pick: 0)
quit([" cancel ", "Stop"], pick: 0)
quit(["Stop", "Cancel", "Leave"], pick: 1)
quit(["Stop", "\n"], pick: 1)
quit(["Cancel", " "], pick: 0)
quit(["Cancel"], pick: 1)
quit(["Cancel Jobs"], pick: 0)
`

// A label's holes can give Cancel or nothing, which the build cannot see. Every
// button listed quits, so one that reads so is left out, and each answer still
// runs its own button's action.
func TestAQuitButtonThatReadsAsCancelOrNothingIsLeftOut(t *testing.T) {
	out, err := exec.Command(buildProbe(t, quitLabelProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `Stop|Cancel: later ran Stop
Stop|Cancel: later ran Stop
Stop|Leave|Cancel: later ran Leave
Stop|Cancel: cancel ran nothing
Quit|Cancel: now ran nothing
Quit|Cancel: cancel ran nothing
Cancel Jobs|Cancel: later ran Cancel Jobs
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
