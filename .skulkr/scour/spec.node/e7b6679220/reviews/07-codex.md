## Merging a symbol into a menu icon crashes the build
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: Give one menu item `icon: &shared {symbol: folder, fg: teal}` and another `icon: {<<: *shared}`. Alias resolution expands the source and Strict decodes the merged symbol into raw.Symbol. ParseIcon then passes ValueAt(n, "symbol") to String, which dereferences nil because the lookup only searches direct keys. The two icons should render alike.
- evidence: read
- severity: medium
- fix: internal/spec/node/alias.go, internal/spec/look/icon.go
- size: design
- cause: raw key lookup and strict decoding use different merge semantics
- confidence: sure

## A null badge inherited through a YAML merge silently disappears
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: Use `status: [{<<: {badge: null}, dim: true}]`. The raw-key check cannot see the merged key and the null decodes to an empty string, so the generated status rule silently lacks its badge. A direct `badge: null` is a build error and merging that same key should produce the same error.

- evidence: read
- severity: low
- fix: internal/spec/node/alias.go, internal/spec/look/status.go
- size: design
- cause: field-presence checks ignore YAML merge keys
- confidence: sure

## YAML numeric spellings are checked and emitted under incompatible grammars
- where: internal/spec/node/number.go:22 (Number)
- scenario: An item with `size: +15` has a YAML numeric scalar and passes the literal range check as 15. Number returns the original spelling to LowerNumber, and CEL has no unary plus, so the build rejects the valid font size. Likewise, an unquoted `size: 020` is the YAML integer 16, but the CEL parser reads it as decimal 20 and the rendered label uses 20 points. Numeric YAML scalars should keep their YAML value through lowering.
- evidence: read
- severity: low
- size: function
- cause: numeric YAML scalars are forwarded as CEL source
- confidence: sure

## Strict decoding silently ignores a null mapping key
- where: internal/spec/node/strict.go:116 (Strict)
- scenario: Add `null: true` to a valid status rule. The YAML node is retained by ResolveAliases, but yaml.v3's mappingStruct decodes keys into a string and skips a null key when that conversion returns false, before KnownFields can reject it. The emitted rule is identical to one without the unknown entry. Unknown keys should be rejected.
- evidence: read
- severity: low
- size: function
- cause: KnownFields only sees keys that decode successfully as strings
- confidence: sure

## An out-of-range HTTP port passes the build checks
- where: internal/spec/node/url.go:12 (CheckHTTPURL)
- scenario: Use `http://localhost:65536/` as a watch URL or window target. Go's URL parser checks that the port spelling contains digits and the hostname check succeeds. The configuration reaches Swift even though no connection can use that TCP port. A statically invalid endpoint should fail at build time.
- evidence: read
- severity: low
- size: function
- cause: host validation checks port syntax without checking its range
- confidence: sure

## Strict decoding accepts null and legacy boolean spellings for status dimming
- where: internal/spec/node/strict.go:116 (Strict)
- scenario: `status: [{dim: null}]` compiles to an undimmed status item and `status: [{dim: "yes"}]` compiles to a dimmed one. yaml.v3 leaves a non-pointer bool at its zero value for null and explicitly coerces YAML 1.1 words when the target is a Go bool, including quoted strings. The schema allows only true and false here, and node.Bool already enforces that distinction for watch.json.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: decoding directly into bool bypasses scalar tag validation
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

<!-- done: 6 findings, files read: 13 -->
