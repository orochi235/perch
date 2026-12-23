## Generated watch types can collide with types the app already uses
- where: internal/backend/swiftappkit/swift/shapes.go:19 (NameStructs)
- scenario: A watch named `jobs` and a hand-written `JobsResult` model in `menubar/Sources/` are both supported. The emitter declares another module-level `JobsResult`, and the documented combined compilation fails with a redeclaration. An all-underscore watch such as `__` with an object shape independently exposes the same namespace problem without hand-written Swift: its generated `Data` shadows Foundation's `Data` in the JSON decoder and watcher code.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go, internal/backend/swiftappkit/main.go
- size: design
- cause: generated type names share the app's top-level namespace
- confidence: sure

## An empty object shape decodes scalars and arrays as valid objects
- where: internal/backend/swiftappkit/swift/shapes.go:146 (emitObjects)
- scenario: Declare `shape: {workers: [{}]}` and repeat a menu row over `w.data.workers` to show one row per worker. A command response such as `{"workers":[false]}` renders a phantom worker. The empty initializer never asks for a keyed container, so it accepts a boolean as an object. A nonempty object shape rejects the same boolean and the workers field falls back to an empty list.
- evidence: read
- severity: low
- size: line
- cause: empty object decoder skips container validation
- confidence: sure

## Windowed apps with names beginning in non-ASCII emit invalid UTF-8
- where: internal/backend/swiftappkit/swift/code.go:58 (Exported)
- scenario: A windowed app named `État` passes `app.name` validation. The window emitter derives its frame autosave key with `Exported`, which uppercases the first byte separately and appends the rest starting with a stray UTF-8 continuation byte. SwiftString passes that byte through into main.swift. A legal French app name should yield valid Swift and an intact frame autosave key.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go
- size: line
- cause: byte slicing splits the first Unicode character
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 3 findings, files read: 3 -->
