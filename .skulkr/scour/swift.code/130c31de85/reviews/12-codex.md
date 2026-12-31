## A failed shaped watch supplies zero values where the schema promises null
- where: internal/backend/swiftappkit/swift/shapes.go:329 (DataTypeAndZero)
- scenario: A JSON watch with shape `{count: int}` runs a CLI that exits 1. The result initializer skips decoding and retains a default object, so an unguarded `{{job.data.count}}` displays 0. An unshaped watch keeps JSON null on the same path. The schema's watch-failure rule promises null for both, so it gives authors no warning that a shaped watch can display a healthy-looking zero after a failed poll.
- evidence: read
- severity: medium
- fix: docs/schema.md
- size: line
- cause: the documented failure contract omits shaped defaults
- confidence: sure

## A Swift action helper called Decoder breaks generated JSON shape decoding
- where: internal/backend/swiftappkit/swift/shapes.go:284 (emitObjects)
- scenario: Declare `swift: Decoder.refresh` with `enum Decoder { static func refresh() {} }` in Sources, then add a JSON watch with shape `{count: int}`. The action resolves to the app's helper as intended, but the emitted `init(from decoder: Decoder)` resolves to that same enum. It cannot call `container(keyedBy:)` on the helper or satisfy Swift's Decodable initializer. The empty-object branch emits the same unqualified parameter.
- evidence: read
- severity: low
- fix:
- size: line
- cause: unqualified standard-library protocol in generated initializers
- confidence: likely

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 2 findings, files read: 3 -->
