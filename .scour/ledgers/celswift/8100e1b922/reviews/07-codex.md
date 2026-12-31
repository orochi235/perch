## String comparisons equate different CEL strings
- where: internal/celswift/coerce.go:31 (lowerComparison)
- scenario: A filesystem watch emits a label containing a decomposed accented name. Comparing it with the precomposed spelling in a CEL literal returns true because Swift String equality equates canonically equivalent spellings. CEL equality distinguishes the code-point sequences. Swift ordering likewise treats the strings as equal, and `in` in calls.go uses the same equality for string list membership, even though perch's string predicates match code points.
- evidence: read
- severity: low
- fix: internal/celswift/calls.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: native Swift string comparison
- confidence: sure

## Parenthesizing a field's query bypasses URL encoding
- where: internal/celswift/template.go:23 (LowerURL)
- scenario: A field opens `https://example.com/search?q={{(query)}}`. CEL lowers the parentheses to the same binding used for `{{query}}`, but the exact source-text check skips Act.urlQuery. Typing `a&b=c` creates another query parameter instead of passing a single value.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: source spelling controls query encoding
- confidence: sure

## An unsigned literal outside Swift Int range passes lowering
- where: internal/celswift/lower.go:151 (literal)
- scenario: An author uses a full-width unsigned ID literal in a menu condition such as `watch.data.id == 18446744073709551615u`, with the ID field declared as int. CEL parses the literal as uint, then perch treats it as an Int and emits a decimal literal too large for Swift Int. The expression should be rejected during perch build instead of producing uncompilable Swift.
- evidence: read
- severity: low
- fix:
- size: line
- cause: unsigned literal emitted as signed Int without a range check
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->
