## CEL string comparisons and predicates disagree on canonically equivalent spellings
- where: internal/celswift/coerce.go:27 (lowerComparison)
- scenario: A watch declares a string field and returns the decomposed spelling of Café (e followed by U+0301). Comparing it with the precomposed spelling using == succeeds under Swift's canonical equivalence, although the CEL strings have different code points. startsWith() and contains() with that same full spelling return false through the runtime's literal predicates. The ordering operators likewise treat the two spellings as equal.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/calls.go
- size: design
- cause: Swift string equality and ordering used for CEL code-point strings
- confidence: sure

## A bare query hole mangles filenames in open actions
- where: internal/celswift/template.go:21 (LowerURL)
- scenario: A field with open: "~/Documents/{{query}}" accepts "Meeting Notes.pdf". LowerURL produces "~/Documents/Meeting%20Notes.pdf", and Act.open constructs a file URL from that literal path. It attempts to open a file whose name contains %20 instead of the file with a space.
- evidence: read
- severity: medium
- size: function
- cause: query-component escaping applied to filesystem paths
- confidence: sure

## A valid unsigned CEL literal can generate an out-of-range Swift Int
- where: internal/celswift/lower.go:150 (literal)
- scenario: A widget looking for the all-ones unsigned identifier in a JSON list uses 18446744073709551615u in raw.data.ids. Perch accepts the literal as TypeInt and lowerIn emits JSONValue(18446744073709551615), but no UInt64 initializer exists and the integer literal defaults to Int. The generated Swift fails to compile. Perch should reject the unsupported unsigned range during the build that lowers the expression.
- evidence: read
- severity: low
- size: line
- cause: unsigned literal classified as signed without a range check
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->
