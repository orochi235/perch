## Whole-number double literals are emitted as Swift integers
- where: internal/celswift/lower.go:162 (literal)
- scenario: A badge of `string(1.0)` emits `String(1)` and displays `1` instead of the `1.0` produced by stringifying a declared double with the same value. A literal-only double ternary such as `string(w.ok ? 1.0 : 2.0)` likewise becomes an integer ternary when Swift infers the argument type.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: float formatting omits the decimal point without preserving the Swift type
- confidence: sure

## An invalid dynamic index can select a real row from a declared list
- where: internal/celswift/calls.go:29 (lowerIndex)
- scenario: Given declared `jobs: [{name: string}]` and `selected: any`, `w.data.jobs[w.data.selected].name` displays the first job when JSON supplies `selected: null` or `selected: "none"`. The coercion converts either to zero before the bounds check. The equivalent untyped array access selects nothing for those values. Fractional indices also round to real positions in the declared path.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: list indexing uses a defaulting numeric conversion
- confidence: sure

## String predicates accept statically non-string arguments
- where: internal/celswift/calls.go:118 (lowerStringMethod)
- scenario: With `w.code` a run watch's integer exit status, `w.code.startsWith("0")` is accepted and shows the guarded item when the command succeeds. The supported string predicate has no integer receiver overload. Likewise, `w.out.contains(true)` searches for the text "true" instead of rejecting the boolean argument during the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: string predicates reuse display conversion instead of checking operand types
- confidence: sure

## Untyped membership can match an array or object despite the scalar-only rule
- where: internal/celswift/calls.go:66 (lowerIn)
- scenario: A JSON watch returns `{"needle":{"id":"a"},"items":[{"id":"a"}]}`. The condition `raw.data.needle in raw.data.items` evaluates true through synthesized JSONValue equality, although the schema restricts untyped membership to single values. Declaring the needle as an object makes the same expression a build error.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: scalar validation only sees statically declared types
- confidence: sure

## Presence checks on untyped JSON treat explicit null as an absent key
- where: internal/celswift/lower.go:194 (lowerSelect)
- scenario: A JSON watch returns `{"finishedAt":null}` while a job runs. `has(raw.data.finishedAt)` evaluates false just as it does for `{}`, so a condition cannot distinguish a present field from an omitted one. CEL's presence test checks for the key, which is present in the first document.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: presence is tested after the subscript collapses missing keys and null values
- confidence: sure

## String size counts grapheme clusters instead of CEL code points
- where: internal/celswift/calls.go:82 (lowerSize)
- scenario: A watch supplies a decomposed French label ending in e followed by a combining acute accent. `size("Cafe\u0301")` evaluates to 4 through Swift String.count, while CEL counts 5 Unicode code points. The same error occurs for untyped JSON via JSONValue.size.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: Swift String.count counts extended grapheme clusters
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 6 findings, files read: 5 -->
