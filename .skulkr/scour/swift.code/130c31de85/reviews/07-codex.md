## A failed watch with a declared shape exposes zero values where the schema promises null
- where: internal/backend/swiftappkit/swift/shapes.go:329 (DataTypeAndZero)
- scenario: Give a JSON run watch a scalar `shape: int` and show `{{count.data}}` in the menu. When the command exits nonzero, the generated result initializes `.data` to 0 and `emitDecode` skips assignment because `o.ok` is false. The menu displays 0, the same value it displays after a successful poll that returns 0. The watch section of the schema says a failed poll leaves `.data` null, with no exception for declared shapes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go, internal/celswift/lower.go
- size: design
- cause: shaped watch results have no representation for absent data
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
