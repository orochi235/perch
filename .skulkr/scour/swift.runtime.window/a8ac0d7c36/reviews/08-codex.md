## A second Hotkey in Sources shares the generated shortcut's event identity
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:15 (Hotkey.init)
- scenario: An app declares cmd+shift+space and its hand-written Sources retains a second Hotkey for cmd+shift+k. Both registrations use the same signature and ID on the application event target. The callbacks cannot distinguish the two presses, so the second shortcut either fails registration or routes through the same handler as the first. Each key should invoke its own closure.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/hotkey_test.go
- size: design
- cause: process-wide constant registration identity
- confidence: likely

## A global hotkey can consume the window's documented Close shortcut
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:36 (Hotkey.init), internal/backend/swiftappkit/runtime/window/Window.swift:238 (MainMenu.fileMenuItem)
- scenario: A spec declares app.hotkey: cmd+q and a window. The shortcut passes hotkey parsing and, if the system grants the registration, Carbon consumes Cmd-Q even when the dashboard is focused. It opens the status menu instead of closing the window as the window schema promises. The build should reject this combination or the runtime should resolve the conflict.
- evidence: read
- severity: low
- fix: internal/spec/spec.go
- size: function
- cause: global registration overlaps a generated main-menu shortcut
- confidence: sure

## Canceling a page load after commit causes an unwanted fetch on reopen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))
- scenario: A dashboard streams its initial HTML, displays interactive content, and calls window.stop() after WebKit has committed the successful response but before it finishes loading the document. The committed cancellation goes through didFail, which marks the visible page failed. Closing and reopening then loads the configured URL again and discards the current page state. The schema excludes canceled navigations from reopen retries, and the provisional failure callback already makes that distinction.
- evidence: read
- severity: low
- fix:
- size: function
- cause: cancellation filtering only covers provisional failures
- confidence: likely

## Dashboard links that open a new tab silently do nothing
- where: internal/backend/swiftappkit/runtime/window/Window.swift:63 (WebWindow.show)
- scenario: The configured dashboard renders an ordinary HTTPS documentation link with target="_blank". Clicking it asks WebKit for a new browsing context. The view has no UI delegate to supply one and no navigation handling to open the destination in the browser or the existing window, so the click goes nowhere.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unhandled new browsing context requests
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
