## A status menu opened empty cannot gain items when a poll finishes
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Declare only a Quit item guarded by an exists watch. Open the menu before a poll has found the path. The explicit Quit suppresses the automatic one and the rendered menu has zero items. A subsequent poll that finds the path skips the refresh because the old item count is zero, leaving the menu without the now-available item until it is rebuilt.
- evidence: read
- severity: low
- fix:
- size: line
- cause: item count used as a proxy for menu tracking
- confidence: likely

## The window’s Status menu can keep offering actions after a poll invalidates them
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open the window’s Status menu while a LaunchAgent is loaded, then stop the job from a terminal. A poll that completes while the menu is open updates the status item’s menu alone. The mirrored menu still offers Stop with the old result until the user closes and reopens it.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: poll completion refreshes only the status item’s menu
- confidence: sure

## Periodic polls pause while a menu tracks
- where: internal/backend/swiftappkit/main.go:59 (emitMain)
- scenario: Set a five-second interval and leave a status menu open while a watched file is created. The scheduled timer is registered in the default run-loop mode, so AppKit's menu tracking mode prevents new timer polls for the duration of the interaction. The menu can keep showing the old result until it closes.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: polling timer registered only in the default run-loop mode
- confidence: likely

## A failed quit-button action leaves the app running with the previous poll results
- where: internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)
- scenario: Use a quit button with a run action that changes a watched file and then exits unsuccessfully. The alert appears and quitting is canceled, but the callback only replies to AppKit. With a long app interval, reopening the menu shows the state from before the command until the next tick, despite the documented immediate re-poll after actions.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: quit completion bypasses the action re-poll
- confidence: sure

## The global shortcut can consume the window’s Close Window shortcut
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Declare a window and set the valid app.hotkey cmd+q. If Carbon accepts the registration, pressing Command-Q while the window is active takes the global hotkey path and opens the status menu. The window's Command-Q Close Window item cannot receive that keystroke, despite the fixed window shortcut in the schema.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: global shortcut registration ignores reserved window shortcuts
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 5 findings, files read: 5 -->
