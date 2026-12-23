## Expression-backed badges silently discard misspelled fields in declared shapes
- where: internal/backend/swiftappkit/render/badge.go:55 (badgesFromExpr)
- scenario: A declared shape gives a badge list element `{text: string, bgg: string}`, and the menu uses that list as its `badges:` expression. The build accepts the misspelled `bg` and emits a badge with no background. The badge record contract should catch the misspelling at build time, as the literal badge mapping does.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: field lowering only visits recognized names and ignores the rest of the declared badge record
- confidence: likely

## LaunchAgent identity is blank while the first poll is pending
- where: internal/backend/swiftappkit/render/results.go:33 (emitResultTypes)
- scenario: A widget has a LaunchAgent watch plus a slow command watch and a menu line such as `Target: {{worker.target}}`. Opening it before the first poll finishes shows an empty target, although the target is determined by the configured label and the GUI domain and needs no poll result. `label`, `plist` and `domain` likewise start empty. The runtime already has the domain and tilde expansion helpers used to construct the documented identity.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: default results omit configured LaunchAgent identity
- confidence: sure

## Generated locals can shadow a documented Swift action target
- where: internal/backend/swiftappkit/render/menu.go:265 (menuGen.action)
- scenario: Define `enum menu { static func reload() {} }` in `menubar/Sources` and use `swift: menu.reload`. The action passes spec validation and names an existing static method, but the generated `renderMenu` resolves `menu.reload` against its local `[MenuNode]` accumulator and fails to compile. The documentation says dotted action names cannot collide with emitted names.
- evidence: read
- severity: low
- fix:
- size: function
- cause: verbatim method references share a scope with generated locals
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
