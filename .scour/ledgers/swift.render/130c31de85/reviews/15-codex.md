## A hand-written MainActor helper shadows the actor used to invoke Swift actions
- where: internal/backend/swiftappkit/render/menu.go:72 (writeHooks)
- scenario: Define `enum MainActor { static func refresh() {} }` in `menubar/Sources/` and use `swift: MainActor.refresh` on a menu item. The generated closure resolves both references to the helper, which has no `assumeIsolated`, so the app fails to compile. The action should call the allowed helper type inside the standard concurrency actor's `assumeIsolated`.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go
- size: line
- cause: unqualified concurrency actor name
- confidence: sure

## An action stays clickable when its interpolated label is empty
- where: internal/backend/swiftappkit/render/menu.go:266 (menuGen.body)
- scenario: Use a watch output as the sole label of a row, such as `{text: '{{label.out}}', run: [refresh]}`. `Results()` starts with `out` empty, and a successful poll can also return empty output. The renderer appends an action with an empty title and no icon, badge or subtitle. `tidy` keeps it and `Draw.item` enables it. The row should offer an action only when it has something visible to identify it.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: action visibility checked only against the template source
- confidence: sure

## A declared boolean badge label passes the build
- where: internal/backend/swiftappkit/render/badge.go:67 (badgesFromExpr)
- scenario: Declare `shape: {badges: [{text: bool}]}` and use `badges: w.data.badges` on a menu item. The declared `true` value becomes a badge labeled `true`, because `LowerText` emits `String` for a boolean. The badge-expression contract allows text or a number as the label, so this declared shape should get a build error naming `text`.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/badge.go
- size: line
- cause: general interpolation coercion used for a typed badge label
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
