## Leading underscores can turn valid watch names into invalid Swift type names
- where: internal/backend/swiftappkit/swift/shapes.go:28 (NameStructs)
- scenario: An exists watch named `_2fa` passes the identifier checks and can be selected as `_2fa.ok`. Exported strips the leading underscore, so the emitter writes `struct 2faResult` and reports a successful build even though Swift cannot compile the output. The watch should get a legal generated type name. The same path applies to top-level uses named this way.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/code.go
- size: function
- cause: identifier normalization discards the leading nondigit
- confidence: sure

## Window app names beginning with a multibyte character produce malformed Swift source
- where: internal/backend/swiftappkit/swift/code.go:65 (Exported)
- scenario: An app named `État` declares a window. The schema accepts the name as one path component, and emitWindowMembers uses Exported to derive the window's frame autosave name. Exported uppercases only the first byte and appends the remaining bytes unchanged, leaving a stray UTF-8 continuation byte in the generated Swift string literal. The window should receive a valid Unicode autosave name.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/code.go
- size: line
- cause: capitalization splits a UTF-8 character
- confidence: sure

## Empty object shapes decode nonobjects as list rows
- where: internal/backend/swiftappkit/swift/shapes.go:147 (emitObjects)
- scenario: A watch declares `shape: {jobs: [{}]}` to show the number of job records without declaring their fields. A poll with `{"jobs":[42]}` counts one job and an each loop renders one row. The empty object's decoder accepts the number without checking for an object container. A nonempty object decoder rejects the same element, so the list field falls back to empty.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: empty object decoding skips the keyed container check
- confidence: sure

## Shape fields can shadow the type names used by the generated decoder
- where: internal/backend/swiftappkit/swift/shapes.go:168 (emitObjects)
- scenario: A command emits `{"String":"ready"}` and declares `shape: {String: string}`. Validation accepts the field, then the emitter declares `var String: String` and writes `c.decode(String.self, forKey: .String)` inside its initializer. In that expression the instance member shadows the type name, so the decode call fails to typecheck. The decoder should reference the Swift string metatype regardless of the JSON keys.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: unqualified metatype references in instance context
- confidence: likely

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 4 findings, files read: 3 -->
