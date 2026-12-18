## A boolean icon value builds as an unknown symbol
- where: internal/spec/look/icon.go:78 (parseIconName)
- scenario: Set app.icon to YAML false → yaml.v3 decodes it into the string "false", which passes the required-icon check and is emitted as an SF Symbol name. AppKit draws no image. The schema takes a symbol name string or an asset mapping, so the boolean should fail the build.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: YAML scalar coercion before icon validation
- confidence: sure

## A blank status list entry becomes an unconditional rule
- where: internal/spec/look/status.go:59 (ParseStatus)
- scenario: Leave a bare dash at the end of status while editing → the null list entry decodes successfully into the zero-valued rawStatusRule and passes the final-rule check. The build should report that the entry must be a rule mapping or an outlet.
- evidence: read
- severity: low
- fix:
- size: line
- cause: rule decoding without a mapping check
- confidence: sure

## Asset icons reject multiline holes that the CEL lowerer accepts
- where: internal/spec/look/icon.go:106 (parseIconName)
- scenario: Write a menu icon asset as a YAML literal block with a line break inside the hole, such as a ternary split after the question mark, and use the strip chomping indicator. The regex leaves the hole intact because dot excludes newlines, so checkAssetName rejects the braces. LowerTemplate accepts the same multiline expression and either branch can produce a valid asset name.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: asset validation uses a different hole grammar from lowering
- confidence: sure

## List-form badge positions cannot use documented holes
- where: internal/spec/look/badge.go:98 (parseBadge)
- scenario: In an each row, write a badge with text "Online" and at: "{{it.live ? 'start' : 'end'}}". The Badges reference says each list-form field takes holes, but the parser rejects the value before CEL lowering. The generated MenuBadge should receive the position selected for each row.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go
- size: function
- cause: list-form position is validated and emitted as a literal only
- confidence: sure

## List-form badge plain styling cannot use documented holes
- where: internal/spec/look/badge.go:48 (rawBadge)
- scenario: In an each row, use a text badge with plain: "{{it.live}}" and omit bg. The Badges reference says each list-form field takes holes, but strict YAML decoding rejects the string as a boolean before lowering. Expression-form badges already lower their plain field as a condition.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go, internal/schema/schema.go
- size: design
- cause: list-form plain is represented only as a YAML boolean
- confidence: sure

## Whitespace around a numeric opacity bypasses the range check
- where: internal/spec/look/tint.go:157 (ParseTint)
- scenario: Write a chip tint with opacity: " 1.5 ". ParseFloat rejects the surrounding whitespace, so the parser stores it as CEL. LowerNumber accepts the numeric expression and the runtime clamps the color to 1. The same out-of-range literal without surrounding spaces correctly fails the build.
- evidence: read
- severity: low
- fix:
- size: line
- cause: range validation parses an untrimmed scalar
- confidence: sure

## An explicitly empty status condition becomes a fallback
- where: internal/spec/look/status.go:70 (ParseStatus)
- scenario: Leave when: "" on the final status rule while editing its condition, with dim: true. The rule dims the item whenever earlier rules miss because rendering treats the empty string as an omitted condition. An explicitly supplied empty expression should fail the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: omitted and empty conditions decode to the same value
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 7 findings, files read: 4 -->
