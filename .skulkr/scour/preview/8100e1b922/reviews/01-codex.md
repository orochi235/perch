## LaunchAgent samples silently accept and discard output
- where: internal/preview/preview.go:262 (parseSample)
- scenario: A docs author writes `worker: {out: running}` for a launchagent watch. The parser accepts it as a sample, and Swift's LaunchAgentOutcome ignores out and defaults to installed but stopped. The fence should reject out, consistent with sampleKeys and with validation of other unsupported fields.
- evidence: read
- severity: low
- fix:
- size: line
- cause: out case has no watch-kind guard
- confidence: sure

## Repeated sample fields silently overwrite earlier values
- where: internal/preview/preview.go:260 (parseSample)
- scenario: A fence contains `server: {status: 503, status: 200}`. The parser accepts both keys and renders the healthy frame. It should reject the duplicate as it does for repeated watch names.
- evidence: read
- severity: low
- fix: internal/preview/yaml.go
- size: function
- cause: manual mapping traversal bypasses duplicate-key validation
- confidence: sure

## Swift and window actions lose their identity in preview frames
- where: internal/preview/preview.go:69 (Action)
- scenario: The dashboard example in docs/schema.md uses `window: open`. The Swift preview emits an action with `"window":"open"`, but Go decodes it as an empty Action, so the site renders an actionable row with no action text. A `swift:` row likewise loses the emitted `"swift":true` marker. Frames should retain the emitted action information so the corresponding tooltip can describe it.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: Go action schema omits two emitted variants
- confidence: sure

## A search field disappears when its placeholder resolves to empty
- where: internal/preview/preview.go:88 (Node)
- scenario: A search item uses `field: "{{settings.data.hint}}"` with an empty string in the sample. The app still creates a field, and Swift emits a field node with an empty placeholder. Go stores it in the same zero-valued string as an ordinary item, so figure.nodeHTML displays a blank action row instead of the search input.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: design
- cause: field presence is conflated with nonempty placeholder text
- confidence: sure

## A second YAML document in a state fence is silently discarded
- where: internal/preview/yaml.go:30 (unmarshal)
- scenario: A docs author combines two watch samples with a YAML document separator, writing `disk: true` followed by `---` and `server: {status: 503}` in the same fence. yaml.Unmarshal consumes only the first document, so the server is treated as if it never answered. A state fence takes one mapping and should reject the extra document.
- evidence: read
- severity: low
- fix:
- size: function
- cause: single-document unmarshal does not check for trailing documents
- confidence: sure

## Preview executables accumulate after ordinary example edits
- where: internal/preview/preview.go:414 (Renderer.binary)
- scenario: Rebuilding the docs after each edit to emitted Swift stores a new executable in the user cache. The cache persists across site builds and has no eviction, so routine revisions and branch switches leave every distinct executable on disk indefinitely.
- evidence: read
- severity: low
- fix:
- size: design
- cause: content-addressed disk cache has no retention bound
- confidence: sure

## Preview frames discard menu gutter settings

- where: internal/preview/preview.go:100 (Node), internal/preview/preview.go:107 (Frame)
- scenario: A spec sets `app.gutter: false` or `gutter: false` on a submenu. AppKit removes that menu's checkmark column, but the preview emits neither setting and both Go frame types lack a place to carry it. The site renders the same menu layout for either setting.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/preview.go, internal/backend/swiftappkit/runtime/Preview.swift, internal/site/figure/figure.go
- size: design
- cause: menu layout setting omitted from the preview protocol
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 7 findings, files read: 2 -->
