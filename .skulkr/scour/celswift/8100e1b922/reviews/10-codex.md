## A field's repeated query holes can grow the Swift source exponentially
- where: internal/celswift/template.go:40 (LowerURL)
- scenario: Use a field whose open target begins with a polled endpoint such as `{{w.data.base}}/search?a={{query}}&b={{query}}`, and extend it with additional parameters carrying the same query. Every query after the endpoint copies the whole previously emitted prefix into its runtime scheme test, including all the earlier copies. A target with twenty such parameters emits over a million copies of the endpoint expression, so a short valid target can stall the build. The runtime scheme check can reuse the accumulated prefix.
- evidence: read
- severity: low
- fix: internal/celswift/template.go
- size: function
- cause: recursive duplication of emitted prefix
- confidence: sure

## Declaring a double shape changes string conversion for the same JSON number
- where: internal/celswift/coerce.go:139 (asString)
- scenario: A JSON watch reports `{"version":2.0}` and a menu item uses `when: 'string(w.data.version) == "2"'`. With no shape the item appears, since the runtime's dynamic conversion renders the number as `2`. Adding the accurate shape `{version: double}` makes the same item disappear, since the emitted Swift `String(Double)` renders it as `2.0`. The same value gets two spellings from `string()`, which also changes interpolated text and action arguments.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: separate formatting rules for declared and dynamic numbers
- confidence: sure

## Files read
internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go
<!-- done: 2 findings, files read: 5 -->
