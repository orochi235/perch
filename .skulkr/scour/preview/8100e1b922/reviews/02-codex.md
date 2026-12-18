## LaunchAgent fixtures silently accept and discard out
- where: internal/preview/preview.go:262 (parseSample)
- scenario: A state fence for a LaunchAgent contains `agent: {out: running}`, as if it were a command watch. Parsing accepts the unsupported field and produces a preview with no running agent. It should reject the field, as it does for code or status on that watch kind.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: unguarded out case
- confidence: sure

## Repeated sample fields silently change the fixture
- where: internal/preview/preview.go:260 (parseSample)
- scenario: A state fence contains `fleet: {code: 1, code: 0}`. The YAML node reader preserves both entries and parseSample overwrites the first, so the preview shows a successful poll from an ambiguous mapping. Reject the duplicate as ParseState does for duplicate watches.
- evidence: read
- severity: medium
- fix: internal/preview/yaml.go
- size: function
- cause: unchecked duplicate keys
- confidence: sure

## Window actions lose their verb on the way to the site
- where: internal/preview/preview.go:69 (Action)
- scenario: The documented `{text: Open Dashboard, window: open}` row emits an action containing `"window":"open"`. The Go frame decoder discards that member, leaving a non-nil empty Action. The site gives the row a tooltip of "runs " instead of describing the window action.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: missing window action field
- confidence: sure

## A field with an empty placeholder becomes a blank menu row in the preview
- where: internal/preview/preview.go:88 (Node)
- scenario: A valid search field uses `field: "{{search.out}}"`, with a fixture where the watched command has not answered. The app still draws a search field with an empty placeholder. The Swift preview sends `"field":""`, but the Go string makes that indistinguishable from an absent field and the site renders a blank action row.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: design
- cause: field presence encoded as placeholder text
- confidence: sure

## Preview compilation cannot resolve hand-written Swift actions
- where: internal/preview/preview.go:404 (Renderer.binary)
- scenario: A docs author adds a state fence to an example with `swift: Dash.showPreferences`. The generated menu still references that method, but Renderer only writes and compiles EmitPreview's generated files. The docs build fails with an unresolved Swift name even though the app builds with the documented method under menubar/Sources. The preview driver already has a representation for the presence of a Swift action without executing it.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/preview.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: production action references in standalone preview
- confidence: sure

## Cached preview executables accumulate across edits
- where: internal/preview/preview.go:379 (Renderer.binary)
- scenario: An author repeatedly edits a menu example and rebuilds the docs. Every new generated Swift hash gets a permanent executable in the user's perch preview cache. The cache has no size or age bound and old binaries are never reclaimed by perch.
- evidence: read
- severity: low
- fix:
- size: design
- cause: cache entries have no eviction policy
- confidence: sure

## State fences silently discard a second YAML document
- where: internal/preview/yaml.go:30 (unmarshal)
- scenario: An author pastes two watch outcomes separated by a YAML document marker `---` into one state fence. yaml.Unmarshal reads the first document only, so the second watch is treated as never having answered and the preview renders the wrong state. A fence expects one mapping and should reject the extra document.
- evidence: read
- severity: low
- fix:
- size: function
- cause: first-document decoder without end-of-input validation
- confidence: sure

## YAML aliases change literal output into JSON strings
- where: internal/preview/yaml.go:87 (value.text)
- scenario: A state supplies `first: {out: &env staging}` and `second: {out: *env}` for two command watches. The first watch outputs `staging`. The second falls through to YAML decoding and JSON marshaling because its node is an alias, so its output includes double quotes and a condition such as `second.out == "staging"` is false.
- evidence: read
- severity: low
- fix:
- size: function
- cause: classification before alias dereference
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go
<!-- done: 8 findings, files read: 2 -->
