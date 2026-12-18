## Inline badges reject interpolation in their placement
- where: internal/spec/look/badge.go:97 (parseBadge)
- scenario: An each row uses `badges: [{text: Live, at: "{{it.side}}"}]` with a declared string field that returns `start` or `end`. The build rejects the template as an invalid literal placement, although the schema allows holes in each inline badge field and expression-backed badges can already pass a computed placement to the runtime.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go
- size: function
- cause: placement is validated and emitted only as a literal
- confidence: sure

## Icon colors reject multiline expressions that the template compiler supports
- where: internal/spec/look/icon.go:120 (checkColor)
- scenario: A menu icon's `fg` is a YAML literal block with `{{` on one line, `it.up ? 'green' : 'red'` on the next, and `}}` on the last. LowerTemplate trims the expression and can compile it, but checkColor rejects the input before lowering because the hole pattern cannot cross a newline. Inline badge colors share the same rejection.
- evidence: read
- severity: low
- fix:
- size: function
- cause: color validation uses a different hole grammar from lowering
- confidence: sure

## Asset validation rejects valid holes that contain closing braces in a string
- where: internal/spec/look/icon.go:108 (parseIconName)
- scenario: A menu icon uses `{asset: "{{it.state == '}}' ? 'warning' : 'ready'}}"}`. LowerTemplate understands that the braces inside the CEL string are literal, but asset validation replaces only through that first pair and rejects the remaining expression as invalid filename characters. Splitting a hole across lines in a YAML literal block also fails before lowering.
- evidence: read
- severity: low
- fix: internal/celswift/template.go
- size: function
- cause: asset validation strips holes with a regex instead of the template delimiter rules
- confidence: sure

## Inline badges reject interpolation in plain
- where: internal/spec/look/badge.go:48 (parseBadge)
- scenario: A repeated menu row uses `badges: [{text: "{{it.port}}", plain: "{{it.compact}}"}]` with a declared boolean `compact` field. The documented inline field interpolation fails during YAML decoding into a Go bool. Expression-backed badges already lower a computed boolean for the same runtime field.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/badge.go, internal/schema/schema.go
- size: design
- cause: inline plain stores only a literal boolean
- confidence: sure

## Badge list expressions reject opening braces inside CEL string literals
- where: internal/spec/look/badge.go:60 (ParseBadges)
- scenario: `badges: 'feed.data["{{badges}}"]'` selects a list from an unshaped JSON watch that uses the literal key `{{badges}}`. The parser reports that the expression uses interpolation even though the braces are inside a CEL string and the emitter can lower the dynamic list selection.
- evidence: read
- severity: low
- fix:
- size: function
- cause: delimiter detection ignores CEL string boundaries
- confidence: sure

## A blank status list entry builds as an unconditional rule
- where: internal/spec/look/status.go:58 (ParseStatus)
- scenario: A spec left with a bare `-` under `status:` after an edit supplies a YAML null entry. OutletMark does not claim it and strict decoding into the zero-valued struct succeeds. As the final or only rule it emits an unconditional no-op, although status entries must be mappings or outlets.
- evidence: read
- severity: low
- fix:
- size: line
- cause: rule decoding lacks a mapping-kind check after outlet handling
- confidence: sure

## An explicitly empty status condition becomes a catch-all
- where: internal/spec/look/status.go:70 (ParseStatus)
- scenario: A last rule `{when: "", icon: exclamationmark.triangle}` builds and applies the warning icon whenever no earlier rule matches. The schema gives unconditional matching to an omitted condition. An explicit empty condition should fail expression validation.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: decoding collapses an absent condition and an empty expression
- confidence: sure

## An icon mapping can specify both forms if one value is empty
- where: internal/spec/look/icon.go:87 (parseIconName)
- scenario: A menu item with `icon: {symbol: folder, asset: ""}` builds and displays the folder symbol. Conversely, `{asset: folder, symbol: ""}` builds as an asset when the file exists. Both mappings violate the exclusive icon forms, but the parser silently drops the extra key.
- evidence: read
- severity: low
- fix:
- size: function
- cause: variant exclusivity checks decoded strings instead of key presence
- confidence: sure

## YAML integer opacity can bypass the literal range check
- where: internal/spec/look/tint.go:158 (ParseTint)
- scenario: `tint: {color: teal, opacity: 0x2}` supplies the YAML integer 2. ParseFloat cannot read the integer spelling, so the parser treats it as CEL, whose hexadecimal integer literal lowers to 2. Swift clamps the color to full opacity instead of the build rejecting the out-of-range numeric field as it does for `opacity: 2`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: numeric validation ignores the YAML scalar tag
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 9 findings, files read: 4 -->
