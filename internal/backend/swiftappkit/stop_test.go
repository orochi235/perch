package swiftappkit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// stopProbe starts a watch's command and an action's, each of which writes its
// pid, and then ends itself the way its argument says.
const stopProbe = `
import AppKit

Watcher.stopWithApp()
let dir = CommandLine.arguments[1]
let end = CommandLine.arguments[2]
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "sleep 40 & echo $$ > \(dir)/watch; wait"], timeout: 60, endsWithApp: true)
}
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "echo $$ > \(dir)/action; exec sleep 41"])
}
// This one still has something to print once the app has gone.
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "echo $$ > \(dir)/writer; while kill -0 $PPID; do sleep 0.05; done; echo out; echo err >&2; touch \(dir)/wrote"])
}
let deadline = Date().addingTimeInterval(20)
while ["watch", "action", "writer"].contains(where: { ((try? String(contentsOfFile: dir + "/" + $0, encoding: .utf8)) ?? "").isEmpty }) {
    guard Date() < deadline else { fatalError("the commands did not start") }
    usleep(20_000)
}
if end == "quit" {
    let app = NSApplication.shared
    app.setActivationPolicy(.prohibited)
    app.terminate(nil)
} else {
    kill(getpid(), Int32(end)!)
}
sleep(10)
fatalError("still running")
`

// A watch's command has nobody to read it once the app is gone, nor to hold it
// to its timeout. An action's was asked for, and finishes.
func TestTheAppsEndStopsItsWatchesAndNotItsActions(t *testing.T) {
	bin := buildProbe(t, stopProbe)
	for name, sig := range map[string]syscall.Signal{
		"quit": 0, "INT": syscall.SIGINT, "TERM": syscall.SIGTERM, "HUP": syscall.SIGHUP,
	} {
		t.Run(name, func(t *testing.T) {
			end := "quit"
			if sig == 0 {
				requireAqua(t)
			} else {
				end = strconv.Itoa(int(sig))
			}
			dir := t.TempDir()
			out, err := exec.Command(bin, dir, end).CombinedOutput()
			group := func(name string) int {
				body, _ := os.ReadFile(filepath.Join(dir, name))
				pid, err := strconv.Atoi(strings.TrimSpace(string(body)))
				if err != nil {
					t.Fatalf("no pid for the %s: %v\n%s", name, err, out)
				}
				t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })
				return -pid
			}
			watch, action := group("watch"), group("action")
			group("writer")

			var died syscall.Signal
			if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
				died = exit.Sys().(syscall.WaitStatus).Signal()
			} else if err != nil {
				t.Fatal(err)
			}
			if died != sig && !(sig == 0 && err == nil) {
				t.Errorf("ended by %v, want %v\n%s", died, sig, out)
			}
			for deadline := time.Now().Add(5 * time.Second); syscall.Kill(watch, 0) == nil; time.Sleep(20 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("the watch's command is still running")
				}
			}
			if err := syscall.Kill(action, 0); err != nil {
				t.Errorf("the action's command was stopped: %v", err)
			}
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				if _, err := os.Stat(filepath.Join(dir, "wrote")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("an action did not outlive printing with the app gone")
				}
			}
		})
	}
}

// stoppingProbe ends itself while a timeout is stopping a watch whose shell went
// at once, and started a worker as it did.
const stoppingProbe = `
import AppKit

Watcher.stopWithApp()
let dir = CommandLine.arguments[1]
let worker = "trap 'echo > \(dir)/told; exit' TERM; echo $$ > \(dir)/worker; while :; do sleep 0.05; done"
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "trap 'sh -c \"$0\" & exit' TERM; while :; do sleep 0.05; done", worker], timeout: 0.5, endsWithApp: true)
}
let deadline = Date().addingTimeInterval(20)
while ((try? String(contentsOfFile: dir + "/worker", encoding: .utf8)) ?? "").isEmpty {
    guard Date() < deadline else { fatalError("the worker did not start") }
    usleep(5_000)
}
usleep(100_000)
kill(getpid(), SIGTERM)
sleep(10)
fatalError("still running")
`

// What a timeout began to stop is still the watch's while any of it runs, so the
// app's end reaches it, whether or not the command itself has gone.
func TestTheAppsEndReachesWhatATimeoutIsStopping(t *testing.T) {
	bin := buildProbe(t, stoppingProbe)
	dir := t.TempDir()
	out, _ := exec.Command(bin, dir).CombinedOutput()
	if body, err := os.ReadFile(filepath.Join(dir, "worker")); err != nil {
		t.Fatalf("%v\n%s", err, out)
	} else if pid, err := strconv.Atoi(strings.TrimSpace(string(body))); err == nil {
		t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "told")); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the worker was not told to stop\n%s", out)
		}
	}
}
