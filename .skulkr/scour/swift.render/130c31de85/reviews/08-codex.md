## A poll can erase a search already being typed or move it to another field
- where: internal/backend/swiftappkit/render/menu.go:226 (menuGen.field)
- scenario: Set a field's placeholder to "Search {{jobs.data.count}} jobs", open the menu and type while the count changes. The renderer supplies only the placeholder and the action to the runtime. Draw.refresh matches fields by placeholder, so it removes the existing field and its typed text when the count changes. With two fields named "Search" and different actions, a poll that hides the first can instead keep the first field and replace its submit callback with the second field's action. Refresh should preserve input for the same field and keep distinct fields' input separate.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: mutable display text used as field identity
- confidence: sure

## A generated local can hide the type named by a Swift action
- where: internal/backend/swiftappkit/render/menu.go:267 (menuGen.action)
- scenario: Define `enum menu { static func reload() {} }` in Sources and write `swift: menu.reload`. The generated renderMenu function declares `var menu: [MenuNode]` and emits `.swift(menu.reload)`, so swiftc looks up reload on the array and rejects the app. The schema permits a static method on this type, and the dotted spelling is documented as avoiding generated-name collisions. The field-action branch also emits the unqualified type name into the same local scope.
- evidence: read
- severity: low
- fix:
- size: design
- cause: unqualified author type references share generated local scope
- confidence: sure

## A failed quit-button action leaves watch results stale until the next scheduled poll
- where: internal/backend/swiftappkit/render/quit.go:49 (emitQuit)
- scenario: Set app.interval to 5m and give a quit button a run command that changes a watched file, then exits nonzero. The quit is canceled, but the next menu opening still uses the old watch result. The emitted choice goes through Quit.should, whose completion only replies to AppKit, while normal menu actions call poll on completion. The action contract calls for an immediate re-poll when an action finishes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go
- size: line
- cause: quit action completion omits the re-poll callback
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

<!-- done: 3 findings, files read: 8 -->
