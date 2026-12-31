## A watch can generate a type already declared in hand-written Swift
- where: internal/backend/swiftappkit/swift/shapes.go:32 (NameStructs)
- scenario: A project has an existing `JobsResult` struct in `menubar/Sources` that its `Dashboard.show` Swift action uses. Adding a watch named `jobs` emits another module-level `JobsResult`, and the app fails to compile with a redeclaration. The allocator reserves `Dashboard`, the type explicitly named by the action, but has no visibility into the other types in Sources. Generated watch internals should have their own namespace so adding this watch works with the existing helper.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go
- size: design
- cause: generated structs share the user module's top-level namespace
- confidence: sure

## A failed shaped watch renders its scalar zero where the schema promises null
- where: internal/backend/swiftappkit/swift/shapes.go:336 (DataTypeAndZero)
- scenario: A count watch declares `json: true` and `shape: int`. When its command exits nonzero, a row reading `{{count.data}}` displays 0. The schema says a failed watch leaves its data null. The result initializer starts with the emitted zero and skips decoding on failure, so the failed poll looks like a successful zero count to that row.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: the failure contract omits the shaped-data fallback
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go
<!-- done: 2 findings, files read: 3 -->
