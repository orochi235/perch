## A poll can erase text the user is typing in an open search field
- where: internal/backend/swiftappkit/main.go:135 (emitPoll)
- scenario: A menu field has placeholder `"Search ({{jobs.data.count}} jobs)"`. While a user types, a poll changes the count. The generated controller refreshes the open menu, and Draw.refresh matches fields by their rendered placeholder. It removes the focused view and inserts an empty replacement, losing the draft and focus. The draft should survive until the menu closes or the user submits it.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: rendered placeholder used as field identity
- confidence: sure

## The open Status mirror keeps actions from an older poll
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open Status from the window's main menu while a launch agent is loaded, then let a poll observe that it stopped. Poll completion updates the status item's menu only. The mirror still offers Stop, and its item invokes the action built before the poll, while the status item offers Start. Both live menus should reflect the latest poll.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: poll refresh wired to only one menu
- confidence: sure

## Periodic polling pauses for the duration of menu tracking
- where: internal/backend/swiftappkit/main.go:59 (emitMain)
- scenario: Set a five-second interval and leave the menu open while typing into a field or inspecting a submenu. The scheduled timer is installed in the default run-loop mode, while AppKit tracks menus in event-tracking mode. Once any in-flight poll finishes, the timer stops driving updates until tracking ends. Status and enabled actions should still update on the configured interval.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go
- size: line
- cause: timer registered only in default run-loop mode
- confidence: likely

## A failed quit-button action leaves the running app on the old snapshot
- where: internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)
- scenario: Configure a quit button to run a shutdown helper that stops a service and then exits nonzero because a cleanup step failed. The alert cancels quitting and the emitted completion only replies to AppKit. The app stays open and can still show the service as running until the periodic timer fires. As with a failed regular menu action, the quit-button action should trigger an immediate poll when the app stays running.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: termination completion bypasses action repoll
- confidence: sure

## Build accepts a dashboard URL with an impossible TCP port
- where: internal/backend/swiftappkit/window.go:26 (emitWindowMembers)
- scenario: Set `window.url: http://localhost:74747/`, a typo in a dashboard port. The Go URL check accepts the scheme, hostname and numeric port syntax, and the emitter passes the string straight through. WebKit cannot connect to that port, so Open Dashboard produces a failed load. Build should flag the invalid port at window.url.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: line
- cause: URL validation omits port range
- confidence: sure

## An HTTP preview cannot show a failed transfer after a 200 response
- where: internal/backend/swiftappkit/preview.go:59 (sampleCall)
- scenario: A server sends HTTP 200 headers and then the connection drops before the response body finishes. The live watcher can return status 200 with ok false, selecting an error rule such as `!health.ok`. The preview accepts status and output only, and its HTTPOutcome initializer derives ok solely from status. A preview of the same outcome therefore selects the success rule, and changing the sample status cannot reproduce rules that also inspect the actual status.
- evidence: read
- severity: low
- fix: internal/preview/preview.go, internal/backend/swiftappkit/runtime/Preview.swift
- size: function
- cause: sample format conflates HTTP status and transport outcome
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 6 findings, files read: 5 -->
