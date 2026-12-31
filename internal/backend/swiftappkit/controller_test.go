package swiftappkit

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/spec"
)

// runController runs the app doc emits with probe where its launch would be, in
// the same file, so the probe reaches the Controller's own members.
func runController(t *testing.T, doc, probe string) string {
	t.Helper()
	requireAqua(t)
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	s, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	for i, f := range files {
		if f.Name != "main.swift" {
			continue
		}
		app, _, ok := strings.Cut(string(f.Body), "let perchApp = NSApplication.shared\n")
		if !ok {
			t.Fatalf("main.swift does not launch the app as expected:\n%s", f.Body)
		}
		files[i] = backend.File{Name: f.Name, Body: []byte(app + probe)}
	}
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	return string(out)
}

// The first poll finds no file, so both menus open empty. The file is made then,
// and only a poll the app starts itself can find it.
const openMenuProbe = menuProbe + `
track { controller.idle }
for menu in controller.menus { menu.delegate?.menuNeedsUpdate?(menu) }
print("opened", controller.menus.map(\.numberOfItems))
_ = FileManager.default.createFile(atPath: "FLAG", contents: nil)
track { controller.menus.allSatisfy { $0.numberOfItems == 1 } }
print("polled", controller.menus.map { $0.items.map(\.title) })
`

// The same menus, open in a block on the main queue, as one a Sources/ file pops
// up from there is: nothing else on that queue runs until it closes.
const queuedMenuProbe = menuProbe + `
track { controller.idle }
var closed = false
DispatchQueue.main.async {
    for menu in controller.menus { menu.delegate?.menuNeedsUpdate?(menu) }
    print("opened", controller.menus.map(\.numberOfItems))
    _ = FileManager.default.createFile(atPath: "FLAG", contents: nil)
    track { controller.menus.allSatisfy { $0.numberOfItems == 1 } }
    print("polled", controller.menus.map { $0.items.map(\.title) })
    closed = true
}
while !closed { RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05)) }
`

// menuProbe launches the app and runs the loop as an open menu does.
const menuProbe = `
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let controller = Controller()
app.delegate = controller

extension Controller {
    var menus: [NSMenu] { [statusItem.menu!, app.mainMenu!.items.first { $0.title == "Status" }!.submenu!] }
    var idle: Bool { !polling }
}
func track(until done: () -> Bool) {
    let deadline = Date().addingTimeInterval(10)
    while !done(), Date() < deadline {
        RunLoop.main.run(mode: .eventTracking, before: Date().addingTimeInterval(0.05))
    }
}
`

// An open menu runs the main run loop in its tracking mode, and the interval's
// polls go on in it.
func TestOpenMenusFollowAPoll(t *testing.T) {
	for name, probe := range map[string]string{"open": openMenuProbe, "open from the main queue": queuedMenuProbe} {
		flag := filepath.Join(t.TempDir(), "flag")
		doc := `
app: {name: w, id: dev.example.w, icon: gear, interval: 200ms}
window: {url: "http://localhost:4747/"}
watch: {flag: {exists: "` + flag + `"}}
menu: [{text: Quit, quit: true, when: flag.ok}]
`
		want := `opened [0, 0]
polled [["Quit"], ["Quit"]]
`
		if got := runController(t, doc, strings.ReplaceAll(probe, "FLAG", flag)); got != want {
			t.Errorf("%s: got\n%s\nwant\n%s", name, got, want)
		}
	}
}

// Quit.ask picks the first button, whose command fails, and terminate returns
// once the quit is canceled. Then it picks Cancel, and last the button that just
// quits, asked of the delegate so that the probe outlives it.
const stoppedQuitProbe = `
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let controller = Controller()
app.delegate = controller

Act.alert = { command, _ in print("alert", command) }
Quit.ask = { _ in .alertFirstButtonReturn }
func polls(reach n: Int) -> Int {
    let count = { (try? String(contentsOfFile: "LOG", encoding: .utf8))?.count ?? 0 }
    let deadline = Date().addingTimeInterval(10)
    while count() < n, Date() < deadline {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
    }
    return count()
}
print("launched", polls(reach: 1))
app.terminate(nil)
print("failed", polls(reach: 2))

extension Controller {
    var idle: Bool { !polling }
}
func settle() {
    let deadline = Date().addingTimeInterval(10)
    while !controller.idle, Date() < deadline {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.05))
    }
}
settle()
Quit.ask = { _ in .alertThirdButtonReturn }
app.terminate(nil)
settle()
print("canceled", polls(reach: 3))
Quit.ask = { _ in .alertSecondButtonReturn }
print("quits", controller.applicationShouldTerminate(app) == .terminateNow, controller.idle)
`

// The app stays up when a quit is canceled or its button's action fails, so it
// re-polls as it does after any action, long before the interval would.
func TestAQuitThatLeavesTheAppUpPolls(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	doc := `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 1h
  quit: [{confirm: Quit now, buttons: [{text: Stop and quit, run: ["false"]}, {text: Quit}]}]
watch: {w: {run: [sh, -c, "printf x >> ` + log + `"]}}
`
	want := "launched 1\nalert false\nfailed 2\ncanceled 3\nquits true true\n"
	if got := runController(t, doc, strings.ReplaceAll(stoppedQuitProbe, "LOG", log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
