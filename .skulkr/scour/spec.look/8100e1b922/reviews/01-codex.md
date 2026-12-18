## Explicit badges reject interpolated placement and plain styling
- where: internal/spec/look/badge.go:42 (rawBadge)
- scenario: A list badge with `at: "{{it.urgent ? 'start' : 'end'}}"` is rejected by the literal placement switch. Likewise `plain: "{{it.compact}}"` fails YAML decoding. The Badges reference explicitly allows holes in each list field. The Swift emitter lowers only text, symbol, fg and bg.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go, internal/schema/schema.go
- size: design
- cause: literal-only representation for two documented dynamic fields
- confidence: sure

## A CEL string containing double braces is mistaken for a badge template
- where: internal/spec/look/badge.go:60 (ParseBadges)
- scenario: An unshaped JSON watch returns badge lists keyed by marker, including `"{{"`. The documented CEL indexing syntax `badges: "source.data['{{']"` should select that list. The parser rejects it before CEL lowering because it scans the raw expression for double braces, even inside a string literal.
- evidence: read
- severity: low
- size: line
- cause: raw substring check on CEL source
- confidence: sure

## Asset validation and template lowering disagree on where holes end
- where: internal/spec/look/icon.go:106 (parseIconName)
- scenario: A menu icon written as `{asset: "{{it.marker == '}}' ? 'active' : 'idle'}}"}` should select a PNG. Asset validation replaces only through the braces inside the CEL string, then rejects punctuation in the remaining expression as part of the filename. The CEL-to-Swift scanner correctly skips those quoted braces. The same regex also misses valid holes spanning lines in a YAML literal block, so multiline asset holes and color holes fail before lowering.
- evidence: read
- severity: medium
- fix: internal/celswift/template.go, internal/spec/menu/look.go
- size: design
- cause: separate regex and CEL-aware hole scanners
- confidence: sure

## A null status entry becomes a matching rule with no appearance changes
- where: internal/spec/look/status.go:58 (ParseStatus)
- scenario: While editing a status list, leaving a bare dash creates a YAML null. Strict decoding into the zero-valued rule succeeds, and the parser appends it as a fallback. A trailing null builds and silently leaves the app appearance in effect. Before another rule, the same null gets an unreachable-rule error for a fallback the author never wrote. A null entry should fail as a malformed rule.
- evidence: read
- severity: low
- size: line
- cause: missing mapping check after outlet recognition
- confidence: sure

## Quoted whitespace lets an out-of-range literal opacity build
- where: internal/spec/look/tint.go:157 (ParseTint)
- scenario: `tint: {color: teal, style: chip, opacity: ' 2 '}` builds and draws a fully opaque chip, while `opacity: '2'` fails with the documented 0-to-1 range error. ParseFloat rejects the space-padded value, CEL parses it as integer 2, and the generated Tint clamps the resulting alpha in Swift. Padding the same numeric literal should preserve the build error.
- evidence: read
- severity: low
- size: line
- cause: numeric literal detection uses untrimmed text
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 5 findings, files read: 4 -->
