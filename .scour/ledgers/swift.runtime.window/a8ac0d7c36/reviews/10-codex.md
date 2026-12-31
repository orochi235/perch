## Reload before the first window open makes no request
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: Declare a window and a status item action with `window: reload`. Select Reload before ever opening the window. The generated action calls WebWindow.reload() and reports success, but request() skips load because the web view is still nil. The action should fetch the configured URL when no page has been shown, or be unavailable until it can do so.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: reload depends on a lazily created web view
- confidence: sure

## Reload can fetch a pending link while the previous page is still on screen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: Display the dashboard, click a link whose server takes several seconds to send its response, then press Cmd+R before the link commits. WKWebView.url can already reflect the provisional destination, so reload starts another request for the slow link. The schema says Reload fetches the page being shown, which is still the dashboard until commit.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: active navigation URL used as displayed page URL
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 2 findings, files read: 2 -->
