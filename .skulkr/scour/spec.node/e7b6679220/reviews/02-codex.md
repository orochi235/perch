## YAML integer keys make otherwise JSON-compatible POST bodies fail to build
- where: internal/spec/node/strict.go:21 (JSON)
- scenario: A menu action posting `body: {ports: {443: https}}` fails while encoding the body. The documented YAML body should become JSON with a string key `"443"`.
- evidence: read
- severity: medium
- fix: internal/spec/node/strict.go
- size: function
- cause: YAML decoding makes the nested object a map with interface keys, which encoding/json rejects
- confidence: sure

## Literal zero cannot select the default menu size
- where: internal/spec/node/number.go:25 (Number)
- scenario: A row with `size: 0` fails during parsing, though the schema says zero or less leaves the item at the menu's size, and the runtime already handles a nonpositive size as the default.
- evidence: read
- severity: medium
- fix: internal/spec/menu/look.go, internal/spec/node/number.go
- size: function
- cause: the positive font-size range check also rejects the default-size sentinel
- confidence: sure

## Hexadecimal literals bypass the menu number range check
- where: internal/spec/node/number.go:21 (Number)
- scenario: A row with `indent: 0x10` bypasses the 0–15 build-time range check. Go's ParseFloat rejects this spelling, CEL lowers the hex integer to 16, and the runtime silently clamps the indent to 15. Decimal `indent: 16` is refused.
- evidence: read
- severity: low
- fix: internal/spec/node/number.go
- size: function
- cause: the validator and CEL recognize different numeric literal spellings
- confidence: sure

## Null arguments disappear from command argv
- where: internal/spec/node/strict.go:45 (Strict)
- scenario: A watch or menu action with `run: [tool, --output, , input.txt]` builds. The YAML decoder skips the null element when decoding into a string slice, so the command gets `input.txt` as the value of `--output`. The schema requires every argument to be a string, so the missing value should stop the build.
- evidence: read
- severity: medium
- fix: internal/spec/node/strict.go, internal/spec/watch/watch.go, internal/spec/menu/menu.go
- size: function
- cause: KnownFields validates key names while the ordinary YAML sequence decoder drops null string elements
- confidence: sure

## A scalar window size is diagnosed as needing a mapping
- where: internal/spec/node/strict.go:99 (want)
- scenario: With `window: {url: "http://localhost:4747/", size: 1024}`, the parser says it wants a mapping. The corrective syntax is a list of two numbers, such as `[1024, 768]`.
- evidence: read
- severity: low
- fix: internal/spec/node/strict.go
- size: line
- cause: the friendly type table omits the window size's integer slice
- confidence: sure

## An unquoted boolean is accepted as a named outlet
- where: internal/spec/node/outlet.go:49 (OutletMark)
- scenario: A template defines a quoted outlet named `"true"`, and its caller writes `- outlet: true`. The caller's YAML boolean is treated as the string name and the fragment is emitted there. The outlet value is declared as a string or null, so the build should require `- outlet: "true"`.
- evidence: read
- severity: low
- fix: internal/spec/node/outlet.go
- size: line
- cause: scalar kind is checked without checking the string tag
- confidence: sure

## Duplicate detection conflates a merge directive with a literal POST key
- where: internal/spec/node/alias.go:62 (resolve)
- scenario: A POST body written as `{<<: *defaults, "<<": incoming}`, where `defaults` is an anchored mapping of ordinary request fields, fails with a duplicate-key error. YAML treats the first key as a merge directive and the second as a literal field. The JSON body should contain the inherited fields and the literal `"<<"` field.
- evidence: read
- severity: low
- fix: internal/spec/node/alias.go
- size: line
- cause: duplicate detection compares the scalar text and ignores the merge tag
- confidence: sure

## A backslash in an app's display name is rejected as a path separator
- where: internal/spec/node/name.go:92 (CheckAppName)
- scenario: An author specifies `app.name: 'A\B'`. The build refuses it as a path separator even though macOS treats that backslash as a character in a single path component and the schema excludes forward slashes and leading dots.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: line
- cause: path validation treats a Windows separator as a macOS separator
- confidence: sure

## Files read
internal/spec/node/alias.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go

<!-- done: 8 findings, files read: 5 -->
