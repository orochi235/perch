## Dynamic string predicates silently stringify non-string values
- where: internal/celswift/calls.go:133 (textOperand)
- scenario: An unshaped JSON watch prints {"id":123,"label":"job"}. The guard raw.data.id.startsWith("12") matches, while adding a shape declaring id as int makes the same expression a build error. The string-only predicate should require an actual dynamic string or an explicit string() conversion. With a missing ID, "job".contains(raw.data.id) also matches because null becomes the empty string.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: predicate operands use display coercion
- confidence: sure

## Mixed equality can disagree with membership for the same values
- where: internal/celswift/coerce.go:21 (lowerComparison)
- scenario: An unshaped watch prints {"count":"3","counts":["3"]}. raw.data.count == 3 is true because JSONValue.order(Int) parses the string, but 3 in raw.data.counts is false because contains compares JSONValue.int(3) against JSONValue.string("3"). A one-element membership test and equality answer the same scalar match differently. A missing count likewise compares equal to integer zero even though null in a list does not match zero.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/calls.go
- size: design
- cause: mixed comparisons coerce while membership preserves JSON types
- confidence: sure

## String equality can report a match that string predicates reject
- where: internal/celswift/coerce.go:31 (lowerComparison)
- scenario: A watch returns a label with decomposed é (e followed by U+0301), as can happen with filenames. Comparing it against the literal "é" with == succeeds because Swift String equality normalizes canonically, while startsWith("é") and contains("é") both fail because their runtime helpers match the original scalars. CEL equality also distinguishes the two scalar sequences.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/celswift/calls.go
- size: design
- cause: Swift canonical equality mixed with CEL scalar predicates
- confidence: sure

## Parenthesizing a search field query disables percent encoding
- where: internal/celswift/template.go:23 (LowerURL)
- scenario: A search field uses open: "https://example.com/search?q={{(query)}}". The expression resolves to the same binding as {{query}}, but the raw source comparison skips Act.urlQuery. Typing a&b sends q=a plus a separate b parameter instead of sending a&b as the search text. A CEL comment on query in the hole has the same effect.
- evidence: read
- severity: medium
- fix: internal/celswift/lower.go
- size: function
- cause: query recognition by spelling instead of parsed binding
- confidence: sure

## POST interpolation can silently overwrite a static body field
- where: internal/celswift/template.go:47 (LowerJSON)
- scenario: A field posts body: {name: Original, "{{query}}": Replacement}. The two keys survive YAML parsing because their source spellings differ. Entering name emits an object containing two "name" keys, where a last-wins JSON decoder loses Original and a strict decoder rejects the request. The app should detect the collision before sending.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: interpolated member names bypass object uniqueness
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 5 findings, files read: 5 -->
