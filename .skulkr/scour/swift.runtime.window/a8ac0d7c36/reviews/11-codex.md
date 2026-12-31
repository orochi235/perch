## Two generated apps can register the same global shortcut
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:41 (Hotkey.init)
- scenario: Launch two generated apps with different bundle IDs and the same `cmd+shift+space` hotkey. Carbon allows different processes to register the same combination with options set to zero, so the second app can report a successful registration and both apps can receive the keystroke. The schema says the second app should run without a shortcut and log the refusal.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: nonexclusive Carbon hotkey registration
- confidence: sure

## Reload can fetch a pending link while the previous page is still on screen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: Open the dashboard, click a link whose server is slow to send headers, and press Cmd-R while the dashboard is still visible. WKWebView.url is the active URL and can already be the provisional destination. Reload starts another request for that destination, although the schema says it fetches the page being shown.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: active URL used in place of committed page URL
- confidence: likely

## Reload turns a displayed form result into a GET request
- where: internal/backend/swiftappkit/runtime/window/Window.swift:103 (WebWindow.request)
- scenario: Submit a dashboard search form that returns its result directly from POST /search, with GET /search returning the blank search form or a 405. With the result on screen, use View > Reload. The new URLRequest defaults to GET and loses the submitted fields, so Reload replaces the result with the form or an error instead of fetching the result page again.
- evidence: read
- severity: low
- fix:
- size: design
- cause: reload retains only the URL
- confidence: sure

## A main-menu shortcut lookup can start live refreshes of a closed Status menu
- where: internal/backend/swiftappkit/runtime/window/Window.swift:217 (MenuMirror.menuNeedsUpdate)
- scenario: With the dashboard in front and Status closed, use a key equivalent that AppKit looks for in the main menu. AppKit can call menuNeedsUpdate to populate menus for shortcut lookup without displaying them. This marks Status open, and no close callback follows that lookup. Each subsequent poll rebuilds and reconciles the closed Status tree until it is actually opened and dismissed, duplicating the work for a large each list during ordinary dashboard use.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window_test.go
- size: function
- cause: menu population treated as menu tracking
- confidence: likely

## Closing the dashboard can leave its About panel visible in accessory mode
- where: internal/backend/swiftappkit/runtime/window/Window.swift:107 (WebWindow.hide)
- scenario: Open the dashboard, open About from the App menu, then use Cmd-Q or a configured window: close item. The generated close action orders out only the dashboard, then demotes and deactivates the app. The About panel can remain visible after the Dock tile and app menu disappear, leaving an app-owned window behind after the dashboard closes.
- evidence: read
- severity: low
- fix:
- size: function
- cause: auxiliary window omitted from dashboard teardown
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 5 findings, files read: 2 -->
