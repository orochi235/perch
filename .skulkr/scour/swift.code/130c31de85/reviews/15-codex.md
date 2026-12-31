## Adding a shape can break a working Swift action whose type is named CodingKey
- where: internal/backend/swiftappkit/swift/shapes.go:280 (emitObjects)
- scenario: A working action `swift: CodingKey.show` backed by `enum CodingKey { static func show() {} }` adds a watch with `json: true` and `shape: {name: string}`. The emitted key enum inherits from unqualified `CodingKey`, which now resolves to the app's enum instead of the Swift protocol. `perch build` emits the files and `run` or `install` then fails to compile. Empty object shapes have the same problem at line 267.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: line
- cause: unqualified standard-library protocol
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
