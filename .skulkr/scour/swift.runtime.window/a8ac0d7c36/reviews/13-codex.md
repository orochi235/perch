## Reload can fetch a pending link instead of the page on screen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: On a loaded dashboard, follow a link whose server takes several seconds to send headers, then choose View → Reload before it commits. WKWebView.url exposes the active provisional URL during the load, so Reload starts another request for the slow link while the dashboard is still the page on screen. The documented reload target is the page being shown. On an initial load with a slow redirect, the same distinction matters because the fallback should be window.url while there is no committed page.
- evidence: read
- severity: medium
- size: function
- cause: provisional URL used as the displayed URL
- confidence: likely

## Reload turns a displayed form result into a GET
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: Submit an HTML search form that POSTs to /search and renders the results directly, then choose Reload on the results page. The new URLRequest in request(_:) defaults to GET and drops the form body. A POST-only /search returns 405, so Reload replaces the results with an error. Preserving the navigation's method and body, with the usual confirmation for resubmission, would let the user reload that page.
- evidence: read
- severity: medium
- size: design
- cause: reload rebuilds the request from a URL alone
- confidence: sure

## A supported hotkey can steal Minimize on French AZERTY
- where: internal/backend/swiftappkit/runtime/window/Window.swift:331 (MainMenu.windowMenuItem)
- scenario: Configure a window and app.hotkey: 'cmd+;' and use a French AZERTY input source. The parser allows the chord and the emitter registers the physical US semicolon position with Carbon. That position types m on French AZERTY, where AppKit's character-based Command-M invokes Minimize. Carbon consumes the chord globally, so the same physical keys open the status item even when the dashboard has focus.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/hotkey.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/spec/window.go
- size: design
- cause: physical global shortcuts checked against US spellings of character-based menu shortcuts
- confidence: likely

## The app name Status duplicates the mirrored menu title
- where: internal/backend/swiftappkit/runtime/window/Window.swift:320 (MainMenu.mirroredMenuItem)
- scenario: Give a windowed status dashboard the valid app.name Status. MainMenu.install creates the application menu from that name and separately adds the fixed Status title for the mirrored actions. The menu bar displays two Status entries with different commands, defeating the distinction the mirror's title is intended to provide.
- evidence: read
- severity: low
- size: function
- cause: fixed mirror title ignores the app name
- confidence: sure

## An installed window can be blank for a documented HTTP URL
- where: internal/backend/swiftappkit/runtime/window/Window.swift:66 (WebWindow.show)
- scenario: Configure an ordinary cleartext intranet dashboard at http://dashboard.example.com/ and install the app on macOS. The parser accepts the documented HTTP scheme, and WebWindow loads it in WKWebView. The installed bundle's Info.plist supplies no App Transport Security exception for web content, so ATS can reject the cleartext navigation before it commits. The window stays blank and reopening retries the same blocked request instead of showing the permitted dashboard or surfacing an error.
- evidence: read
- severity: medium
- fix: internal/install/plist.go, internal/install/bundle.go
- size: design
- cause: window URL validation and installed WebKit transport policy disagree
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 5 findings, files read: 2 -->
