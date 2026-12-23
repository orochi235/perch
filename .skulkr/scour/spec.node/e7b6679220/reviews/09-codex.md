## An icon whose symbol is inherited through a YAML merge crashes the build
- where: internal/spec/node/value.go:9 (ValueAt)
- scenario: Use `icon: {<<: {symbol: tray}, fg: red}` on a menu item. Strict decoding sees the merged symbol, but the presence check sees only the explicit fg and rejects the valid colored symbol. Remove fg and the symbol branch passes a nil result from ValueAt into String, which dereferences it. Both forms should read the inherited symbol.
- evidence: read
- severity: medium
- fix: internal/spec/look/icon.go
- size: function
- cause: raw presence lookup ignores YAML merges applied by strict decoding
- confidence: sure

## A blank badge inherited through a YAML merge is silently omitted
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: Write a final status rule as `{<<: {badge: null}, dim: true}`. The badge decodes to an empty string and ValueAt misses it, so emission dims the icon and omits the badge. The same rule with a directly written null badge fails validation. Both should report the blank expression.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: presence check reads a different mapping from strict decoding
- confidence: sure

## YAML numeric spellings pass range validation and then fail CEL lowering
- where: internal/spec/node/number.go:22 (Number)
- scenario: Set a menu row's `size: 1_6` or `size: 16.`. Both are YAML numbers in range, and LiteralNumber recognizes both as 16 through strconv.ParseFloat. Number then returns the original spelling, which CEL's lexer cannot parse as a complete numeric literal. These numeric YAML values should reach the renderer as 16.
- evidence: read
- severity: low
- fix: internal/spec/node/number.go
- size: function
- cause: validated literal spelling is passed to a different numeric grammar
- confidence: sure

## Boolean YAML conditions bypass the required string type
- where: internal/spec/node/condition.go:16 (Condition)
- scenario: Write `{text: Ready, when: false}`. Condition accepts the boolean scalar's raw text and CEL compiles it, so the item disappears. The schema and editor require a string and the build should require quoting the expression, as it does for other string fields.
- evidence: read
- severity: low
- fix: internal/spec/node/condition.go
- size: line
- cause: scalar kind check ignores the YAML tag
- confidence: sure

## HTTP validation accepts ports outside the transport range
- where: internal/spec/node/url.go:11 (CheckHTTPURL)
- scenario: Mistype a local dashboard or HTTP watch as `http://localhost:65536/`. Go's URL parser accepts the decimal port text and the host check passes. The generated Swift hands the original URL to WebKit or URLSession, which cannot connect to that port. The build should identify the invalid port.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go, internal/spec/validate.go
- size: function
- cause: URL syntax check omits port range
- confidence: sure

## Files read

internal/spec/node/alias.go
internal/spec/node/argv.go
internal/spec/node/cel.go
internal/spec/node/condition.go
internal/spec/node/document.go
internal/spec/node/hole.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go
internal/spec/node/string.go
internal/spec/node/url.go
internal/spec/node/value.go

<!-- done: 5 findings, files read: 13 -->
