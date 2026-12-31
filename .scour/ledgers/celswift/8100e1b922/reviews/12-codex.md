## Mixed numeric comparisons change thresholds when the literal gains a decimal point
- where: internal/celswift/coerce.go:21 (lowerComparison)
- scenario: An unshaped watch reads a metric from a JSON API that serializes decimals as strings, such as `{"load":"2.6"}`. A condition `w.data.load > 2` is false because the emitted `JSONValue.order(Int)` parses the string with `Int("2.6")` and substitutes zero. Changing the threshold to the same value written as `2.0` makes the condition true through `asDouble`. Equivalent numeric thresholds should test the same value.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: separate integer and double coercion paths for the same dynamic operand
- confidence: sure

## A missing untyped count compares equal to zero but is absent from a list containing zero
- where: internal/celswift/coerce.go:21 (lowerComparison)
- scenario: An unshaped JSON watch returns `{"quietCounts":[0]}` while the count is unavailable. A guard `w.data.count == 0` is true because lookup returns null and `order(Int)` reads null as zero. The equivalent one-value guard `w.data.count in w.data.quietCounts` is false because membership compares null with a JSON number. An unavailable count should give the same answer in these two guards.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: mixed equality substitutes a numeric default that membership does not substitute
- confidence: sure

## Repeated query holes can make a dynamic open target grow exponentially
- where: internal/celswift/template.go:40 (LowerURL)
- scenario: A search field starts its target with `{{settings.data.searchURL}}` and copies `{{query}}` into multiple URL parameters for a search endpoint. Each encoded query hole embeds the entire Swift interpolation emitted so far as its `after:` argument. Twenty query parameters can produce tens of megabytes of Swift from one menu item, with exponential generation and compilation costs. Scheme detection should use a prefix evaluated once and reuse its result.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: each query interpolation recursively copies all preceding interpolations
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->
