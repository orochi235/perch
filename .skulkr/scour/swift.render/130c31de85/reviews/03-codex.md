## Field rows silently skip indent expression validation
- where: internal/backend/swiftappkit/render/menu.go:208 (field)
- scenario: A row with `field: Search`, `run: [search, "{{query}}"]`, and `indent: missingWatch.level` passes the field parser and builds a search field. The field branch bypasses itemLook, so the unknown watch never reaches LowerNumber. A literal indent is discarded by the same path. The build should reject unsupported field indentation or implement it and validate the expression.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: incomplete field option validation
- confidence: sure

## Failed watches expose JSON data from their failure output
- where: internal/backend/swiftappkit/render/results.go:124 (emitDecode)
- scenario: A JSON run watch prints a valid partial jobs payload and exits 1, or a JSON HTTP watch gets a valid JSON body with HTTP 503. Both initializers copy the failed outcome's status and then decode the body anyway. A row reading that payload can display stale or partial jobs while .ok is false. The watch contract leaves data null for an unshaped watch and at its zero value for a shaped watch on failure.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go
- size: line
- cause: unconditional JSON decoding
- confidence: sure

## Reading a late state recomputes earlier conditions exponentially
- where: internal/backend/swiftappkit/render/states.go:49 (emitStateList)
- scenario: An app with 25 ordered states for command results checks its fallback in a status rule. When all earlier conditions are false, the fallback reads every earlier computed property, each of which in turn rereads every property before it. One fallback read triggers over eight million earlier condition evaluations. Evaluate the ordered conditions once per decision so reaching the fallback takes linear work.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/states.go
- size: design
- cause: recursive recomputation of prior state properties
- confidence: sure

## List-form badge placement rejects documented interpolation
- where: internal/backend/swiftappkit/render/badge.go:29 (itemBadges)
- scenario: An `each:` row sets `at: "{{it.placement}}"` on a list-form badge so a polled value of `start` puts it before the label. The schema says each list-form field takes holes, but parseBadge accepts only literal start or end. The emitter also quotes At as literal Swift text, so accepting the value in the parser alone would still draw the badge after the label.
- evidence: read
- severity: medium
- fix: internal/spec/look/badge.go, internal/backend/swiftappkit/render/badge.go
- size: function
- cause: badge placement treated as a literal enum
- confidence: sure

## A documented digit-bearing watch name emits an invalid Swift type
- where: internal/backend/swiftappkit/render/results.go:10 (emitResultTypes)
- scenario: A watch named `_24h` passes CheckName and can be referenced as `_24h.ok`. Exported strips the leading underscore, and the result emitter declares `struct 24hResult`, which Swift rejects. Generated type names need a valid leading character while preserving the watch's expression name.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: type name derivation drops the identifier's leading underscore
- confidence: sure

## Expression-driven font size can render below the documented minimum
- where: internal/backend/swiftappkit/render/look.go:35 (itemLook)
- scenario: A user maps a compact mode to `size: "settings.data.compact ? 4 : 13"`. The expression passes the numeric check and emits 4 when compact mode is on. The runtime caps positive sizes at 32 and passes 4 to the font constructor, although the documented positive range starts at 6.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/menu/Look.swift
- size: line
- cause: missing lower clamp for positive sizes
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

<!-- done: 6 findings, files read: 8 -->
