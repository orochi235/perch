## Interpolated quit buttons can display Cancel while quitting the app
- where: internal/backend/swiftappkit/render/quit.go:62 (emitQuit)
- scenario: A quit button with `text: "{{job.out}}"` passes validation. When the command prints `Cancel`, the generated prompt offers two Cancel buttons, and choosing the first runs its action and quits. An empty output likewise creates a blank button. The schema forbids both labels.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/spec/validate.go
- size: function
- cause: label validation checks the template source while the alert uses the interpolated value
- confidence: sure

## A repeated search field can keep text after its target changes
- where: internal/backend/swiftappkit/render/menu.go:291 (field)
- scenario: An `each:` field has a fixed placeholder and runs `[jobs, find, "{{query}}", "{{query == 'all' ? it.name : 'default'}}"]`. Type `all` while the only row is Production, then let a poll replace it with Staging. The renderer gives the runtime only a closure and row labels. `Reuse` calls each closure with the literal `query` to compare actions, so both targets appear to be `default` and the runtime keeps the text. Enter now searches Staging. The schema calls for clearing text when the action it was typed for is gone.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: field identity uses the action produced for one hard-coded input
- confidence: sure

## Swift action hooks emit reserved type names without escaping
- where: internal/backend/swiftappkit/render/menu.go:61 (writeHooks)
- scenario: Define ``enum `extension` { static func refresh() {} }`` in Sources and use `swift: extension.refresh` in the menu. The spec accepts the dotted identifier, but the hook emits `= extension.refresh`, which Swift parses as a declaration keyword. The renderer already has a declaration escape helper and could emit the valid type reference. The same issue affects field hooks.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go
- size: line
- cause: the action target is emitted verbatim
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
