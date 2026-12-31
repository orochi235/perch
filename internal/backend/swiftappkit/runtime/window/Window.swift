// Emitted only when menubar.yaml declares a window:, so an app without one
// links no WebKit.
import AppKit
import WebKit

struct PerchZoomConfig {
    let min: CGFloat
    let max: CGFloat
    let step: CGFloat
}

/// One long-lived window whose WebView is hidden rather than destroyed, so
/// reopening keeps scroll position and whatever the user had expanded.
final class PerchWebWindow: NSObject, NSWindowDelegate, WKNavigationDelegate, WKUIDelegate {
    private let url: URL
    private let windowTitle: String
    private let width: CGFloat
    private let height: CGFloat
    private let zoom: PerchZoomConfig?
    private let autosaveName: String
    private let formerAutosaveName: String?

    private var window: NSWindow?
    private var webView: WKWebView?
    /// Whether what the window shows is not the page: nothing yet, an error, or
    /// one a server went away behind. A navigation still in flight changes what
    /// is shown only once it commits, so canceling one leaves this alone.
    private var pageFailed = true
    /// The navigation in flight was answered with an HTTP error.
    private var answeredError = false

    /// Raised and lowered as the window appears and disappears, so the app only
    /// occupies the Dock while there is something to click on.
    var onVisibilityChange: ((Bool) -> Void)?

    /// Opens a link the page wants in a new tab or window.
    var openInBrowser: (URL) -> Void = { NSWorkspace.shared.open($0) }

    init(url: String, title: String, width: Int, height: Int, zoom: PerchZoomConfig?, autosaveName: String,
         formerAutosaveName: String? = nil) {
        self.url = URL(string: url) ?? URL(fileURLWithPath: "/")
        self.windowTitle = title
        self.width = CGFloat(width)
        self.height = CGFloat(height)
        self.zoom = zoom
        self.autosaveName = autosaveName
        self.formerAutosaveName = formerAutosaveName
    }

    /// Whether the window was shown and not closed since. Kept here because
    /// AppKit's flags say something else: isVisible is false for a window in the
    /// Dock or a hidden app, both of which the user can come back to, and
    /// isMiniaturized stays true for one closed while in the Dock.
    private(set) var isPresented = false

    var canZoom: Bool { zoom != nil }

    func show() {
        if let window {
            // Held open across a server restart the page is dead HTML. Only
            // reload in that case, so the usual reopen keeps its state. A page
            // whose WebContent process died needs nothing here: WebKit reloads
            // it when it is next visible, unless the delegate implements
            // webViewWebContentProcessDidTerminate.
            if pageFailed, webView?.isLoading == false { load() }
            present(window)
            return
        }
        let configuration = WKWebViewConfiguration()
        // A new window here is a browser tab, which only a click may open.
        configuration.preferences.javaScriptCanOpenWindowsAutomatically = false
        let webView = WKWebView(frame: .zero, configuration: configuration)
        webView.navigationDelegate = self
        webView.uiDelegate = self
        let window = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: width, height: height),
            styleMask: [.titled, .closable, .miniaturizable, .resizable],
            backing: .buffered,
            defer: false)
        window.title = windowTitle
        window.contentView = webView
        window.delegate = self
        // Closing hides rather than destroys; without this AppKit frees the
        // window on close and the next open rebuilds the WebView.
        window.isReleasedWhenClosed = false
        window.center()
        // After center(), so a remembered size and position wins.
        Self.rememberFrame(of: window, as: autosaveName, formerly: formerAutosaveName)

        self.window = window
        self.webView = webView
        load()
        present(window)
    }

    /// Restores the frame saved under name and keeps it saved there. One saved only
    /// under the former name moves over at once, since that name may not be known
    /// at the next launch.
    static func rememberFrame(of window: NSWindow, as name: String, formerly former: String?) {
        if let former, !window.setFrameUsingName(name), window.setFrameUsingName(former) {
            window.saveFrame(usingName: name)
        }
        window.setFrameAutosaveName(name)
    }

    /// Loads the window's own page: the first load, and the retry on reopening,
    /// which is the way back from a link that went nowhere.
    private func load() { request(url) }

    /// Fetches the page being shown again, or the window's own when none is.
    func reload() { request(webView?.url ?? url) }

    /// Always a fresh load rather than WebKit's reload(), which does nothing when
    /// the first navigation failed and left no back-forward entry to reload. The
    /// cache is passed over: it can hold the very error being retried.
    private func request(_ url: URL) {
        webView?.load(URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData))
    }

    func hide() {
        guard let window, isPresented else { return }
        isPresented = false
        window.orderOut(nil)
        onVisibilityChange?(false)
    }

    func zoomIn() { setZoom(currentZoom + (zoom?.step ?? 0)) }
    func zoomOut() { setZoom(currentZoom - (zoom?.step ?? 0)) }
    func actualSize() { setZoom(1) }

    private var currentZoom: CGFloat { webView?.pageZoom ?? 1 }

    private func setZoom(_ value: CGFloat) {
        guard let zoom else { return }
        webView?.pageZoom = Swift.min(Swift.max(value, zoom.min), zoom.max)
    }

    private func present(_ window: NSWindow) {
        isPresented = true
        // Announced before activating: the app has to be .regular already, or
        // the activation lands on an app with no Dock tile.
        onVisibilityChange?(true)
        NSApp.activate(ignoringOtherApps: true)
        // orderOut does not clear the miniaturized flag, so a window minimized
        // when it was hidden arrives here still miniaturized with no tile to
        // restore it from.
        if window.isMiniaturized { window.deminiaturize(nil) }
        window.makeKeyAndOrderFront(nil)
    }

    // MARK: - NSWindowDelegate

    func windowShouldClose(_ sender: NSWindow) -> Bool {
        hide()
        return false
    }

    // MARK: - WKUIDelegate

    /// The app has one window, and following the link in it would lose the page,
    /// so a link that asks for another goes to the browser.
    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                 for navigationAction: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = navigationAction.request.url, let scheme = url.scheme?.lowercased(),
           ["http", "https", "mailto"].contains(scheme) {
            openInBrowser(url)
        }
        return nil
    }

    // MARK: - WKNavigationDelegate

    func webView(_ webView: WKWebView, didStartProvisionalNavigation navigation: WKNavigation!) {
        answeredError = false
    }

    /// WebKit renders a 503's body like any page, so only the status says that
    /// it is not one. The policy is the one WebKit applies without this method.
    func webView(_ webView: WKWebView, decidePolicyFor navigationResponse: WKNavigationResponse,
                 decisionHandler: @escaping (WKNavigationResponsePolicy) -> Void) {
        if navigationResponse.isForMainFrame, let http = navigationResponse.response as? HTTPURLResponse {
            answeredError = !(200..<300).contains(http.statusCode)
        }
        decisionHandler(navigationResponse.canShowMIMEType ? .allow : .cancel)
    }

    func webView(_ webView: WKWebView, didCommit navigation: WKNavigation!) {
        pageFailed = answeredError
    }

    func webView(_ webView: WKWebView, didFail navigation: WKNavigation!, withError error: Swift.Error) {
        // One stopped partway stays as didCommit judged it.
        if !isCancellation(error) { pageFailed = true }
    }

    func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Swift.Error) {
        if !isCancellation(error) { pageFailed = true }
    }

    /// Whether a navigation ended because it was canceled, or turned into
    /// something other than a page, such as a link to a download (WebKit's 102,
    /// which has no public name). Neither says anything about what is shown.
    private func isCancellation(_ error: Swift.Error) -> Bool {
        let error = error as NSError
        return error.domain == NSURLErrorDomain && error.code == NSURLErrorCancelled
            || error.domain == "WebKitErrorDomain" && error.code == 102
    }
}

