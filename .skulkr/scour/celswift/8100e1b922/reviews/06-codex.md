## String equality collapses distinct CEL strings
- where: internal/celswift/coerce.go:32 (lowerComparison)
- scenario: A watch returns a decomposed name with an e followed by U+0301, and a menu guard compares it with the single code point é. Swift String equality returns true for those canonically equivalent sequences. CEL equality distinguishes them, and the same guard can observe the difference through size() or contains().
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: native Swift canonical equality
- confidence: sure

## Declared string-list membership uses canonical equality
- where: internal/celswift/calls.go:61 (lowerIn)
- scenario: With a declared tags: [string] containing one decomposed é, the test `"é" in w.data.tags` reports true. Swift Array.contains uses String equality, which treats the two spellings as equivalent, while CEL membership requires a match to the actual string.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: Swift element equality substituted for CEL equality
- confidence: sure

## Parenthesizing query bypasses percent-encoding in field URLs
- where: internal/celswift/template.go:23 (LowerURL)
- scenario: In a search field's `open: 'https://example.com/search?q={{(query)}}'`, typing `a&b c` places a literal ampersand into the URL, splitting the query. CEL parses `(query)` as the same identifier as `query`, so grouping alone should preserve the documented single-parameter behavior.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: source spelling used in place of parsed identifier
- confidence: sure

## String ordering normalizes text before comparing it
- where: internal/celswift/coerce.go:41 (lowerComparison)
- scenario: For a declared string field holding decomposed é (e followed by U+0301), `w.data.name < "f"` should be true because the first code point is e. The emitted Swift String comparison normalizes the accent and orders é after f. The two-untyped-operand branch also uses Swift String ordering through JSONValue.order.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: normalized string ordering in place of code-point ordering
- confidence: sure

## POST key interpolation can silently replace another property
- where: internal/celswift/template.go:48 (LowerJSON)
- scenario: A search field has a POST body `{"limit":10,"{{query}}":20}` and the user types `limit`. LowerJSON interpolates the key straight into the serialized object and sends two properties named limit. A last-wins receiver drops the configured limit of 10. A JSON object with interpolated keys needs collision handling, such as rejecting the action when the resulting keys repeat.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: key interpolation after object serialization
- confidence: sure

## An unsigned CEL index can produce a Swift integer overflow at compile time
- where: internal/celswift/lower.go:151 (literal)
- scenario: A status badge uses `w.data.items[0xffffffffffffffffu]` to check a list offset reported as the unsigned all-ones sentinel. Lowering treats the unsigned literal as a signed int and emits `.at(18446744073709551615)`. The runtime's index overload requires Swift Int and swiftc rejects that literal. The build should either refuse the out-of-range literal against the CEL expression or lower the legal index to the documented out-of-bounds zero value.
- evidence: read
- severity: low
- fix:
- size: function
- cause: unchecked unsigned-to-signed literal lowering
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 6 findings, files read: 5 -->
