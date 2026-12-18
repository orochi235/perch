## LaunchAgent samples silently accept stdout
- where: internal/preview/preview.go:260 (parseSample)
- scenario: A state fence gives a LaunchAgent watch `out: running` → parsing succeeds and records stdout, but the Swift LaunchAgent sample initializer ignores it. The fence should reject stdout because this watch has no such result field, as the parser's own list of allowed fields indicates.
- evidence: read
- severity: low
- fix:
- size: line
- cause: unguarded stdout case
- confidence: sure

## Duplicate sample fields silently overwrite one another
- where: internal/preview/yaml.go:49 (fields)
- scenario: A run state fence gives the same watch `code: 1` and then `code: 0` in its mapping → the preview shows a successful poll because the second entry overwrites the first. The YAML mapping should be rejected for duplicate keys.
- evidence: read
- severity: low
- fix:
- size: function
- cause: manual mapping decoding skips duplicate-key checks
- confidence: sure

## Window actions lose their verb on the way to the site
- where: internal/preview/preview.go:69 (Action)
- scenario: Use the schema's Open Dashboard example in a preview with a state fence → Swift emits an action containing `"window":"open"`, which Go decodes as an empty action. The generated row's tooltip says “runs ” instead of describing the window action.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: design
- cause: missing window action field in the frame model
- confidence: sure

## Compiled previews accumulate in the user cache indefinitely
- where: internal/preview/preview.go:379 (Renderer.binary)
- scenario: Rebuild the docs site while editing example specs or shared Swift runtime code → each distinct emitted source revision can leave another executable in the user cache. Temporary directories are cleaned, but the published executables have no retention limit.
- evidence: read
- severity: low
- fix:
- size: design
- cause: source-addressed cache has no eviction
- confidence: sure

## A second YAML document inside a state fence is ignored
- where: internal/preview/yaml.go:30 (unmarshal)
- scenario: Write `command: {code: 0}`, followed by a YAML document separator and `command: {code: 1}` in the same state fence → the site shows only success because yaml.Unmarshal reads the first document. A fence represents one poll state and should reject the extra document.
- evidence: read
- severity: low
- fix:
- size: function
- cause: single-document YAML API leaves trailing documents unread
- confidence: sure

## Standard YAML boolean spellings fail in state fences
- where: internal/preview/yaml.go:61 (value.bool)
- scenario: Write `disk: False` for an exists watch, or `running: True` for a LaunchAgent watch → the YAML parser recognizes the scalar as a boolean but the preview rejects it. These spellings should produce the same states as lowercase YAML booleans.
- evidence: read
- severity: low
- fix:
- size: function
- cause: boolean parser compares raw scalar spelling
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 6 findings, files read: 2 -->
