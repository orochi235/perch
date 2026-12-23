## Adding a watch can redeclare a hand-written Swift action type

- where: internal/backend/swiftappkit/swift/shapes.go:42 (NameStructs)
- scenario: A repo defines `struct BackupResult { static func open() { … } }` in `menubar/Sources/` and references it with `swift: BackupResult.open`. Adding a valid watch named `backup` emits another top-level `struct BackupResult`. The generated files and Sources compile into the same module, so the new watch breaks the existing app with a redeclaration. The schema says dotted Swift actions keep author names clear of emitted names.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go, internal/backend/swiftappkit/main.go
- size: design
- cause: generated result types occupy the same top-level namespace as user types
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
