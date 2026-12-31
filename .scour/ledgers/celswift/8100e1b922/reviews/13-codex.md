## A dynamic URL prefix makes repeated query holes duplicate the generated source
- where: internal/celswift/template.go:41 (LowerURL)
- scenario: A search field takes its endpoint from `{{config.data.searchURL}}` and uses `{{query}}` in more than one parameter, such as `?q={{query}}&highlight={{query}}`. Each query hole embeds the entire Swift interpolation prefix in its `after:` argument, including all the prefixes embedded by previous query holes. A generated multi-filter URL with many substitutions can make a short YAML value expand into megabytes of Swift and stall the build. A fixed endpoint emits one query conversion per hole.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the accumulated source is copied back into itself at each query hole
- confidence: sure

## Declaring a double shape changes the text emitted for a whole number
- where: internal/celswift/coerce.go:139 (asString)
- scenario: A JSON watch returns `{"version":2.0}` and a row uses `{{string(feed.data.version)}}`. Without a shape the row says `2` through `JSONValue.asString`. Adding the matching `shape: {version: double}` makes the same row say `2.0` through Swift's `String(Double)`. The same change affects interpolated action arguments, for example a request path containing that version.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: shaped and untyped doubles use different text conversions
- confidence: sure

## The schema advertises literals that the lowerer rejects
- where: internal/celswift/lower.go:138 (lower)
- scenario: Following the Expressions section's supported-subset list, an author writes `when: "worker.out in ['ready', 'idle']"`. The build rejects the list literal even though the schema lists literals and `in` and calls out only `null` as unavailable. It needs to specify which literal forms are supported so authors can tell whether this common CEL condition is valid.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: the reference groups scalar and collection literals under one term
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->