/// Rebuilds the mirrored menu from the last poll every time it opens, and redraws
/// it when one lands while it is open, so the menu bar and the status item cannot
/// disagree about what is possible. It
/// leaves shortcuts out: AppKit matches the main menu's all the time, so one
/// here would work with no menu open, and over the window's own.
final class PerchMenuMirror: NSObject, NSMenuDelegate {
    private let nodes: () -> [MenuNode]
    private let gutter: Bool
    private let repoll: () -> Void
    /// The menu, while it is open.
    private weak var open: NSMenu?

    init(nodes: @escaping () -> [MenuNode], gutter: Bool = true, repoll: @escaping () -> Void) {
        self.nodes = nodes
        self.gutter = gutter
        self.repoll = repoll
    }

    func menuNeedsUpdate(_ menu: NSMenu) {
        Draw.menu(nodes(), into: menu, gutter: gutter, shortcuts: false, repoll: repoll)
        open = menu
    }

    func menuDidClose(_ menu: NSMenu) { open = nil }

    /// Called when a poll lands.
    func refresh() {
        guard let open else { return }
        Draw.refresh(nodes(), into: open, gutter: gutter, shortcuts: false, repoll: repoll)
    }
}

/// Everything the main menu can ask the app to do. @objc so NSMenuItem can
/// drive it through target/action, and a protocol so the menu cannot reach past
/// it into the generated Controller.
@objc protocol PerchWindowActions: AnyObject {
    func closeWindow()
    func reloadWindow()
    func zoomIn()
    func zoomOut()
    func actualSize()
    func requestQuit()
}

/// The app's main menu. It only appears while the window is up — an .accessory
/// app owns no menu bar — but it is also what makes Cmd-C work inside the
/// WebView: the Edit items reach WKWebView through the responder chain.
enum PerchMainMenu {
    /// windowsMenu is assigned only after the menu is in place; AppKit ignores
    /// the assignment otherwise and the window list silently never populates.
    static func install(appName: String, canZoom: Bool, mirror: PerchMenuMirror, target: PerchWindowActions) {
        let main = NSMenu()
        main.addItem(appMenuItem(appName, target))
        main.addItem(fileMenuItem(target))
        main.addItem(editMenuItem())
        main.addItem(viewMenuItem(canZoom: canZoom, target))
        main.addItem(mirroredMenuItem(mirror))
        let windowItem = windowMenuItem()
        main.addItem(windowItem)
        NSApp.mainMenu = main
        NSApp.windowsMenu = windowItem.submenu
    }

