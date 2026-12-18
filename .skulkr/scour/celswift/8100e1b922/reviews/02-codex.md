## Whole-valued double literals become Swift integers
- where: internal/celswift/lower.go:163 (literal)
- scenario: A menu label with `{{1.0}}` is lowered to `String(1)` and displays `1`. A shaped double field holding the same value is passed to Swift's Double initializer for String and displays `1.0`. The literal should retain its declared double type in a hole, a cast, and other contexts where Swift infers the type, such as the overloaded JSONValue initializer for membership.
- evidence: read
- severity: medium
- size: line
- cause: float formatting erases the type of whole-valued literals
- confidence: sure

## A dynamic index can select a list row even when it is missing or fractional
- where: internal/celswift/calls.go:26 (lowerIndex)
- scenario: With a declared string list containing `["first", "second"]` and an untyped watch supplying `raw.data.i`, a missing `i` makes `w.data.labels[raw.data.i]` display `first`, and an `i` of `0.6` displays `second`. The generated `.at(raw.data["i"].asInt)` defaults missing values to zero and rounds fractions. The same indices on an untyped list select no element. An invalid index should yield the declared element's zero value.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: numeric value coercion is reused for array indexing
- confidence: sure

## String size counts graphemes instead of CEL code points
- where: internal/celswift/calls.go:83 (lowerSize)
- scenario: A field containing decomposed `cafe\u0301` has four Swift Characters and five Unicode code points. A guard such as `query.size() > 4` where query is bound, or the equivalent guard on a watch string, evaluates false when CEL string size makes it true. Untyped JSON strings take the runtime `.size` path and have the same discrepancy.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: Swift String.count measures extended grapheme clusters
- confidence: sure

## has() treats a present null-valued JSON key as absent
- where: internal/celswift/lower.go:193 (lowerSelect)
- scenario: An unshaped JSON watch returns `{"completedAt":null}` for an unfinished job. `has(w.data.completedAt)` is false, although that key exists. The lowering selects the value and checks `.exists`, after the JSON subscript has already mapped a missing key to the same `.null` value.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: value nullness substitutes for key presence
- confidence: sure

## A dynamic needle bypasses the scalar-only rule for untyped list membership
- where: internal/celswift/calls.go:66 (lowerIn)
- scenario: With an unshaped JSON watch returning `{"needle":{"id":"a"},"rows":[{"id":"a"}]}`, the guard `w.data.needle in w.data.rows` becomes true. The compiler rejects declared object needles, but an untyped needle passes through to `JSONValue.contains`, which uses synthesized equality and matches objects and arrays too. The schema limits this operation to a single value rather than an object or list.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: the scalar restriction checks only the static type
- confidence: sure

## A comment inside a multiline template hole can hide its closing delimiter
- where: internal/celswift/template.go:131 (holeEnd)
- scenario: In a YAML literal block, a hole with `{{w.ok // watch's health` on one line and `}}` on the next is rejected as an unclosed hole. CEL's lexer skips the comment, but holeEnd interprets the apostrophe as an opening string delimiter and scans past the closing braces.
- evidence: read
- severity: low
- size: function
- cause: the hole scanner does not skip CEL line comments
- confidence: sure

## Consecutive negations get erased before operand types are validated
- where: internal/celswift/lower.go:103 (lowerString)
- scenario: With a shaped int field `w.data.count`, a menu label `{{!!w.data.count}}` builds and displays the count. The CEL parse-only API collapses an even number of consecutive negations before lowerNot can check the operand. Writing the same expression as `!(!w.data.count)` correctly fails because the operand is an int. Both spellings should produce a build error.
- evidence: read
- severity: low
- size: design
- cause: parse-time simplification drops operators before type validation
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 7 findings, files read: 5 -->
