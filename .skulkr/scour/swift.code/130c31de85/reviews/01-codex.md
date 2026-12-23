## Watch names beginning with an underscore and digit emit invalid Swift type names
- where: internal/backend/swiftappkit/swift/shapes.go:28 (NameStructs)
- scenario: A user names a watch `_1password`, which passes the documented identifier check. Exported strips the leading underscore and NameStructs emits a declaration beginning `struct 1passwordResult`. Swift rejects the generated app. The generated type name must retain a legal leading character. The same failure applies to a use named `_1password`.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/code.go
- size: function
- cause: the type-name conversion drops the legal leading underscore
- confidence: sure

## An underscore-only watch can shadow Foundation.Data throughout the app
- where: internal/backend/swiftappkit/swift/shapes.go:31 (NameStructs)
- scenario: A JSON watch named `__` with `shape: {status: string}` passes CheckName, which rejects only a single underscore. Exported returns the empty string, so Shapes.swift declares `struct Data`. Render.swift then tries `Data(o.out.utf8)` on the generated shape type, and the runtime also uses unqualified Data for captured process output. The generated app fails to compile.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/swift/code.go
- size: function
- cause: an empty PascalCase stem can generate a framework type name
- confidence: sure

## Shape properties can shadow the metatypes used by their decoder
- where: internal/backend/swiftappkit/swift/shapes.go:168 (emitObjects)
- scenario: A watch declares `shape: {String: string}` for an upstream payload such as `{"String":"ready"}`. The generated initializer passes `String.self` to decode, where the instance property named String shadows the type in expression context. The app fails to compile instead of displaying the field. The same problem applies to other referenced types, including generated object types.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unqualified type expressions share scope with user-named properties
- confidence: likely

## Localized app names lose their first character in the window autosave key
- where: internal/backend/swiftappkit/swift/code.go:65 (Exported)
- scenario: For a window app named `État`, Exported uppercases only the first byte of É and copies the remaining continuation byte unchanged. The Swift literal writer preserves those invalid UTF-8 bytes in main.swift. The documented app name is a valid path component and should produce valid Swift and a window autosave key that preserves the name.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: capitalization slices a UTF-8 string by byte
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 4 findings, files read: 3 -->