    private static func appMenuItem(_ name: String, _ target: PerchWindowActions) -> NSMenuItem {
        let menu = NSMenu(title: name)
        menu.addItem(item("About \(name)", #selector(NSApplication.orderFrontStandardAboutPanel(_:)), target: NSApp))
        menu.addItem(.separator())
        menu.addItem(item("Hide \(name)", #selector(NSApplication.hide(_:)), "h", target: NSApp))
        menu.addItem(item("Hide Others", #selector(NSApplication.hideOtherApplications(_:)), "h", [.command, .option], target: NSApp))
        menu.addItem(item("Show All", #selector(NSApplication.unhideAllApplications(_:)), target: NSApp))
        menu.addItem(.separator())
        // Off the standard Cmd-Q: quitting takes the status item and its
        // polling with it, which is not what Cmd-Q usually costs. Not on
        // Shift-Cmd-Q either — the Apple menu reserves that for Log Out and
        // swallows it before the app's item ever sees the key.
        menu.addItem(item("Quit \(name)", #selector(PerchWindowActions.requestQuit), "q", [.command, .option], target: target))
        return holder(menu)
    }

    private static func fileMenuItem(_ target: PerchWindowActions) -> NSMenuItem {
        let menu = NSMenu(title: "File")
        // No target: it closes the window under the keyboard, which can be the
        // About panel. PerchWebWindow answers it by hiding.
        menu.addItem(item("Close", #selector(NSWindow.performClose(_:)), "w"))
        // Cmd-Q is muscle memory. Binding it visibly to "close the window" is
        // safer than leaving it on Quit and kinder than swallowing it.
        menu.addItem(item("Close Window", #selector(PerchWindowActions.closeWindow), "q", target: target))
        return holder(menu)
    }

    /// Standard selectors with no target: AppKit walks the responder chain to
    /// WKWebView, which implements all of them. Wiring this menu is the whole
    /// fix for copy and paste in the window.
    private static func editMenuItem() -> NSMenuItem {
        let menu = NSMenu(title: "Edit")
        menu.addItem(item("Undo", Selector(("undo:")), "z"))
        menu.addItem(item("Redo", Selector(("redo:")), "z", [.command, .shift]))
        menu.addItem(.separator())
        menu.addItem(item("Cut", #selector(NSText.cut(_:)), "x"))
        menu.addItem(item("Copy", #selector(NSText.copy(_:)), "c"))
        menu.addItem(item("Paste", #selector(NSText.paste(_:)), "v"))
        menu.addItem(.separator())
        menu.addItem(item("Select All", #selector(NSText.selectAll(_:)), "a"))
        return holder(menu)
    }

    private static func viewMenuItem(canZoom: Bool, _ target: PerchWindowActions) -> NSMenuItem {
        let menu = NSMenu(title: "View")
        menu.addItem(item("Reload", #selector(PerchWindowActions.reloadWindow), "r", target: target))
        if canZoom {
            menu.addItem(.separator())
            menu.addItem(item("Actual Size", #selector(PerchWindowActions.actualSize), "0", target: target))
            menu.addItem(item("Zoom In", #selector(PerchWindowActions.zoomIn), "+", target: target))
            menu.addItem(item("Zoom Out", #selector(PerchWindowActions.zoomOut), "-", target: target))
        }
        return holder(menu)
    }

    /// The status item's own menu, in the menu bar. One declaration drives
    /// both, so the two cannot disagree about what is currently possible.
    ///
    /// Titled Status rather than the app's name, which the App menu already
    /// carries: two menus with one name is a menu bar you cannot read.
    private static func mirroredMenuItem(_ mirror: PerchMenuMirror) -> NSMenuItem {
        let menu = NSMenu(title: "Status")
        menu.delegate = mirror
        let item = NSMenuItem()
        item.title = "Status"
        item.submenu = menu
        return item
    }

    private static func windowMenuItem() -> NSMenuItem {
        let menu = NSMenu(title: "Window")
        menu.addItem(item("Minimize", #selector(NSWindow.performMiniaturize(_:)), "m"))
        menu.addItem(item("Zoom", #selector(NSWindow.performZoom(_:))))
        menu.addItem(.separator())
        menu.addItem(item("Bring All to Front", #selector(NSApplication.arrangeInFront(_:)), target: NSApp))
        return holder(menu)
    }

    /// Top-level menus hang off a titleless item whose submenu carries the
    /// title — the shape AppKit expects of a main menu.
    private static func holder(_ menu: NSMenu) -> NSMenuItem {
        let item = NSMenuItem()
        item.submenu = menu
        return item
    }

    private static func item(_ title: String,
                             _ action: Selector?,
                             _ key: String = "",
                             _ mask: NSEvent.ModifierFlags = .command,
                             target: AnyObject? = nil) -> NSMenuItem {
        let item = NSMenuItem(title: title, action: action, keyEquivalent: key)
        if !key.isEmpty { item.keyEquivalentModifierMask = mask }
        item.target = target
        return item
    }
}
