## An interpolated quit button can masquerade as Cancel
- where: internal/backend/swiftappkit/render/quit.go:62 (emitQuit)
- scenario: Set a quit button's text to `"{{settings.data.quitLabel}}"`, with a string field populated by a settings watch and an action that stops a worker. If the value is `Cancel` or missing, the rendered alert offers a Cancel-labeled or blank button that still stops the worker and quits. The schema reserves Cancel and requires a nonblank label. Validation only checks the template source.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: quit labels are validated before interpolation only
- confidence: sure

## A Swift action cannot name a type declared with an escaped keyword
- where: internal/backend/swiftappkit/render/menu.go:61 (writeHooks)
- scenario: A source file declares an enum named `default` with backticks and a static `refresh()` method. The parser accepts `swift: default.refresh`, but the hook initializer emits the bare keyword `default` as the receiver, and the app fails to compile. The reference must spell the legal Swift identifier with backticks. The field and ordinary hook forms both emit the raw path.
- evidence: read
- severity: low
- fix:
- size: function
- cause: raw Swift action path emitted as source
- confidence: sure

## A repeated field can keep typed text after its action target changes
- where: internal/backend/swiftappkit/render/menu.go:291 (field)
- scenario: An `each:` field labeled Search uses `run: [find-docs, "{{query == 'query' ? 'all' : it.collection}}", "{{query}}"]`. While someone has typed `invoice`, a poll replaces the Finance row with an HR row. The generated field supplies a closure and origin, but no identity for the action's captured collection. Runtime reuse compares the closures only with the literal input `query`, for which both actions target `all`, and keeps the field and its input. Enter now searches HR for the text typed for Finance, although the schema promises to clear the text when the repeated row's action changes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: a single probe input stands in for an action with query-dependent branches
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
