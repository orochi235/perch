## Documented font-size reset values fail the build
- where: internal/spec/node/number.go:25 (Number)
- scenario: A menu row with `size: 0` should use the menu's own font size as documented. Menu parsing passes a minimum of 6 to Number, which rejects the literal before render can emit it. AppKit already treats nonpositive sizes as the default.
- evidence: read
- severity: medium
- fix: internal/spec/menu/look.go, internal/spec/node/number.go
- size: function
- cause: range validation omits the documented default-size sentinel
- confidence: sure

## CEL literals that ParseFloat misses bypass menu number bounds
- where: internal/spec/node/number.go:21 (Number)
- scenario: `indent: 0x10` passes the parser because Go's ParseFloat does not recognize a hexadecimal integer without a binary exponent. CEL accepts the integer 16, the emitter converts it to a Double, and the runtime clamps it to 15. Writing the same literal as `indent: 16` fails the build. Quoted literals with surrounding spaces such as `size: " 40 "` also skip ParseFloat while still lowering to numbers.
- evidence: read
- severity: low
- fix: internal/spec/node/number.go
- size: function
- cause: literal range check uses a different grammar from the lowerer
- confidence: sure

## Boolean outlet names are silently accepted as strings
- where: internal/spec/node/outlet.go:49 (OutletMark)
- scenario: A template declares a named outlet with a quoted key `"true"`. A spec that writes `- outlet: true` then builds and inserts those rows as if the name had been quoted. The documented outlet name is a string, so the YAML boolean should fail the build.
- evidence: read
- severity: low
- fix: internal/spec/node/outlet.go
- size: line
- cause: scalar kind checked without checking the string tag
- confidence: sure

## A null command argument disappears from argv
- where: internal/spec/node/strict.go:45 (Strict)
- scenario: A menu action with `run: [tool, --profile, null, --verbose]` decodes into a Go string slice. YAML decoding skips the null element, and the emitter gives the runtime `[tool, --profile, --verbose]`. The argument list requires strings, so the build should diagnose the null before an adjacent argument can move into its slot.
- evidence: read
- severity: medium
- fix: internal/spec/node/strict.go
- size: function
- cause: KnownFields does not enforce sequence element types for nulls
- confidence: sure

## Numeric keys in POST bodies fail JSON conversion
- where: internal/spec/node/strict.go:21 (JSON)
- scenario: A POST body of `{404: missing, 200: ok}` is valid YAML and the schema promises any YAML body sent as JSON. Decoding into any yields a map keyed by interface values, which encoding/json rejects. These keys have unambiguous JSON spellings and should produce a JSON object with string keys.
- evidence: read
- severity: medium
- fix: internal/spec/node/strict.go
- size: function
- cause: YAML's generic map representation is passed directly to JSON encoding
- confidence: sure

## A NUL in app.name passes validation but cannot name an executable
- where: internal/spec/node/name.go:90 (CheckAppName)
- scenario: A YAML double-quoted app name containing the escape `\0` passes identity validation. Install uses the decoded name in the bundle and executable paths, which cannot contain NUL. Build should reject the name at identity validation.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: line
- cause: path-component validation omits NUL
- confidence: sure

## The alias budget rejects large documents that contain no aliases
- where: internal/spec/node/alias.go:36 (aliasResolver.resolve)
- scenario: A widget generated from a catalog supplies a static POST body with 50,000 ID-to-value entries. The ordinary keys and values consume the entire 100,000-node budget before the body is parsed, and the diagnostic blames alias expansion even though the spec has no anchors or aliases. The expansion limit should measure expansion.
- evidence: read
- severity: low
- fix: internal/spec/node/alias.go
- size: function
- cause: source nodes and expanded copies share one budget
- confidence: sure

## Files read

internal/spec/node/alias.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go

<!-- done: 7 findings, files read: 5 -->
