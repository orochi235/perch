## A declared JSON key named rawValue generates an invalid Swift enum case
- where: internal/backend/swiftappkit/swift/shapes.go:235 (emitObjects)
- scenario: A JSON watch declares `shape: {rawValue: string}` to display a tool's `{"rawValue":"ready"}` as `{{w.data.rawValue}}`. Validation permits the field and lowering selects it, but the emitter writes `case rawValue` in the String-backed CodingKeys enum. Swift reserves that case name in raw-value enums, so the generated app cannot compile. The case needs a separate Swift identifier with the original JSON key as its explicit raw value.
- evidence: read
- severity: medium
- fix: none outside the cited file
- size: function
- cause: JSON field names reused as raw-value enum case identifiers
- confidence: likely

## Adding a watch shape can redeclare a type used by a Swift action
- where: internal/backend/swiftappkit/swift/shapes.go:44 (NameStructs)
- scenario: A working app defines `enum FeedData` with a static `refresh()` in Sources and calls it through `swift: FeedData.refresh`. Adding an object shape to its `feed` watch makes perch also emit a top-level `struct FeedData`. Both files compile in the same module, so the new shape breaks the existing action's app with an invalid redeclaration. Generated shape types need a namespace reserved for the emitter.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/results.go
- size: design
- cause: generated shape structs share the top-level namespace with authored Swift
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 2 findings, files read: 3 -->
