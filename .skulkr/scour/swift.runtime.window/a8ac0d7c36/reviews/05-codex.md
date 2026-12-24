## Two different shortcuts registered through Hotkey can dispatch the same callback
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:15 (Hotkey.init)
- scenario: A generated app registers its YAML shortcut and a Swift source extension retains a second Hotkey with different keys and a different action. Both registrations use the same event signature and ID, so the handler for either instance accepts either event and consumes it. The two shortcuts should dispatch their own actions.
- evidence: read
- severity: low
- fix: none
- size: function
- cause: shared event ID for distinct registrations
- confidence: likely

## Canceling a committed navigation makes reopening discard the visible page
- where: internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))
- scenario: A dashboard's successful HTTP response commits and renders an interactive page while the server is still streaming the rest of the document. The page calls window.stop() during that load, leaving the rendered content in place. The committed-navigation failure callback unconditionally marks the page failed, so closing and reopening loads the initial URL and loses the dashboard state. The schema excludes canceled navigations from reopen retries, but only the provisional failure callback applies that rule.
- evidence: read
- severity: medium
- fix: none
- size: function
- cause: cancellation filtering applies only before commit
- confidence: likely

## Reload and failure recovery can reuse a fresh cached response
- where: internal/backend/swiftappkit/runtime/window/Window.swift:88 (load)
- scenario: A dashboard route returns a cacheable 404 with Cache-Control: max-age=300 during deployment, then starts serving the dashboard. Closing and reopening correctly calls load(), as does View > Reload, but the default URLRequest cache policy permits WebKit to reuse the fresh cached 404 on both paths. A retry or explicit reload should request the current page.
- evidence: read
- severity: medium
- fix: none
- size: line
- cause: retry and reload use the default cache policy
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 3 findings, files read: 2 -->
