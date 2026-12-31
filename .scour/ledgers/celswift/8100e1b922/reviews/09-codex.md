## Declared string comparisons collapse distinct CEL strings
- where: internal/celswift/coerce.go:28 (lowerComparison)
- scenario: A shaped watch returns a decomposed "Cafe\u0301". A condition comparing it to the composed CEL literal "Café" matches because Swift String equality treats canonical equivalents as equal. CEL compares the actual code point sequences, so the condition should be false. The same difference affects ordering and declared string-list membership in lowerIn.
- evidence: read
- severity: medium
- fix: internal/celswift/calls.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: Swift canonical equivalence
- confidence: sure

## A missing untyped search term matches every string
- where: internal/celswift/calls.go:135 (textOperand)
- scenario: With an unshaped JSON watch, use a guard such as "'ready'.startsWith(raw.data.prefix)". Before the first poll, or in a response omitting prefix, the missing value is JSONValue.null. textOperand sends it through asString, turning it into the empty string and making the guard true. The string predicate should match an actual empty string but should not match a missing term.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: display fallback reused as predicate input
- confidence: sure

## Parenthesizing the field query disables URL encoding
- where: internal/celswift/template.go:21 (LowerURL)
- scenario: A search field uses open: "https://example.com/search?q={{ (query) }}". CEL parses (query) as the same identifier as query, but the raw source comparison skips Act.urlQuery. Entering "rock&roll" puts an ampersand into the URL's query as a separator. The search text should arrive as one parameter, as it does with {{query}}.
- evidence: read
- severity: medium
- fix: internal/celswift/template.go
- size: function
- cause: query detection uses source spelling
- confidence: sure

## An unsigned literal outside the signed range passes lowering
- where: internal/celswift/lower.go:150 (literal)
- scenario: A condition such as "worker.pid == 9223372036854775808u" is parsed as a valid unsigned CEL literal. Lowering tags it as an int and emits the decimal literal alongside Swift's Int pid. The build emits Swift that fails to compile because the literal overflows Int. Perch should reject the expression during lowering if the unsigned value cannot be represented.
- evidence: read
- severity: low
- fix: internal/celswift/lower.go
- size: line
- cause: unchecked unsigned-to-signed literal lowering
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 4 findings, files read: 5 -->
