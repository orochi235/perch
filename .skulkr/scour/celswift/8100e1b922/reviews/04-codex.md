## Integral double literals lose their Swift type
- where: internal/celswift/lower.go:163 (literal)
- scenario: A menu title with `{{1.0}}` emits `String(1)` and displays `1`, while the same value read from a declared double field emits `String` on a Swift `Double` and displays `1.0`. The literal also selects the integer overload in `JSONValue(1)` when used in an untyped membership test. Double literals should retain their type even without a surrounding Swift type annotation.
- evidence: read
- severity: medium
- fix: internal/celswift/dynamic_test.go
- size: line
- cause: shortest float formatting drops the decimal marker
- confidence: sure

## A missing dynamic index selects the first element of a declared list
- where: internal/celswift/calls.go:29 (lowerIndex)
- scenario: A menu renders `{{fleet.data.jobs[selection.data.index].id}}`, where jobs is a declared list and selection is an untyped JSON watch. After selection returns `{}`, `.asInt` changes its missing index to zero and the menu displays the first job's ID. The same missing index on an untyped jobs list returns null. No element was selected, so the declared list should give its blank element instead.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/dynamic_test.go
- size: design
- cause: integer coercion conflates invalid indices with zero
- confidence: sure

## has() treats a present null-valued JSON field as missing
- where: internal/celswift/lower.go:191 (lowerSelect)
- scenario: An unshaped watch returns `{"finishedAt":null}` for a pending task. `has(tasks.data.finishedAt)` is false, exactly as it is for `{}`, even though the first response contains the key. The subscript erases the distinction before the emitted presence test runs.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/dynamic_test.go
- size: function
- cause: presence tested after looking up the value
- confidence: sure

## An untyped object can be a needle in untyped list membership
- where: internal/celswift/calls.go:67 (lowerIn)
- scenario: An unshaped watch returns `{"selected":{"id":"web"},"items":[{"id":"web"}]}`. The guard `w.data.selected in w.data.items` is true because `JSONValue.contains` performs structural equality. The schema says membership in an untyped list looks for a single value and excludes objects and lists. The static kind check cannot enforce that restriction when the needle is itself untyped.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: scalar restriction checked only on declared types
- confidence: sure

## String size counts Swift graphemes instead of CEL code points
- where: internal/celswift/calls.go:83 (lowerSize)
- scenario: A watch returns a contact's decomposed name `Jose\u0301` in a declared string field. A menu title `{{contacts.data.name.size()}}` displays 4. The CEL string length is 5 code points. An untyped JSON string takes the same grapheme-counting path through `JSONValue.size`.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: Swift character count used for CEL string size
- confidence: sure

## CEL line comments can close a template hole prematurely
- where: internal/celswift/template.go:131 (holeEnd)
- scenario: A YAML literal-block menu title starts its hole with `{{ 1 // examples use }} here` and closes it with `}}` on the next line. CEL treats the first braces as comment text. The template scanner takes them as the delimiter, interpolates `1`, and leaves ` here` and the real delimiter in the displayed text.
- evidence: read
- severity: low
- fix: internal/celswift/template_test.go
- size: function
- cause: hole scanner skips string literals but ignores line comments
- confidence: likely

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 6 findings, files read: 5 -->
