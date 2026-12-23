## Whitespace lets an out-of-range numeric literal bypass validation
- where: internal/spec/node/number.go:21 (Number)
- scenario: `indent: " 20 "` skips the literal range check because ParseFloat receives the surrounding spaces. CEL parses it as 20 and the generated menu clamps it to 15. The equivalent `indent: 20` correctly fails the build.
- evidence: read
- severity: low
- fix:
- size: line
- cause: numeric parsing uses untrimmed text
- confidence: sure

## A boolean can select an outlet whose name happens to spell true or false
- where: internal/spec/node/outlet.go:49 (OutletMark)
- scenario: A template defines the string outlet name `"false"` and the consuming menu writes `- outlet: false`. The boolean is accepted and the template entries appear there even though the outlet takes a string name.
- evidence: read
- severity: low
- fix:
- size: line
- cause: scalar kind checked without string tag
- confidence: sure

## POST bodies with numeric mapping keys fail to build
- where: internal/spec/node/strict.go:21 (JSON)
- scenario: A POST body written as `{200: ok, 404: missing}` decodes to a map with interface keys, which encoding/json rejects. The documented YAML body should reach the server as a JSON object with string keys.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: generic YAML map representation passed directly to JSON encoder
- confidence: sure

## Plain dates change value when sent in a POST body
- where: internal/spec/node/strict.go:21 (JSON)
- scenario: A POST body such as `{date: 2026-12-18}` becomes a JSON string containing `2026-12-18T00:00:00Z`. A date-only API field receives a timestamp instead of the written date.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: YAML timestamp decoding followed by time.Time JSON marshaling
- confidence: sure

## Strict decoding silently removes null arguments from command arrays
- where: internal/spec/node/strict.go:45 (Strict)
- scenario: A menu action with `run: [tool, --profile, null, list]` passes decoding because yaml.v3 omits null elements when decoding into []string. The generated action runs `tool --profile list` instead of rejecting a non-string argv element at build time.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: known-field validation relies on coercive YAML decoding for element types
- confidence: sure

## A documented app filename containing a backslash is rejected
- where: internal/spec/node/name.go:92 (CheckAppName)
- scenario: `name: 'Team\Ops'` is one path component on macOS under the documented app-name rule. Validation rejects it as a path separator before the bundle can be generated.
- evidence: read
- severity: low
- fix:
- size: line
- cause: path separator check includes the Windows separator
- confidence: sure

## A literal zero font size cannot select the documented menu default
- where: internal/spec/node/number.go:25 (Number)
- scenario: A row with `size: 0` fails with “outside 6 to 32” even though the schema says zero or less leaves the row at the menu's size. A CEL ternary returning zero reaches the existing runtime default.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go
- size: function
- cause: contiguous literal range excludes the default-size sentinel
- confidence: sure

## Duplicate keys written through aliases point to the anchor twice
- where: internal/spec/node/alias.go:63 (aliasResolver.resolve)
- scenario: Write `&label text: First` and then `*label : Second` on separate lines in the same menu-item mapping. The duplicate-key diagnostic gives the anchor's line for both entries, so it fails to identify the duplicate's location.
- evidence: read
- severity: low
- fix:
- size: line
- cause: diagnostic uses resolved key location
- confidence: sure

## Files read

internal/spec/node/alias.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go

<!-- done: 8 findings, files read: 5 -->
