## An interpolated Cancel button can quit the app
- where: internal/backend/swiftappkit/render/quit.go:48 (emitQuit)
- scenario: A quit choice labeled `"{{settings.data.quitLabel}}"` passes the source-text check. Before the first poll the label can be blank, and if the watch supplies `Cancel` the alert shows two Cancel buttons. The configured one executes its action and quits. Enforce the quit label restrictions on the resolved text as well.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/spec/validate.go
- size: function
- cause: quit label validation checks only the template source
- confidence: sure

## Invalid color field types in shaped badge lists silently lose their colors
- where: internal/backend/swiftappkit/render/badge.go:60 (badgesFromExpr)
- scenario: A watch shaped as `{badges: [{text: string, bg: int}]}` supplies an integer color and a menu item sets `badges: watch.data.badges`. The build accepts the integer, converts it to a decimal string, and draws an outline when the runtime cannot resolve that string as a color. An expression naming a shaped badge list should check that a declared color field can supply the documented string.
- evidence: read
- severity: low
- size: function
- cause: badge color selectors use general text coercion
- confidence: sure

## A refresh can transfer typed text to a different repeated search action
- where: internal/backend/swiftappkit/render/menu.go:281 (menuGen.field)
- scenario: A repeated search field runs a search across all projects for normal text and searches its own project for ticket queries, using an argument such as `"{{query.startsWith('#') ? it.id : 'all'}}"`. Type `#123` while project A is the only row. A poll removes A and draws B from the same item. The runtime compares both actions using the literal `query`, which produces the same `all` argument, and transfers the draft to B. Enter searches B for ticket 123. The draft should clear because the action for the typed query changed.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: a single probe input identifies a query-dependent action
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
