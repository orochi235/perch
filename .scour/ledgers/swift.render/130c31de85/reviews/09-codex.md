## A templated quit button can say Cancel and still quit the app
- where: internal/backend/swiftappkit/render/quit.go:62 (emitQuit)
- scenario: Set a quit button's text to `{{settings.out}}` and have the settings command return `Cancel` or an empty string. Spec validation checks the literal template, then emitQuit inserts the evaluated label into a QuitChoice without checking it. The alert displays a quit choice marked Cancel or a blank choice alongside the real Cancel. Clicking the mislabeled choice terminates the app or runs its pre-quit action. The schema reserves Cancel for dismissing the prompt and forbids blank quit choices.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/spec/validate.go
- size: function
- cause: label validation happens before interpolation
- confidence: sure

## Zero-argument Swift actions reject methods callable with default arguments
- where: internal/backend/swiftappkit/render/menu.go:63 (writeHooks)
- scenario: Define `static func refresh(force: Bool = false)` in Sources and use `swift: Actions.refresh` on a regular menu item or a quit button. A Swift call to `Actions.refresh()` is valid, but the generated `() -> Void` binding references the method directly, where it has type `(Bool) -> Void`. The app fails to compile instead of calling the method with its default. The field variant already emits a closure containing a call, so a field handler with an extra defaulted parameter works.
- evidence: read
- severity: low
- fix:
- size: line
- cause: function reference drops default arguments
- confidence: sure

## A repeated search field can retain text after its action changes
- where: internal/backend/swiftappkit/render/menu.go:291 (field)
- scenario: Repeat a field over a watch's shaped list of jobs with a constant placeholder and `run: [jobs, find, "{{query}}", "{{query == 'query' ? 'all' : it.id}}"]`. While someone types `build` for job A, a poll replaces A with job B. The generated field carries only an action closure and its origin. The runtime probes both closures with the fixed string `query` and sees identical argv, so it reuses the field and replaces its closure. Enter now runs the search for B. The field contract says to clear the text when no row still performs the action it was typed for.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: action identity inferred from a single synthetic query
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
