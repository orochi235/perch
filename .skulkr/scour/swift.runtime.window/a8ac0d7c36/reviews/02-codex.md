## The shortcut handler consumes presses for other Carbon hotkeys in the same app
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:22 (Hotkey.init)
- scenario: A documented Sources lifecycle hook installs a second Carbon shortcut on the application event target for a hand-written feature. Both registrations send the same event kind to that target. Perch's handler never reads the event's hotkey ID and always returns success, so when it sees the other shortcut first it opens the status menu and prevents the other handler from running.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Hotkey.swift
- size: function
- cause: handler ignores the direct object's EventHotKeyID
- confidence: sure

## Closing a minimized window leaves it logically presented
- where: internal/backend/swiftappkit/runtime/window/Window.swift:87 (WebWindow.hide)
- scenario: Open the dashboard, minimize it with Cmd-M, then invoke a status item with window: close. hide calls orderOut and removes the Dock presence, but orderOut preserves isMiniaturized, which isPresented still treats as evidence that the window is open. A repeated close still acts on the supposedly closed window, and the controller's window-action validation still considers it presented.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: physical miniaturization is used as logical presentation after explicit close
- confidence: sure

## A terminated WebKit content process leaves the dashboard blank on reopen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:53 (WebWindow.show)
- scenario: Close a successfully loaded dashboard and leave the app running. If WebKit terminates the retained view's content process under memory pressure, its delegate has a separate process-termination callback, which WebWindow does not implement. Opening the dashboard again presents the dead view without issuing a load, so the user has to invoke Reload manually.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: recovery state tracks navigation failures only
- confidence: likely

## Build accepts window URLs the embedded web view cannot load
- where: internal/backend/swiftappkit/runtime/window/Window.swift:84 (WebWindow.load)
- scenario: Set window.url to an SSH endpoint such as ssh://buildbox.example.com/. Spec validation accepts any parsed URL with a scheme and host, and the emitter passes it through verbatim. Opening the window sends it to an unconfigured WKWebView, which cannot load SSH, and reopening repeats the failure. Build should reject schemes the emitted window cannot handle.
- evidence: read
- severity: medium
- fix: internal/spec/window.go
- size: line
- cause: URL validation never checks runtime scheme support
- confidence: sure

## Actual Size can zoom the page above its actual size
- where: internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)
- scenario: Set zoom to {min: 1.25, max: 2.0, step: 0.1}, which passes validation and is emitted unchanged. The WebView starts at the documented 1.0. Pressing Cmd-0 at that point actually enlarges it to 1.25, and pressing it after Zoom In never restores the launch size.
- evidence: read
- severity: low
- fix: internal/spec/window.go
- size: line
- cause: accepted zoom bounds can exclude the required reset value
- confidence: sure

## File Close hides the dashboard even when the About panel is frontmost
- where: internal/backend/swiftappkit/runtime/window/Window.swift:205 (MainMenu.fileMenuItem)
- scenario: Open the dashboard and choose About from the app menu. With the About panel frontmost, press Cmd-W. The explicitly targeted controller hides the dashboard and demotes the app while leaving the panel itself unclosed. Standard File Close should close the panel under the keyboard.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: line
- cause: Cmd-W bypasses the responder chain
- confidence: sure

## The status menu offers Reload before there is a window to reload
- where: internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)
- scenario: Declare a window and a menu item with window: reload. Immediately after launch the enabled status item can be clicked, but webView is nil until show creates it. The action makes no request and reports success through Windows.perform. The status menu should make Reload unavailable when there is no window, as the generated View menu already does.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: window availability is checked only for main-menu actions
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 7 findings, files read: 2 -->
