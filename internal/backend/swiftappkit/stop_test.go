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

Watcher.stopCommandsWithApp()
let dir = CommandLine.arguments[1]
let end = CommandLine.arguments[2]
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "sleep 40 & echo $$ > \(dir)/watch; wait"], timeout: 60, stopsWithApp: true)
}
DispatchQueue.global().async {
    _ = Watcher.run(["sh", "-c", "echo $$ > \(dir)/action; exec sleep 41"])
}
let deadline = Date().addingTimeInterval(20)
while ["watch", "action"].contains(where: { ((try? String(contentsOfFile: dir + "/" + $0, encoding: .utf8)) ?? "").isEmpty }) {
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
		})
	}
}
