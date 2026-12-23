## A plain badge condition written as a hole can wrongly reject a background
- where: internal/spec/look/badge.go:107 (parseBadge)
- scenario: Use `{text: Ready, plain: "{{true}}", bg: green}` while developing a row whose compact mode will later depend on watch data. The schema allows a background beside a condition hole and says it is hidden while the condition holds. Parsing strips the hole and rejects the background as if the author wrote the YAML boolean `plain: true`.
- evidence: read
- severity: low
- fix: internal/spec/badge_test.go
- size: function
- cause: a boolean literal and a condition hole share the same parsed string
- confidence: sure

## A null plain setting silently becomes a pill
- where: internal/spec/look/badge.go:130 (parsePlain)
- scenario: Write `{text: Ready, plain: null}` or leave the value after `plain:` blank. YAML decoding succeeds without setting the Go boolean, so the build emits a pill. The schema requires a boolean or a condition hole when the key is present.
- evidence: read
- severity: low
- fix: internal/spec/badge_test.go
- size: function
- cause: permissive YAML decode into a zero-valued boolean
- confidence: sure

## A symbol inherited through a YAML merge can panic the build
- where: internal/spec/look/icon.go:93 (parseIconName)
- scenario: Set a menu item's icon to `{<<: {symbol: folder}}`. Strict decoding populates the symbol from the merge, but the subsequent `node.ValueAt` only sees direct keys and returns nil. `node.String` dereferences that nil. The merged symbol should build and draw like a directly written one.
- evidence: read
- severity: medium
- fix: internal/spec/node/value.go, internal/spec/icon_test.go
- size: function
- cause: decoded fields and raw key lookup use different merge semantics
- confidence: sure

## A merged asset is silently discarded when an icon also names a symbol
- where: internal/spec/look/icon.go:86 (parseIconName)
- scenario: Set a menu item's icon to `{<<: {asset: old-logo}, symbol: folder}` while switching shared appearance settings to a symbol. The decoded mapping has both fields, but the check sees only the directly written symbol. The build draws the symbol and never checks the asset, even though the same two fields written directly yield an error.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go, internal/spec/icon_test.go
- size: function
- cause: mutual exclusion uses direct key presence instead of effective key presence
- confidence: sure

## A blank badge inherited through a YAML merge bypasses the status rule's error
- where: internal/spec/look/status.go:68 (ParseStatus)
- scenario: Use `status: [{<<: {badge: null}, dim: true}]`. Strict decoding leaves the badge empty, the blank check misses the merged key, and Swift generation omits the badge. Writing the effective mapping directly is a build error, which catches an accidentally cleared expression.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go, internal/spec/status_test.go
- size: function
- cause: blank checking ignores values inherited through YAML merge
- confidence: sure

## A blank dim setting silently leaves the status item at normal brightness
- where: internal/spec/look/status.go:38 (rawStatusRule)
- scenario: Leave `dim:` blank on a rule while adding a dim state. YAML decoding leaves the boolean false and Swift generation emits no dimming. A written dim setting must give true or false.
- evidence: read
- severity: low
- fix: internal/spec/status_test.go
- size: function
- cause: decoding an optional boolean into a non-present-aware field
- confidence: sure

## A blank menu tint setting silently leaves the dropdown untinted
- where: internal/spec/look/tint.go:88 (rawTint)
- scenario: Write `tint: {color: teal, style: chip, menu: null}`. The decoder leaves `Menu` false and Swift gets `menu: false`, so only the status chip is tinted. The supplied menu flag has no boolean value and should fail the build.
- evidence: read
- severity: low
- fix: internal/spec/tint_test.go
- size: function
- cause: decoding an optional boolean into a non-present-aware field
- confidence: sure

## Tint opacity rejects valid YAML numbers written in binary
- where: internal/spec/look/tint.go:163 (ParseTint)
- scenario: Write `opacity: 0b1` in a tint mapping. YAML resolves it as integer one, which is in the allowed range. The parser discards the numeric tag and hands the spelling to the CEL path after literal detection fails, so Swift generation rejects it instead of using full opacity.
- evidence: read
- severity: low
- fix: internal/spec/tint_test.go
- size: function
- cause: YAML numbers are interpreted from their spelling as Go floats or CEL
- confidence: sure

## Files read
internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 8 findings, files read: 4 -->
