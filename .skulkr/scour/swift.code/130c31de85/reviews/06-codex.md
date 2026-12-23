## A shape field named rawValue conflicts with its generated raw-value enum
- where: internal/backend/swiftappkit/swift/shapes.go:232 (emitObjects)
- scenario: A JSON watch declares `shape: {rawValue: string}` for a command that prints `{"rawValue":"ready"}`. The field passes identifier validation, but perch emits `case rawValue` in the String-backed CodingKeys enum, where Swift reserves that name for the synthesized raw-value property. The app should compile and expose the JSON field as declared.
- evidence: read
- severity: medium
- fix: none
- size: function
- cause: JSON field names reused as Swift raw-value enum case names
- confidence: likely

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
