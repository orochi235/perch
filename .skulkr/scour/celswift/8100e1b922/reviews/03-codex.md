## Whole-valued double literals become Swift integers
- where: internal/celswift/lower.go:163 (literal)
- scenario: A menu label of "{{1.0}}" lowers to String(1) and displays 1 instead of the double representation 1.0. The same spelling can select the Int overload of JSONValue when a double literal is used in membership.
- evidence: read
- severity: medium
- fix: internal/celswift/lower.go
- size: line
- cause: compact float formatting drops the decimal marker
- confidence: sure

## Dynamic indexing into a declared list selects real rows for invalid indices
- where: internal/celswift/calls.go:28 (lowerIndex)
- scenario: With shaped names ["alpha","beta"] and an unshaped watch whose index field is missing, names[raw.data.index] calls at(0) and displays alpha. A fractional index such as 0.6 selects beta. The same indices on an unshaped list select nothing. An invalid dynamic index should not select either row.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/dynamic_test.go
- size: function
- cause: list indexing uses a defaulting numeric cast
- confidence: sure

## String sizes count grapheme clusters instead of CEL characters
- where: internal/celswift/calls.go:76 (lowerSize)
- scenario: A field action or menu label using size() on decomposed "café" gets 4 instead of the CEL code-point count 5. The unshaped watch path also uses Swift String.count and gives the same incorrect result.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: Swift count measures extended grapheme clusters
- confidence: sure

## Presence tests treat explicitly null JSON fields as absent
- where: internal/celswift/lower.go:194 (lowerSelect)
- scenario: An unshaped JSON watch returns {"finishedAt":null} for a job that has yet to finish. has(w.data.finishedAt) is false exactly as it is when the key is omitted, although CEL map presence tests should succeed for keys with null values.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: presence is inferred from the subscript result
- confidence: sure

## Mixed comparisons round fractional watch values to integer thresholds
- where: internal/celswift/coerce.go:98 (coerceTo)
- scenario: With an unshaped JSON watch reporting {"load":2.6}, w.data.load >= 3 is true because asInt rounds 2.6 to 3. The same reported load compared with the corresponding untyped JSON threshold of 3 is below the threshold through JSONValue.order.
- evidence: read
- severity: medium
- fix: internal/celswift/coerce.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: comparison reuses a lossy display-oriented numeric conversion
- confidence: sure

## Escaped control characters can become illegal Swift source
- where: internal/celswift/template.go:118 (escapeInterpolated)
- scenario: A menu hole using a CEL string literal with an escaped U+001B, such as a label that compares the escape character against command output, decodes the escape and emits a raw ESC in the Swift string literal. Swift source needs an escape for this ASCII control character, so the generated app can fail to compile.
- evidence: read
- severity: low
- fix: internal/celswift/template.go
- size: function
- cause: the string escaper covers only a few ASCII controls
- confidence: likely

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 6 findings, files read: 5 -->
