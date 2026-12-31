## A global hotkey can take a status item's own shortcut
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: On a US layout, set app.hotkey to cmd+k and give a status menu action key: cmd+k. Both pass validation. Press Cmd-K to open the menu, then press it again to invoke that row. Carbon owns the keystroke even during menu tracking, and the registered callback only clicks the status button, so the row cannot receive its shortcut. The build should reject the conflicting bindings or the open menu should route the press to its row.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift
- size: design
- cause: permanent registration without status menu shortcut arbitration
- confidence: likely

## A physical hotkey can bypass the window shortcut check on a non-US layout
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Set app.hotkey to "cmd+;" in an app with a window, then use a French AZERTY input source where the US semicolon position types M. The spec check exempts cmd+; because it compares the configured US key name to cmd+m. The generated Carbon registration nevertheless takes the keystroke for the window's character-based Command-M Minimize command. The documented protection for the window's shortcut should hold on this layout too.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/runtime/window/Window.swift
- size: design
- cause: physical hotkey codes checked against character equivalents as if both used US layout
- confidence: likely

## Generated launch bindings can collide with a named Swift action type
- where: internal/backend/swiftappkit/main.go:84 (emitMain)
- scenario: Add an enum named app to menubar/Sources/ with static func showPreferences(), and use swift: app.showPreferences. The parser accepts the dotted target, but the emitted main declares a module-level let app for NSApplication, giving the action type and the application value the same unqualified name. The app build should compile the documented static method call, as it does after renaming the enum to Dash.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unscoped launch bindings in the same module as user action types
- confidence: likely

## Poll results can wait for menu tracking to end
- where: internal/backend/swiftappkit/main.go:131 (emitPoll)
- scenario: While the window is open, a Sources/ hook opens the generated Status submenu with NSMenu.popUp from a DispatchQueue.main block. Keep that menu open while another process removes a file watched by exists: and used as a row's when: guard. The common-mode timer can start a poll, but publishing its result is queued behind the still-running popUp block. The row stays available until the menu closes, when the schema says it should disappear during tracking. TestOpenMenusFollowAPoll invokes the delegate and pumps eventTracking directly, which omits the blocking popUp call.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: poll publication depends on draining the same serial queue that can be blocked by menu tracking
- confidence: sure

## Canceling the quit prompt skips the quit action's post-action poll
- where: internal/backend/swiftappkit/window.go:134 (emitQuitDelegate)
- scenario: Use a one-hour interval, an exists: watch, and a status-menu Quit item with an app.quit prompt. Remove the watched file while the prompt is open and press Cancel. Quit.should returns terminateCancel directly, so the emitted callback never runs, and Act.perform's .quit branch has no completion call. The still-running status item keeps the old result until the regular interval instead of polling when the quit attempt finishes.
- evidence: read
- severity: low
- fix:
- size: line
- cause: synchronous cancellation bypasses the re-poll path
- confidence: sure

## Preview frames carry status badge text that the app drops
- where: internal/backend/swiftappkit/preview.go:49 (emitDriver)
- scenario: Use badge: sample.out and supply a run watch state whose out is a newline, as from the command printf '\n'. The driver sends the raw rendered face to frame, which serializes the newline as a nonempty badge. The site emits a badge span, while the app normalizes that text to an empty string before drawing and displays only the icon.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview serializes the face before applying status badge normalization
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 6 findings, files read: 5 -->
