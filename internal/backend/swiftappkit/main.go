package swiftappkit

import (
	"fmt"
	"slices"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// emitMain writes main.swift: the app itself. It polls, hands what came back to
// PerchRender.swift to decide, and hands that to the runtime to draw.
func emitMain(s *spec.Spec, n swift.Names) string {
	b := &swift.Buf{}

	b.Line("%s", swift.Header)
	b.Line("import AppKit")
	if s.App.Hotkey.IsSet() {
		b.Line("import Carbon.HIToolbox")
	}
	b.Line("import Foundation")
	b.Line("")

	conformance := "NSObject, NSApplicationDelegate, NSMenuDelegate"
	if s.Window != nil {
		conformance += ", PerchWindowActions, NSMenuItemValidation"
	}
	b.Line("final class Controller: %s {", conformance)
	b.In()
	b.Line("private let statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)")
	// fileprivate: the mirrored menu's closure reads both.
	b.Line("fileprivate var results = Results()")
	b.Line("private var timer: Timer?")
	b.Line("private var menuOpen = false")
	b.Line("private var polling = false")
	b.Line("private var pollQueued = false")
	if s.App.Hotkey.IsSet() {
		b.Line("private var hotkey: %s?", hotkeyType(s))
	}
	b.Line("")
	emitWindowMembers(b, s)
	b.Line("override init() {")
	b.In()
	b.Line("super.init()")
	b.Line("let menu = NSMenu()")
	b.Line("menu.delegate = self")
	b.Line("statusItem.menu = menu")
	b.Line("StatusButton.follow({ [weak menu] in menu }) { [weak self] open in")
	b.In()
	b.Line("self?.menuOpen = open")
	b.Line("self?.refresh()")
	b.Out()
	b.Line("}")
	if s.TintsMenu() {
		b.Line("MenuGlass.follow({ [weak menu] in menu }) { [weak self] in self.flatMap { renderFace($0.results).tint } }")
	}
	b.Line("refresh()")
	b.Line("poll()")
	// In the common modes, because an open menu runs the loop in one of its own.
	b.Line("let timer = Timer(timeInterval: %s, repeats: true) { [weak self] _ in", swift.Double(s.App.Interval.Seconds()))
	b.In()
	b.Line("self?.poll(queueIfBusy: false)")
	b.Out()
	b.Line("}")
	b.Line("RunLoop.main.add(timer, forMode: .common)")
	b.Line("self.timer = timer")
	if s.Window != nil {
		b.Line("setUpWindow()")
	}
	// After the window's main menu is up, which a hotkey must not take from.
	emitHotkey(b, s)
	b.Out()
	b.Line("}")
	b.Line("")

	emitPoll(b, s, n)
	emitDraw(b, s)
	emitWindowActions(b, s)
	emitQuitDelegate(b, s)
	emitWindowSetup(b, s)

	b.Out()
	b.Line("}")
	b.Line("")
	// Global in the module Sources/ is part of, so named as an author would not.
	// The controller is one because NSApplication holds its delegate weakly.
	b.Line("let perchApp = NSApplication.shared")
	b.Line("perchApp.setActivationPolicy(.accessory)")
	if slices.ContainsFunc(s.AllWatches(), runsCommand) {
		b.Line("Watcher.stopWithApp()")
	}
	b.Line("let perchController = Controller()")
	b.Line("perchApp.delegate = perchController")
	b.Line("perchApp.run()")
	return b.String()
}

func emitPoll(b *swift.Buf, s *spec.Spec, n swift.Names) {
	// A tick that finds the last poll still out is dropped rather than stacked
	// behind it; anything else asking, an action, gets one poll once it is in.
	b.Line("fileprivate func poll(queueIfBusy: Bool = true) {")
	b.In()
	if len(s.AllWatches()) == 0 {
		b.Line("refresh()")
		b.Out()
		b.Line("}")
		b.Line("")
		return
	}

	b.Line("guard !polling else {")
	b.In()
	b.Line("if queueIfBusy { pollQueued = true }")
	b.Line("return")
	b.Out()
	b.Line("}")
	b.Line("polling = true")
	b.Line("let group = DispatchGroup()")
	b.Line("let sync = DispatchQueue(label: %s)", celswift.SwiftString(s.App.ID+".results"))
	b.Line("var next = Results()")
	b.Line("")
	for _, w := range s.AllWatches() {
		b.Line("group.enter()")
		b.Line("DispatchQueue.global(qos: .utility).async {")
		b.In()
		b.Line("let r = %s", watchCall(w, n))
		b.Line("sync.async {")
		b.In()
		b.Line("next.%s = r", swift.ResultPath(w))
		b.Line("group.leave()")
		b.Out()
		b.Line("}")
		b.Out()
		b.Line("}")
		b.Line("")
	}
	// Through Act.onMain and not the main queue, which stands still while a menu
	// opened from a block on it is up, and polling would stay true with it.
	b.Line("group.notify(queue: sync) { [weak self] in")
	b.In()
	b.Line("let polled = next")
	b.Line("Act.onMain {")
	b.In()
	b.Line("guard let self else { return }")
	b.Line("self.results = polled")
	b.Line("self.refresh()")
	// Any menu showing the last poll may be open, even one it left empty. A
	// closed one is rebuilt when it opens, so filling it does no harm.
	b.Line("if let menu = self.statusItem.menu {")
	b.In()
	b.Line("Draw.refresh(renderMenu(self.results), into: menu%s) { [weak self] in self?.poll() }", gutterArg(s))
	b.Out()
	b.Line("}")
	if s.Window != nil {
		b.Line("self.mirror?.refresh()")
	}
	b.Line("self.polling = false")
	b.Line("if self.pollQueued {")
	b.In()
	b.Line("self.pollQueued = false")
	b.Line("self.poll()")
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Line("")
}

// runsCommand is whether polling a watch starts a process.
func runsCommand(w spec.Watch) bool {
	return w.Kind == spec.WatchRun || w.Kind == spec.WatchLaunchAgent
}

// watchCall polls one watch and makes its result out of what came back.
func watchCall(w spec.Watch, n swift.Names) string {
	switch w.Kind {
	case spec.WatchHTTP:
		return fmt.Sprintf("%s(Watcher.http(%s))", n.ResultType(w), celswift.SwiftString(node.StrictHTTPURL(w.HTTP)))
	case spec.WatchExists:
		return fmt.Sprintf("%s(exists: Watcher.exists(%s))", n.ResultType(w), celswift.SwiftString(w.Exists))
	case spec.WatchLaunchAgent:
		return fmt.Sprintf("%s(Watcher.launchAgent(label: %s, plist: %s))",
			n.ResultType(w), celswift.SwiftString(w.Label), celswift.SwiftString(w.Plist))
	default:
		return fmt.Sprintf("%s(Watcher.run(%s, timeout: %s, endsWithApp: true))", n.ResultType(w), swift.Array(w.Run), swift.Double(w.Timeout.Seconds()))
	}
}

// gutterArg is the gutter: argument a drawing of the top-level menu takes, or
// "" where app.gutter leaves it on.
func gutterArg(s *spec.Spec) string {
	if s.App.NoGutter {
		return ", gutter: false"
	}
	return ""
}

func emitDraw(b *swift.Buf, s *spec.Spec) {
	b.Line("func refresh() {")
	b.In()
	b.Line("guard let button = statusItem.button else { return }")
	b.Line("Draw.face(renderFace(results), on: button, menuOpen: menuOpen)")
	b.Out()
	b.Line("}")
	b.Line("")
	b.Line("func menuNeedsUpdate(_ menu: NSMenu) {")
	b.In()
	b.Line("Draw.menu(renderMenu(results), into: menu%s) { [weak self] in self?.poll() }", gutterArg(s))
	b.Out()
	b.Line("}")
}
