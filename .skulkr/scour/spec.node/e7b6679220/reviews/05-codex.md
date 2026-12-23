## A merged icon symbol panics during spec parsing
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: Use `icon: {<<: {symbol: folder}}` on a menu item. Strict decoding fills the symbol, but ValueAt returns nil for the inherited key, and parseIconName passes that nil to String, which dereferences it. The merged icon should behave like `icon: {symbol: folder}`.
- evidence: read
- severity: medium
- fix: internal/spec/node/string.go, internal/spec/look/icon.go
- size: function
- cause: key lookup ignores YAML merge sources
- confidence: sure

## A valid YAML number can pass the range check and then fail CEL lowering
- where: internal/spec/node/number.go:22 (Number)
- scenario: Write `size: +12` on a menu item. YAML recognizes a number and LiteralNumber accepts 12, but Number returns "+12" unchanged. LowerNumber then parses it as CEL, which lacks unary plus, so perch refuses an in-range numeric size.
- evidence: read
- severity: low
- size: function
- cause: literal validation and lowering use different numeric grammars
- confidence: sure

## HTTP URL validation accepts literal ports outside the TCP port range
- where: internal/spec/node/url.go:10 (CheckHTTPURL)
- scenario: Set a local health watch to `http://localhost:65536/health` after mistyping its port. Go's URL parser accepts the numeric port spelling and CheckHTTPURL finds a scheme and hostname. The build succeeds and the emitted watcher can never reach that endpoint. The invalid literal should fail the build.
- evidence: read
- severity: medium
- size: function
- cause: URL parser checks port syntax without checking its range
- confidence: sure

## A malformed zoom number is diagnosed as needing a mapping
- where: internal/spec/node/strict.go:169 (want)
- scenario: Write `window.zoom.step: [0.1]` as a list inside a window's zoom mapping. Strict decodes the step into a float64 and readable reports "want a mapping, got a list". Changing the list to a mapping still fails because the field actually needs a number.
- evidence: read
- severity: low
- size: line
- cause: missing float64 entry in the diagnostic type table
- confidence: sure

## An unquoted Boolean when condition passes the string-only schema check
- where: internal/spec/node/condition.go:12 (Condition)
- scenario: Write `when: false` on a menu item. The editor schema requires a string, but Condition accepts the YAML Boolean node and returns its text, which lowers to false and hides the row. The build should require the same string as the schema, for example `when: "false"`.
- evidence: read
- severity: low
- size: function
- cause: condition validation checks scalar kind without checking its YAML tag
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
