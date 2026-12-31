## A declared boolean is accepted as badge text
- where: internal/backend/swiftappkit/render/badge.go:67 (badgesFromExpr)
- scenario: A watch declares `badges: [{text: bool}]`, and a menu item uses `badges: w.data.badges`. A poll containing `{"badges":[{"text":false}]}` draws a pill labeled “false”. The schema defines text and explicitly also permits numbers in a declared badge shape, so the build should flag the boolean field.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/badge_test.go
- size: line
- cause: badge text uses the general interpolation coercion
- confidence: sure

## A hand-written type named MainActor breaks otherwise valid Swift actions
- where: internal/backend/swiftappkit/render/menu.go:72 (writeHooks)
- scenario: A project defines `enum MainActor { static func show() {} }` in Sources and uses `swift: MainActor.show`. That action follows the documented calling convention, but the generated hook tries to call `assumeIsolated` on the project's enum. Both ordinary menu hooks and field hooks should resolve the isolation wrapper to Swift's actor and the action target to the project's type.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/swift_action_test.go
- size: line
- cause: the generated isolation wrapper uses an unqualified type name
- confidence: sure

## A global hotkey can swallow a menu item's shortcut on another keyboard layout
- where: internal/backend/swiftappkit/render/look.go:98 (keyCombo)
- scenario: With a German keyboard layout, set `app.hotkey: cmd+y` and give an action `key: cmd+z` in an app without a window. Both name the same physical keystroke. The spec compares the two YAML names, the renderer emits the menu shortcut as a character, and the global Carbon hotkey consumes that key while the menu is open. The advertised menu shortcut should remain usable when the layout causes this conflict.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/hotkey.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/runtime/window/WindowHotkey.swift
- size: design
- cause: layout-aware conflict checking excludes status-menu shortcuts
- confidence: sure

## A click target whose label is a constant empty interpolation passes the build
- where: internal/backend/swiftappkit/render/menu.go:234 (body)
- scenario: Use `text: "{{''}}"` on an item with a `run:` action and no icon, badges or subtitle. Spec validation treats the interpolation as visible text, then the renderer emits an empty title with an action, independent of any poll. The schema requires a build error for a blank click target.
- evidence: read
- severity: low
- fix: internal/celswift/template.go
- size: function
- cause: visibility is checked on the template source before constant interpolation
- confidence: sure

## Files read

internal/backend/swiftappkit/render/badge.go
internal/backend/swiftappkit/render/face.go
internal/backend/swiftappkit/render/look.go
internal/backend/swiftappkit/render/menu.go
internal/backend/swiftappkit/render/quit.go
internal/backend/swiftappkit/render/render.go
internal/backend/swiftappkit/render/results.go
internal/backend/swiftappkit/render/states.go

<!-- done: 4 findings, files read: 8 -->
