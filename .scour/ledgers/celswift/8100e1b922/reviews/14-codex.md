## Repeating a query hole in a dynamic URL doubles the generated expression at each repetition
- where: internal/celswift/template.go:40 (LowerURL)
- scenario: A field action uses a watch for the base URL, such as `open: "{{service.data.base}}/search?q={{query}}&title={{query}}&description={{query}}"`. Each query hole copies the entire generated prefix into its own `after:` argument, including copies already made for earlier holes. A filter URL with 16 occurrences generates 65,535 URL-encoding call sites, and evaluating the action target repeatedly rebuilds the same prefixes. The source and evaluation work should grow with the number of holes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: generated interpolation recursively embeds its accumulated prefix
- confidence: sure

## Equality and membership disagree for the same untyped list element
- where: internal/celswift/coerce.go:21 (lowerComparison)
- scenario: An unshaped run watch emits `{"ports":["443"]}`. The condition `443 == raw.data.ports[0]` is true because `JSONValue.order(Int)` parses the string as an integer, but `443 in raw.data.ports` is false because membership wraps 443 and uses JSONValue equality, which does not equate a string and a number. Moving a check for the first port to a membership check hides the item even when the list has exactly that one element. Both checks should use the same equality for that pair.
- evidence: read
- severity: medium
- fix: internal/celswift/calls.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: mixed equality coerces a dynamic value while membership preserves its JSON kind
- confidence: sure

## Adding a double shape changes the text of a whole-valued number
- where: internal/celswift/coerce.go:139 (asString)
- scenario: A JSON watch emits `{"version":2.0}`. The hole `{{ string(w.data.version) }}` gives `2` with no shape. Adding `shape: {version: double}` makes the same hole give `2.0`. An expression such as `string(w.data.version) == "2"` also changes which row it shows. The same numeric value should use a consistent text conversion across the two representations.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: typed numbers use Swift String conversion while dynamic numbers drop the integral decimal suffix
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->
