package swiftappkit

import (
	"fmt"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// emitWindowMembers writes the stored properties Controller needs for a window.
// Nothing is written when the spec declares none, so an app without one names
// no WebKit type at all.
func emitWindowMembers(b *swift.Buf, s *spec.Spec) {
	if s.Window == nil {
		return
	}
	w := s.Window
	zoom := "nil"
	if w.Zoom != nil {
		zoom = fmt.Sprintf("PerchZoomConfig(min: %s, max: %s, step: %s)",
			swift.Double(w.Zoom.Min), swift.Double(w.Zoom.Max), swift.Double(w.Zoom.Step))
	}
	b.Line("private let window = PerchWebWindow(")
	b.In()
	b.Line("url: %s,", celswift.SwiftString(node.StrictHTTPURL(w.URL)))
	b.Line("title: %s,", celswift.SwiftString(w.Title))
	b.Line("width: %d, height: %d,", w.Width, w.Height)
	b.Line("zoom: %s,", zoom)
	// One window per app, in preferences app.id picks, so its name says nothing
	// of the app. It was made from app.name once, and frames are saved under that.
	b.Line("autosaveName: \"Window\",")
	b.Line("formerAutosaveName: %s)", celswift.SwiftString(swift.Exported(s.App.Name)+"Window"))
	b.Out()
	b.Line("private var mirror: PerchMenuMirror?")
	b.Line("")
}

// emitWindowSetup writes the launch-time wiring, called at the end of init.
func emitWindowSetup(b *swift.Buf, s *spec.Spec) {
	if s.Window == nil {
		return
	}
	b.Line("private func setUpWindow() {")
	b.In()
	b.Line("window.onVisibilityChange = { [weak self] visible in self?.setDockPresence(visible) }")
	b.Line("Windows.handler = { [weak self] verb in self?.act(verb) }")
	b.Line("let mirror = PerchMenuMirror(")
	b.In()
	b.Line("nodes: { [weak self] in self.map { renderMenu($0.results) } ?? [] }%s,", gutterArg(s))
	b.Line("repoll: { [weak self] in self?.poll() })")
	b.Out()
	b.Line("self.mirror = mirror")
	b.Line("PerchMainMenu.install(appName: %s, canZoom: window.canZoom, mirror: mirror, target: self)",
		celswift.SwiftString(s.App.Name))
	b.Out()
	b.Line("}")
	b.Line("")
}

// emitWindowActions writes the PerchWindowActions conformance and the Dock policy.
func emitWindowActions(b *swift.Buf, s *spec.Spec) {
	if s.Window == nil {
		return
	}
	b.Line("private func act(_ verb: WindowVerb) {")
	b.In()
	b.Line("switch verb {")
	b.Line("case .open: window.show()")
	b.Line("case .close: window.hide()")
	b.Line("case .reload: window.reload()")
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Line("")
	// Ordering matters on the way down: demoting to .accessory while the app is
	// frontmost with a visible window can strand the menu bar.
	b.Line("private func setDockPresence(_ visible: Bool) {")
	b.In()
	b.Line("if visible {")
	b.In()
	b.Line("NSApp.setActivationPolicy(.regular)")
	b.Out()
	b.Line("} else {")
	b.In()
	b.Line("NSApp.setActivationPolicy(.accessory)")
	b.Line("NSApp.deactivate()")
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Line("")
	b.Line("func closeWindow() { window.hide() }")
	b.Line("func reloadWindow() { window.reload() }")
	b.Line("func zoomIn() { window.zoomIn() }")
	b.Line("func zoomOut() { window.zoomOut() }")
	b.Line("func actualSize() { window.actualSize() }")
	b.Line("func requestQuit() { NSApp.terminate(nil) }")
	b.Line("")
	// Clicking the Dock icon should bring the window back, which is the whole
	// point of having one.
	b.Line("func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows: Bool) -> Bool {")
	b.In()
	b.Line("window.show()")
	b.Line("return true")
	b.Out()
	b.Line("}")
	b.Line("")
	// The window items go dim when there is no window to act on.
	b.Line("func validateMenuItem(_ menuItem: NSMenuItem) -> Bool {")
	b.In()
	b.Line("switch menuItem.action {")
	b.Line("case #selector(closeWindow), #selector(reloadWindow),")
	b.In()
	b.Line(" #selector(zoomIn), #selector(zoomOut), #selector(actualSize):")
	b.Line("return window.isPresented")
	b.Out()
	b.Line("default:")
	b.In()
	b.Line("return true")
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Line("")
}

// emitQuitDelegate writes applicationShouldTerminate. Nothing is written when
// the spec declares no rules, so an app that never asks does not carry the
// machinery for asking.
func emitQuitDelegate(b *swift.Buf, s *spec.Spec) {
	if len(s.App.Quit) == 0 {
		return
	}
	b.Line("func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {")
	b.In()
	b.Line("let reply = Quit.should(")
	b.In()
	b.Line("renderQuit(results),")
	b.Line("event: NSAppleEventManager.shared().currentAppleEvent,")
	b.Line("then: { [weak self] ok in")
	b.In()
	b.Line("NSApp.reply(toApplicationShouldTerminate: ok)")
	// Quitting is an action, and one that leaves the app up re-polls like any
	// other: a failed one may have changed what the watches see.
	b.Line("if !ok { self?.poll() }")
	b.Out()
	b.Line("})")
	b.Out()
	b.Line("if reply == .terminateCancel { poll() }")
	b.Line("return reply")
	b.Out()
	b.Line("}")
	b.Line("")
}
