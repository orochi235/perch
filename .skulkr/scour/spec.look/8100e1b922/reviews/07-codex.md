## A legacy YAML boolean silently changes how a badge is drawn
- where: internal/spec/look/badge.go:130 (parsePlain)
- scenario: A badge with `plain: yes` is accepted by YAML's typed bool decoder and emitted as a plain text run. The schema accepts a boolean or a single condition hole here, so the string should produce a build error.
- evidence: read
- severity: low
- size: line
- cause: coercive boolean decode
- confidence: sure

## An unquoted asset number becomes an asset name
- where: internal/spec/look/icon.go:107 (parseIconName)
- scenario: With `menubar/Icons/42.png` present, `icon: {asset: 42}` builds and draws that file. The asset name should be a string, as enforced for `{symbol: 42}`; the asset branch validates the characters only after YAML has coerced the number to text.
- evidence: read
- severity: low
- size: line
- cause: asset branch skips string type check
- confidence: sure

## Empty color keys are accepted on a status icon
- where: internal/spec/look/icon.go:60 (ParseIcon)
- scenario: `status: [{icon: {symbol: tray, fg: ""}}]` builds and emits a normal template symbol, although `fg` is a menu-icon-only key. The same rule fails when the foreground has a nonempty value. Check whether the key was supplied so a blank value cannot hide a misplaced style.
- evidence: read
- severity: low
- size: function
- cause: key presence inferred from nonempty color
- confidence: sure

## Non-string status badges are lowered as CEL
- where: internal/spec/look/status.go:83 (ParseStatus)
- scenario: `status: [{badge: 0}]` builds and renders a zero beside the icon. The status schema requires an expression string, so the numeric YAML value should produce a build error and the documented `badge: "0"` form should render the zero.
- evidence: read
- severity: low
- size: line
- cause: coercive string decode
- confidence: sure

## Status dimming accepts a blank or legacy YAML boolean
- where: internal/spec/look/status.go:61 (ParseStatus)
- scenario: `status: [{dim: yes}]` dims the icon and `status: [{dim: null}]` silently leaves it undimmed. The schema gives this key two boolean values, so both inputs should fail during the build.
- evidence: read
- severity: low
- size: line
- cause: coercive boolean decode
- confidence: sure

## Menu tint accepts a blank or legacy YAML boolean
- where: internal/spec/look/tint.go:104 (ParseTint)
- scenario: `tint: {color: teal, menu: yes}` enables menu tint, while `menu: null` silently disables it. This boolean option should reject a string or explicit null at build time.
- evidence: read
- severity: low
- size: line
- cause: coercive boolean decode
- confidence: sure

## A badge accepts boolean or numeric text without quotes
- where: internal/spec/look/badge.go:87 (parseBadge)
- scenario: `badges: [{text: false}]` renders a pill labeled “false” because the raw string field coerces the YAML boolean. The badge text schema requires a string, so the unquoted value should produce a build error. The same parser already rejects boolean values in `symbol`.
- evidence: read
- severity: low
- size: line
- cause: coercive string decode
- confidence: sure

## A YAML binary number is rejected as a tint opacity expression
- where: internal/spec/look/tint.go:162 (ParseTint)
- scenario: `tint: {color: teal, opacity: 0b1}` supplies the YAML integer 1, within the documented range. The parser discards the numeric tag and sends the spelling to Go's float parser and then CEL, neither of which accepts a binary integer. The build fails instead of emitting full opacity.
- evidence: read
- severity: low
- size: function
- cause: YAML number treated as expression text
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 8 findings, files read: 4 -->
