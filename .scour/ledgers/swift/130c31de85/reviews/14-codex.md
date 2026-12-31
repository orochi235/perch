## A permitted global shortcut can still swallow a window menu command on another keyboard layout
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Give a windowed app `app.hotkey: cmd+j`. The spec accepts it because the window shortcut list has no Command-J. On a standard Dvorak input source, the US J position produces H. The registered physical Command-J takes the keystroke that the window's App menu uses for Command-H, so it opens the status menu in place of hiding the app. The window shortcut protection needs to account for the logical key that the registered physical position produces.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/runtime/window/Window.swift
- size: design
- cause: physical hotkey codes checked against logical menu keys
- confidence: likely

## A global hotkey makes an identical status-menu item shortcut unreachable
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Set `app.hotkey: cmd+shift+r` and give a runnable menu item `key: cmd+shift+r`. The spec accepts both. With the status menu open, Carbon still owns the combination exclusively, so the keystroke cannot reach the item's AppKit key equivalent. The item displays a shortcut that cannot activate it. Perch should reject the combination at build time or let the item take it during tracking.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: exclusive hotkey registration with no status-menu collision check
- confidence: likely

## An installed dashboard can reject an HTTP URL the schema accepts
- where: internal/backend/swiftappkit/window.go:26 (emitWindowMembers)
- scenario: Configure `window.url: http://neverssl.com/` or the fully qualified hostname of an HTTP-only dashboard, then install and choose Open Dashboard. The emitted window uses the URL unchanged in a WKWebView request, while the installed Info.plist has no App Transport Security exception for WebKit. ATS can reject the load before the dashboard is displayed even though the schema accepts HTTP URLs and the build succeeded.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/install/plist.go, internal/install/bundle.go
- size: design
- cause: accepted HTTP window URLs exceed the installed bundle's transport policy
- confidence: likely

## Canceling a status-menu Quit skips the action's immediate poll
- where: internal/backend/swiftappkit/window.go:143 (emitQuitDelegate)
- scenario: Use a one-hour interval, an exists watch, and a Quit prompt. Change the watched file after the initial poll, choose the status-menu Quit action, and click Cancel. The app stays up with the old result until another action or the timer polls. The action contract says to poll when the interaction finishes. The menu's action completion does not run for Quit, and the generated delegate only polls when an asynchronous quit button fails. The built-in Cancel returns terminateCancel directly.
- evidence: read
- severity: low
- fix: none
- size: function
- cause: repoll only attached to deferred termination replies
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
