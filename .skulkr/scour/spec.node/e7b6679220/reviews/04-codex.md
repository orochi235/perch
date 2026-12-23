## A literal size of zero cannot select the default menu font
- where: internal/spec/node/number.go:25 (Number)
- scenario: A menu row with `size: 0` fails the build because the caller passes a minimum of 6. The schema says zero or less uses the menu's size. A numeric expression such as `true ? 0 : 13` passes lowering and reaches the runtime's default-font branch.
- evidence: read
- severity: medium
- fix: internal/spec/menu/look.go
- size: function
- cause: the literal range check omits the documented default-size sentinel
- confidence: sure

## Hexadecimal numeric literals bypass the menu range check
- where: internal/spec/node/number.go:21 (Number)
- scenario: `indent: 0x10` builds and displays at indentation level 15, whereas `indent: 16` is refused as out of range. ParseFloat requires a binary exponent for hexadecimal input, so the former skips validation, then CEL lowers it to 16 and the runtime clamps it.
- evidence: read
- severity: low
- fix: internal/celswift/lower.go
- size: function
- cause: literal validation and lowering recognize different numeric syntax
- confidence: sure

## Boolean values can name an outlet
- where: internal/spec/node/outlet.go:49 (OutletMark)
- scenario: A template places a fragment at the string outlet `"true"`. The input `- outlet: true` places that fragment successfully because the parser checks only the node kind and the spelling. The schema requires a string or null, so the boolean should fail during build.
- evidence: read
- severity: low
- fix: internal/spec/template/outlets.go
- size: function
- cause: scalar kind is treated as equivalent to a string tag
- confidence: sure

## A null argv entry silently removes an argument
- where: internal/spec/node/strict.go:45 (Strict)
- scenario: A menu action copied from a multiline argv list leaves a blank entry between `--output` and a later flag. For example, `run: [tool, --output, null, --verbose]` builds with `[tool, --output, --verbose]`. yaml.v3 skips the null when decoding the string slice, so the next flag can become the output argument. The documented list of strings should fail at build time.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/spec/watch/watch.go
- size: design
- cause: strict decoding checks field names but allows yaml.v3's lossy sequence conversions
- confidence: sure

## Window sizes with fractional dimensions are silently truncated
- where: internal/spec/node/strict.go:45 (Strict)
- scenario: `window.size: [1024.5, 768]` passes the build and emits a 1024-point width. The integer contract in the editor schema rejects that width. The Go decoder casts the YAML float to int before window validation can see the fraction.
- evidence: read
- severity: low
- fix: internal/spec/window.go
- size: function
- cause: permissive scalar conversion loses the fraction before validation
- confidence: sure

## POST bodies with numeric mapping keys fail JSON encoding
- where: internal/spec/node/strict.go:21 (JSON)
- scenario: A POST body of `{responses: {200: ok, 404: missing}}` is valid YAML for a status-code map. The generic YAML decoder creates a map with interface keys, which the JSON encoder rejects even though the key spellings can be represented as JSON member names. The documented YAML body cannot be sent without quoting the numeric keys.
- evidence: read
- severity: medium
- size: function
- cause: generic YAML maps are passed directly to a JSON encoder with narrower key types
- confidence: sure

## Duplicate keys introduced by aliases point to the anchor twice
- where: internal/spec/node/alias.go:64 (resolve)
- scenario: A menu item defines the label key as `&label text: First` and repeats it on the next line as `*label : Second`. The build correctly rejects the duplicate but reports both occurrences on the anchor's line, hiding the line where the duplicate was actually written.
- evidence: read
- severity: low
- size: line
- cause: duplicate diagnostics use the resolved key position instead of the source occurrence
- confidence: sure

## Files read

internal/spec/node/alias.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go

<!-- done: 7 findings, files read: 5 -->
