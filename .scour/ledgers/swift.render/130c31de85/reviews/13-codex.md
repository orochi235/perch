## Interpolated quit labels can impersonate Cancel
- where: internal/backend/swiftappkit/render/quit.go:62 (emitQuit)
- scenario: A button labeled `"{{worker.out}}"` with a stop action passes validation, and a successful poll returning `Cancel` produces two Cancel buttons. Clicking the authored one stops the worker and quits. A poll returning empty output similarly produces a blank quit button. The prompt must keep every quitting button visibly distinct from Cancel.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: validation checks the template source while the renderer forwards the interpolated label unchecked
- confidence: sure

## Repeated fields can retain text after their action changes
- where: internal/backend/swiftappkit/render/menu.go:291 (menuGen.field)
- scenario: A repeated search field stays labeled Search while its backing row changes from project alpha to beta. Its argv contains `"{{query == 'query' ? 'shared' : it.project}}"`, so the action for typed text such as `bugs` changes project. The emitted node gives the runtime only the closure. Reuse samples it with the literal `query`, sees the same argv, and leaves the user's text in place. Enter now searches beta with text typed for alpha. The field should clear when no row still has its action.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/menu/Field.swift, internal/celswift/template.go
- size: design
- cause: action identity sampled at one query value
- confidence: sure

## Swift hooks cannot reach a type declared with an escaped identifier
- where: internal/backend/swiftappkit/render/menu.go:61 (menuGen.writeHooks)
- scenario: A hand-written Swift file declares an enum named `switch` using backticks and gives it a static `show()` method. The menu action `swift: switch.show` passes the dotted-identifier check. Both hook forms emit the type name bare, which Swift parses as a keyword in this position, so the app fails to compile even though the static method exists.
- evidence: read
- severity: low
- fix:
- size: function
- cause: unescaped type identifier at the generated reference site
- confidence: likely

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
