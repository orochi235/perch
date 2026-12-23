## Periodic polling pauses while the status menu is open
- where: internal/backend/swiftappkit/main.go:59 (emitMain)
- scenario: Set a 5s interval and leave the status dropdown open on a changing watch. The scheduled timer is installed in the default run-loop mode, so AppKit's menu tracking mode suspends its ticks. The menu can keep offering an action whose precondition stopped holding while the dropdown was open, even though the emitter has a path to refresh the menu when a poll lands.
- evidence: read
- severity: medium
- size: function
- cause: polling timer registered only in the default run-loop mode
- confidence: likely

## A failed quit-button action leaves watch-driven controls stale
- where: internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)
- scenario: Offer a quit button that runs a command to stop a service. If the command stops it but exits nonzero during a later cleanup step, Quit.should cancels termination and the emitted callback only replies to AppKit. Reopen the status menu before the next interval and it still shows the service as running. Ordinary menu actions request a poll even on failure.
- evidence: read
- severity: medium
- size: line
- cause: canceled asynchronous quit bypasses the action repoll
- confidence: sure

## An open Status mirror keeps the actions from before a completed poll
- where: internal/backend/swiftappkit/main.go:134 (emitPoll)
- scenario: Open the window's Status menu during a pending poll, while it still lists Start for an installed, unloaded agent. If the next result says the agent is loaded and is published while the menu is open, the controller updates its results and refreshes only the status item's NSMenu. The open mirror still offers Start until reopened, even though the same poll removed it from the status-item menu.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: poll completion refreshes only one menu instance
- confidence: likely

## The window's Reload command reports success before any WebView exists
- where: internal/backend/swiftappkit/window.go:68 (emitWindowActions)
- scenario: Declare a dashboard window and a status item with `window: reload`. Select Reload on a fresh launch before selecting Open. The status item is enabled, WebWindow.load skips the request because the WebView is still nil, and Windows.perform reports success. The main menu's Reload entry, by comparison, is disabled when no window is presented.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: status-menu window verbs bypass window availability checks
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
