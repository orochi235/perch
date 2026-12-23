## A merged symbol name can crash perch while parsing an icon
- where: internal/spec/look/icon.go:92 (parseIconName)
- scenario: A menu row uses `icon: {<<: {symbol: folder}, fg: teal}` to add a color to a shared icon mapping. Strict YAML decoding fills raw.Symbol, but ValueAt only searches direct keys. The color triggers an erroneous asset diagnostic. With `icon: {<<: {symbol: folder, fg: teal}}` instead, the parser reaches node.String with a nil symbol node and panics. Both should build a colored folder icon.
- evidence: read
- severity: medium
- fix: internal/spec/node/value.go
- size: function
- cause: direct key lookup after merge-aware decoding
- confidence: sure

## A condition hole containing true is rejected beside a badge background
- where: internal/spec/look/badge.go:107 (parseBadge)
- scenario: A row uses `badges: [{text: Ready, plain: "{{true}}", bg: teal}]`. The schema allows a condition hole beside a background and Swift skips the background while the condition holds. parsePlain collapses both a condition hole containing true and a YAML boolean true to the same string, so parseBadge rejects this row before Swift is emitted.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: validation loses the source form of plain
- confidence: sure

## A null plain flag is silently accepted
- where: internal/spec/look/badge.go:130 (parsePlain)
- scenario: A row uses `badges: [{text: Ready, plain: null}]`. YAML decodes null into bool without an error and leaves it false, so the row draws a pill. The schema requires true, false, or one condition hole when plain is written, so the build should flag the missing value.
- evidence: read
- severity: low
- fix:
- size: line
- cause: bool decoding treats null as absent
- confidence: sure

## An unquoted number is accepted as a static asset name
- where: internal/spec/look/icon.go:104 (parseIconName)
- scenario: With a valid menubar/Icons/123.png, `app.icon: {asset: 123}` builds and draws that file. The schema requires an asset name string, and both bare symbols and the mapping's symbol field already reject unquoted numbers. This should flag the wrong type and ask for `"123"`.
- evidence: read
- severity: low
- fix:
- size: line
- cause: asset skips string tag validation
- confidence: sure

## Status symbol mappings bypass the documented icon forms
- where: internal/spec/look/icon.go:58 (ParseIcon)
- scenario: `status: [{icon: {symbol: folder, fg: ""}}]` builds and emits an ordinary folder symbol. The status schema permits a bare symbol or an asset mapping and reserves colored-symbol mappings for menu items. The parser decides whether the mapping is menu-only from its decoded color values, so empty colors bypass the check.
- evidence: read
- severity: low
- fix:
- size: function
- cause: menu-only form checked by color value
- confidence: sure

## Numeric badge labels bypass the required YAML string type
- where: internal/spec/look/badge.go:87 (parseBadge)
- scenario: `badges: [{text: 8080}]` on a server row emits a pill showing 8080. The schema requires a string and should ask the author to quote the port, as it already does for a numeric badge symbol. Decoding straight into rawBadge.Text coerces the YAML number into a string before template lowering.
- evidence: read
- severity: low
- fix:
- size: line
- cause: badge text skips string tag validation
- confidence: sure

## Status badge expressions accept unquoted YAML numbers and booleans
- where: internal/spec/look/status.go:63 (ParseStatus)
- scenario: `status: [{badge: 3}]` emits a status badge reading 3 because strict decoding coerces the YAML integer to CEL source and LowerText stringifies it. The status schema requires a string expression, so perch should prompt for `badge: "3"`.
- evidence: read
- severity: low
- fix:
- size: line
- cause: badge expression decoded directly to string
- confidence: sure

## A null or YAML 1.1 word is accepted as status dim
- where: internal/spec/look/status.go:63 (ParseStatus)
- scenario: `status: [{dim: null}]` builds with the usual undimmed face, and `status: [{dim: "yes"}]` builds a dimmed face through yaml.v3's legacy bool coercion. The field takes a YAML boolean, so either written value should be a build error.
- evidence: read
- severity: low
- fix:
- size: function
- cause: bool decoder used without YAML tag validation
- confidence: sure

## A merged blank status badge is silently dropped
- where: internal/spec/look/status.go:69 (ParseStatus)
- scenario: In `status: [{<<: {badge: ""}, dim: true}]`, strict decoding obtains the empty badge from the merge, but the explicit-blank check only looks for direct keys. The emitter skips the empty Badge and the app shows only the dimmed icon. The build should reject the blank expression just as it does for a directly written badge.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: direct key lookup after merge-aware decoding
- confidence: sure

## A null or YAML 1.1 word is accepted as tint menu
- where: internal/spec/look/tint.go:106 (ParseTint)
- scenario: `tint: {color: teal, menu: null}` builds with no menu tint, and `tint: {color: teal, menu: "yes"}` emits menu tint. The schema requires a YAML boolean and should reject both values before Swift emission.
- evidence: read
- severity: low
- fix:
- size: function
- cause: bool decoder used without YAML tag validation
- confidence: sure

## A merged blank tint style bypasses the explicit-value check
- where: internal/spec/look/tint.go:109 (ParseTint)
- scenario: `tint: {<<: {style: ""}, color: teal}` builds and emits a dot. Strict decoding applies the merge but the blank check cannot see the merged key. Writing the same style directly fails, as the schema permits only named styles when provided.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: direct key lookup after merge-aware decoding
- confidence: sure

## A merged asset is silently discarded when the icon also specifies a symbol
- where: internal/spec/look/icon.go:86 (parseIconName)
- scenario: A menu row uses `icon: {<<: {asset: logo}, symbol: folder}`. Both decoded names are present, but the exclusivity check only sees the directly written symbol and returns it. The emitter draws folder and the asset never reaches static asset validation. The build should reject the two icon sources.
- evidence: read
- severity: medium
- fix: internal/spec/node/value.go
- size: function
- cause: direct key lookup after merge-aware decoding
- confidence: sure

## A merged blank badge position silently defaults to end
- where: internal/spec/look/badge.go:110 (parseBadge)
- scenario: `badges: [{<<: {at: ""}, text: Ready}]` builds and renders the pill after the label. A directly written blank position fails, and the schema only permits start, end, or a template when the field is present.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: direct key lookup after merge-aware decoding
- confidence: sure

## Status when accepts a YAML boolean where the schema requires CEL source text
- where: internal/spec/look/status.go:71 (ParseStatus)
- scenario: `status: [{when: true, dim: true}]` builds and dims the face. Condition returns the boolean node's raw spelling, which the emitter accepts as CEL. The status schema requires a string, so this should prompt for `when: "true"`.
- evidence: read
- severity: low
- fix:
- size: line
- cause: condition scalar tag is unchecked
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 14 findings, files read: 4 -->
