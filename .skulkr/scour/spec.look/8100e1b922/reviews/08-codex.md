## A plain condition written as a hole is rejected when its expression is true
- where: internal/spec/look/badge.go:107 (parseBadge)
- scenario: A menu badge configured as `{text: Ready, plain: "{{true}}", bg: teal}` fails the build. The schema permits a condition hole beside a background, and the runtime already ignores that background when the condition holds. The parser turns this hole into the same string as a bare YAML boolean before enforcing the restriction on the bare form.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go
- size: function
- cause: literal boolean and condition hole share the same intermediate value
- confidence: sure

## A numeric badge label is coerced to text
- where: internal/spec/look/badge.go:87 (parseBadge)
- scenario: `badges: [{text: 443}]` builds and renders a pill labeled 443 despite the badge text field requiring a YAML string. The neighboring symbol field rejects the same numeric scalar through node.String. This input should require quotes.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go
- size: function
- cause: implicit YAML scalar conversion
- confidence: sure

## An explicit null icon color is silently ignored
- where: internal/spec/look/icon.go:120 (checkColor)
- scenario: A menu row with `icon: {symbol: bolt, fg: null}` builds and renders an ordinary template icon. The optional color may be omitted or supplied as a string, but null is neither a color nor a string that can resolve to one. The same happens for null fg or bg on a badge.
- evidence: read
- severity: low
- fix: internal/spec/look/icon.go, internal/spec/look/badge.go
- size: function
- cause: explicit null color decodes to the omitted-color sentinel
- confidence: sure

## A YAML merge supplying an icon's symbol can panic the build
- where: internal/spec/look/icon.go:93 (parseIconName)
- scenario: An app icon written as `{<<: {symbol: tray}}` gives raw.Symbol the value tray through YAML merge decoding, but node.ValueAt only finds direct entries. The call to node.String then dereferences a nil node. A merged icon should be read like its expanded mapping, or refused with a diagnostic.
- evidence: read
- severity: medium
- fix: internal/spec/look/icon.go, internal/spec/node/value.go
- size: function
- cause: decoded values and direct-key lookups disagree on merged keys
- confidence: sure

## An icon with a merged asset and an explicit symbol bypasses the exclusive choice
- where: internal/spec/look/icon.go:86 (parseIconName)
- scenario: A menu icon written as `{<<: {asset: logo}, symbol: tray}` decodes both names. The presence check sees only symbol, and the symbol branch discards logo. The expanded mapping with both keys is rejected, as the merged form should be.
- evidence: read
- severity: low
- fix: internal/spec/look/icon.go, internal/spec/node/value.go
- size: function
- cause: exclusive-choice validation only sees directly written keys
- confidence: sure

## A merged blank status badge bypasses the build error
- where: internal/spec/look/status.go:68 (ParseStatus)
- scenario: A rule written as `{<<: {badge: ""}, dim: true}` builds and shows no badge. Writing the same fields directly fails with a blank-badge error. The presence check misses the merged badge key, and emission skips the decoded empty string.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go, internal/spec/node/value.go
- size: function
- cause: blank check only sees directly written keys
- confidence: sure

## A status badge accepts an unquoted YAML boolean as an expression
- where: internal/spec/look/status.go:62 (ParseStatus)
- scenario: `status: [{badge: false}]` builds and displays the text false. The documented badge field requires a string containing a CEL expression, so the unquoted YAML boolean should fail validation and the quoted form should remain available.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: implicit YAML scalar conversion
- confidence: sure

## Status dim accepts YAML 1.1 boolean spellings that the schema rejects
- where: internal/spec/look/status.go:62 (ParseStatus)
- scenario: `status: [{dim: on}]` builds and dims the status item. yaml.v3 accepts on when decoding directly into Go bool, while the schema requires a boolean and perch's node.Bool rejects the string on. A blank dim similarly decodes as false instead of producing a build error.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: Go bool decoding bypasses strict YAML boolean validation
- confidence: sure

## Tint menu accepts strings and null in a boolean field
- where: internal/spec/look/tint.go:105 (ParseTint)
- scenario: `tint: {color: teal, menu: yes}` builds and enables dropdown tinting, and `menu: null` builds and leaves it off. The documented boolean field should reject both inputs, as node.Bool does elsewhere.
- evidence: read
- severity: low
- fix: internal/spec/look/tint.go
- size: function
- cause: Go bool decoding bypasses strict YAML boolean validation
- confidence: sure

## A plain badge accepts null and legacy boolean strings
- where: internal/spec/look/badge.go:130 (parsePlain)
- scenario: `{text: Ready, plain: null}` builds as a pill, and `{text: Ready, plain: yes}` builds as plain text. The schema allows true, false, or a condition hole. Both examples should produce a build error.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go
- size: function
- cause: permissive YAML boolean decoding runs before condition-hole validation
- confidence: sure

## A YAML octal opacity of one fails as an invalid CEL expression
- where: internal/spec/look/tint.go:162 (ParseTint)
- scenario: `tint: {color: teal, opacity: 0o1}` supplies a valid YAML integer equal to one. ParseTint passes the source spelling to LiteralNumber, whose float and CEL parsers do not recognize YAML octal, then sends it through CEL lowering, which fails. A numeric YAML node should supply its decoded value.
- evidence: read
- severity: low
- fix: internal/spec/look/tint.go
- size: function
- cause: YAML numeric tokens are interpreted as CEL source
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 11 findings, files read: 4 -->
