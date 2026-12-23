## The Status mirror keeps stale actions when a poll finishes while it is open
- where: internal/backend/swiftappkit/main.go:134 (emitPoll)
- scenario: Open the window's Status menu while a launchagent watch says the job is loaded, and leave the menu open while an in-flight poll observes that the job stopped. The emitted poll completion updates the status item's menu only. The open Status mirror still offers Stop, which can now fail, until reopened.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: poll completion refreshes only one of the two menus
- confidence: sure

## An open status menu can suspend periodic polling
- where: internal/backend/swiftappkit/main.go:58 (emitMain)
- scenario: With a 5s interval, open the status menu and leave it open while a watched service changes state. The scheduled timer is in the default run-loop mode, so new ticks do not run during AppKit menu tracking. An already-running poll may finish, but subsequent changes wait until tracking ends.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: timer registered in default run-loop mode only
- confidence: likely

## A window reload offered before the first open silently succeeds without loading
- where: internal/backend/swiftappkit/window.go:68 (emitWindowActions)
- scenario: Declare a window and two menu items for Reload and Open. Select Reload immediately after launching the app. The emitted action calls WebWindow.load(), whose optional web view is still nil, and Windows.perform reports success. The offered action should either load the page or be unavailable until a page can be loaded.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: the emitted action assumes the lazily created web view exists
- confidence: sure

## A failed quit-button action leaves the watches stale until the next scheduled poll
- where: internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)
- scenario: With a long poll interval, have a quit button stop a LaunchAgent and let the agent stop externally after the last poll. Choosing the button uses the stale loaded state, bootout fails, and the emitted callback cancels termination without polling. Reopening the menu still shows the agent as loaded even though the schema promises a re-poll after an action finishes.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: the failed-termination callback only replies to AppKit
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
