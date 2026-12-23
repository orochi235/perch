## An empty submenu outlet can hide an invalid expression from the build
- where: internal/spec/template/outlets.go:193 (expandMenuOutlets)
- scenario: With no uses, write `{text: "More {{missing.ok}}", menu: [outlet]}`. The empty default outlet removes the parent before Swift rendering, so the build succeeds and the row disappears. The missing watch should be a build error even when the empty submenu is dropped. The same bypass affects the parent's `when` and other CEL fields.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: outlet pruning runs before expression checking
- confidence: sure

## The outlet error claims that an empty fragment fills the missing outlet
- where: internal/spec/template/outlets.go:117 (group)
- scenario: A template declares `menu: {controls: []}` and its caller declares `outlet: controls`. The build says both “no use fills the outlet” and “the uses fill controls” in the same error. The diagnostic should identify only outlets with entries or say that the uses fill none.
- evidence: read
- severity: low
- fix:
- size: line
- cause: offered names include empty fragments
- confidence: sure

## Template discovery can read a YAML file outside the repository
- where: internal/spec/template/source.go:56 (repoTemplates.Template)
- scenario: Link `menubar/templates/shared.yaml` to a personal checkout outside the repository and use `shared`. The build reads the target on that machine and fails on a checkout without the target. The same escape works by linking the templates directory. The template source promises repo-local inputs.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: reads follow symlinks without checking the resolved location
- confidence: sure

## A directory named service.yaml blocks the shipped template
- where: internal/spec/template/source.go:44 (repoTemplates.Template)
- scenario: Move local templates under a directory called `menubar/templates/service.yaml` and use the shipped `service`. The loader reports a shipped-template name collision even though the entry is a directory and cannot supply a template. The shipped template should load, consistently with `Names` skipping directories.
- evidence: read
- severity: low
- fix:
- size: line
- cause: lookup checks filename collisions before excluding directories
- confidence: sure

## An explicitly empty state condition silently becomes the fallback
- where: internal/spec/template/state.go:40 (ParseStates)
- scenario: Write `state: [{down: "!disk.ok"}, {up: ""}]` with an exists watch named disk, or pass an empty parameter to the final state's condition in a template. The final empty string becomes the same value as YAML null. The emitted app treats up as the fallback instead of rejecting the explicitly supplied empty CEL condition.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the parser uses the empty string for both absent and supplied conditions
- confidence: sure

## Template parsing silently ignores every YAML document after the first
- where: internal/spec/template/use.go:90 (expandUse)
- scenario: Put `watch: {}` in a repo template followed by `---` and its `menu:` block, then use the template. `yaml.Unmarshal` decodes only the first document, so the build succeeds with none of the expected menu items. The template format takes one document and should report the extra one.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: single-document unmarshal does not verify end of stream
- confidence: sure

## Parameter binding accepts YAML types the template schema excludes
- where: internal/spec/template/params.go:32 (bindParams)
- scenario: Declare `params: {date: 2026-12-18}` or pass that unquoted date as an argument. YAML resolves the value as a timestamp, but binding accepts it because it is a scalar and substitutes the raw spelling. Only strings, numbers and booleans are valid non-null parameter values. Quoting a date should be required to pass it as a string.
- evidence: read
- severity: low
- fix:
- size: function
- cause: parameter validation checks scalar kind without checking the YAML tag
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 7 findings, files read: 6 -->
