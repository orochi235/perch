package swiftappkit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

const windowDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
window:
  url: http://localhost:4747/
  title: dash
  size: [1280, 860]
  zoom: {min: 0.5, max: 2.0, step: 0.1}
menu:
  - {text: Open, window: open}
  - {text: Quit, quit: true}
`

const noWindowDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu:
  - {text: Quit, quit: true}
`

func TestWindowRuntimeEmittedOnlyWhenDeclared(t *testing.T) {
	with := emit(t, windowDoc)
	if _, ok := with["PerchWindow.swift"]; !ok {
		t.Error("a window: app got no Window.swift")
	}
	without := emit(t, noWindowDoc)
	if _, ok := without["PerchWindow.swift"]; ok {
		t.Error("an app with no window: links WebKit anyway")
	}
}

func TestWindowRuntimeImportsWebKit(t *testing.T) {
	files := emit(t, windowDoc)
	if !strings.Contains(files["PerchWindow.swift"], "import WebKit") {
		t.Error("Window.swift does not import WebKit")
	}
}

func TestWindowActionLowers(t *testing.T) {
	files := emit(t, windowDoc)
	if !strings.Contains(files["PerchRender.swift"], ".window(.open)") {
		t.Errorf("Render.swift does not lower the window action:\n%s", files["PerchRender.swift"])
	}
}

func TestWindowAppBuildsTheWindowAndMainMenu(t *testing.T) {
	main := emit(t, windowDoc)["main.swift"]
	for _, want := range []string{
		`PerchWebWindow(`,
		`url: "http://localhost:4747/"`,
		`title: "dash"`,
		"width: 1280, height: 860",
		"PerchZoomConfig(min: 0.5, max: 2.0, step: 0.1)",
		"PerchMainMenu.install",
		"applicationShouldHandleReopen",
		"setActivationPolicy(.regular)",
		"setActivationPolicy(.accessory)",
	} {
		if !strings.Contains(main, want) {
			t.Errorf("main.swift is missing %q:\n%s", want, main)
		}
	}
}

func TestAPollRedrawsTheMirroredMenu(t *testing.T) {
	watch := "watch: {up: {run: [\"true\"]}}\n"
	if main := emit(t, windowDoc+watch)["main.swift"]; !strings.Contains(main, "self.mirror?.refresh()") {
		t.Errorf("a poll leaves the Status menu as it was:\n%s", main)
	}
	if main := emit(t, noWindowDoc+watch)["main.swift"]; strings.Contains(main, "mirror") {
		t.Errorf("an app with no window: has a mirrored menu:\n%s", main)
	}
}

func TestNoWindowAppMentionsNoWindow(t *testing.T) {
	main := emit(t, noWindowDoc)["main.swift"]
	for _, unwanted := range []string{"PerchWebWindow", "PerchMainMenu", "setActivationPolicy(.regular)"} {
		if strings.Contains(main, unwanted) {
			t.Errorf("an app with no window: emits %q", unwanted)
		}
	}
}

// The golden and typecheck tests cover Render.swift; this one says the whole
// window app — WebKit, the main menu, the Dock policy — actually compiles.
func TestWindowAppCompiles(t *testing.T) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	sp, err := spec.Parse([]byte(windowDoc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	files, err := New().Emit(sp)
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	dir := t.TempDir()
	var paths []string
	for _, f := range files {
		p := filepath.Join(dir, f.Name)
		if err := os.WriteFile(p, f.Body, 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	out, err := exec.Command(swiftc, append([]string{"-typecheck"}, paths...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("the emitted window app does not compile: %v\n%s", err, out)
	}
	if len(out) > 0 {
		t.Errorf("the emitted window app compiles with warnings:\n%s", out)
	}
}

const shortcutsProbe = `
import AppKit

_ = NSApplication.shared
final class Actions: NSObject, PerchWindowActions {
    func closeWindow() {}
    func reloadWindow() {}
    func zoomIn() {}
    func zoomOut() {}
    func actualSize() {}
    func requestQuit() {}
}
let actions = Actions()
for zoom in [false, true] {
    PerchMainMenu.install(appName: "probe", canZoom: zoom, mirror: PerchMenuMirror(nodes: { [] }, repoll: {}), target: actions)
    for item in NSApp.mainMenu!.items.compactMap(\.submenu).flatMap(\.items) where !item.keyEquivalent.isEmpty {
        let mods = item.keyEquivalentModifierMask
        // A + is typed with shift, on the key named =.
        let plus = item.keyEquivalent == "+"
        let names = [mods.contains(.control) ? "ctrl" : nil, mods.contains(.option) ? "opt" : nil,
                     mods.contains(.shift) || plus ? "shift" : nil, mods.contains(.command) ? "cmd" : nil]
        print(zoom, (names.compactMap { $0 } + [plus ? "=" : item.keyEquivalent]).joined(separator: "+"))
    }
}
`

// The spec refuses an app.hotkey the main menu binds, from its own list of them.
func TestTheSpecKnowsEveryMainMenuShortcut(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildWindowProbe(t, shortcutsProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	got := strings.Fields(strings.ReplaceAll(string(out), " ", ":"))
	var want []string
	for _, w := range []spec.Window{{}, {Zoom: &spec.Zoom{}}} {
		for _, s := range w.Shortcuts() {
			want = append(want, fmt.Sprintf("%t:%s", w.Zoom != nil, s.Keys))
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the main menu binds %v\nthe spec lists %v", got, want)
	}
}

const mirrorProbe = `
import AppKit

let nodes: [MenuNode] = [
    .item("Refresh", .quit, look: Look(key: KeyCombo(key: "r", modifiers: [.command]))),
    .submenu("More", [.item("Quit", .quit, look: Look(key: KeyCombo(key: "q", modifiers: [.command])))], origin: .once(1)),
]
func keys(_ menu: NSMenu) -> [String] {
    menu.items.flatMap { [$0.keyEquivalent] + ($0.submenu.map(keys) ?? []) }
}
let own = NSMenu(), mirrored = NSMenu()
Draw.menu(nodes, into: own, repoll: {})
PerchMenuMirror(nodes: { nodes }, repoll: {}).menuNeedsUpdate(mirrored)
print(keys(own), keys(mirrored))

var loaded = true
let live = PerchMenuMirror(nodes: {
    [.item(loaded ? "Stop" : "Start", .quit, look: Look(key: KeyCombo(key: "s", modifiers: [.command]))),
     .submenu("More", [.item(loaded ? "Restart" : "Off", .quit, look: Look(key: KeyCombo(key: "r", modifiers: [.command])))], origin: .once(1))]
}, repoll: {})
func titles(_ menu: NSMenu) -> [String] { menu.items.flatMap { [$0.title] + ($0.submenu.map(titles) ?? []) } }
live.menuNeedsUpdate(mirrored)
loaded = false
live.refresh()
print(titles(mirrored), keys(mirrored))
live.menuDidClose(mirrored)
loaded = true
live.refresh()
print(titles(mirrored)[0])
`

// key: works while the status item's menu is open. AppKit matches the main
// menu's shortcuts all the time, so the copy there carries none, and a poll that
// lands while it is open changes what it offers without bringing them back.
func TestTheMirroredMenuFollowsThePollWithoutShortcuts(t *testing.T) {
	out, err := exec.Command(buildWindowProbe(t, mirrorProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	if want := `["r", "", "q"] ["", "", ""]` + "\n" + `["Start", "More", "Off"] ["", "", ""]` + "\nStart\n"; string(out) != want {
		t.Errorf("got %s, want %s", out, want)
	}
}

const openMirrorProbe = `
import AppKit

var turn = 1
func nodes() -> [MenuNode] {
    [
        .item(turn == 1 ? "Stop" : "Start", .quit, look: Look(key: KeyCombo(key: "r", modifiers: [.command]))),
        .field("Search", { _ in .quit }, reads: [], origin: .once(1)),
        .submenu("More", [.field("Find", { _ in .quit }, reads: [], origin: .once(3)), .item("poll \(turn)", .quit, look: Look(key: KeyCombo(key: "q", modifiers: [.command])))], origin: .once(2)),
    ]
}
func show(_ menu: NSMenu) -> String {
    menu.items.map { "\($0.title)[\($0.keyEquivalent)]" + ($0.submenu.map { "(" + show($0) + ")" } ?? "") }.joined(separator: " ")
}
let menu = NSMenu()
let mirror = PerchMenuMirror(nodes: nodes, repoll: {})
mirror.refresh()
mirror.menuNeedsUpdate(menu)
let field = menu.items[1] as! FieldItem
field.field.stringValue = "typed"
turn = 2
mirror.refresh()
print(show(menu))
print("kept=\(menu.items[1] === field) \(field.field.stringValue)")
`

// A poll that lands while the mirror is open changes what it offers, and leaves
// it without shortcuts and with what was typed.
func TestAnOpenMirrorFollowsAPoll(t *testing.T) {
	out, err := exec.Command(buildWindowProbe(t, openMirrorProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := "Start[] Search[] More[](Find[] poll 2[])\nkept=true typed\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// The window's frame follows app.id, whose preferences hold it, so the name it is
// saved under must not change with app.name.
func TestARenamedAppKeepsItsWindowFrame(t *testing.T) {
	for _, name := range []string{"w", "Other App"} {
		main := emit(t, strings.Replace(windowDoc, "name: w,", "name: "+name+",", 1))["main.swift"]
		if want := `autosaveName: "Window",`; !strings.Contains(main, want) {
			t.Errorf("%s: main.swift lacks %s\n%s", name, want, main)
		}
	}
}

// frameProbe never shows its windows. The defaults it writes are its own.
const frameProbe = `
import AppKit

_ = NSApplication.shared
func window() -> NSWindow {
    let w = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 500, height: 400), styleMask: [.titled, .resizable], backing: .buffered, defer: true)
    w.isReleasedWhenClosed = false
    return w
}
func size(_ former: String?) -> Int {
    let w = window()
    PerchWebWindow.rememberFrame(of: w, as: "FrameProbeNew", formerly: former)
    defer { w.setFrameAutosaveName("") }
    return Int(w.frame.width)
}
func forget() { for n in ["New", "Old", "Older"] { NSWindow.removeFrame(usingName: "FrameProbe" + n) } }
func save(_ width: CGFloat, _ name: String) {
    let w = window()
    w.setFrame(NSRect(x: 100, y: 100, width: width, height: 300), display: false)
    w.saveFrame(usingName: name)
}
forget()
print("none", size("FrameProbeOld"))
forget()
save(320, "FrameProbeOld")
print("former", size("FrameProbeOld"))
print("renamed", size("FrameProbeOlder"))
save(360, "FrameProbeNew")
print("current", size("FrameProbeOld"))
forget()
`

// A frame saved when the name came from app.name is picked up once, and then kept
// through a rename.
func TestAFrameSavedUnderTheFormerNameIsKept(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildWindowProbe(t, frameProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	if want := "none 500\nformer 320\nrenamed 320\ncurrent 360\n"; string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
