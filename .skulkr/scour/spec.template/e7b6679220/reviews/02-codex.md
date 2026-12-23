## An unfilled default outlet can hide invalid expressions on its parent
- where: internal/spec/template/outlets.go:191 (expandMenuOutlets)
- scenario: With no uses, write a menu row with `text: "{{missing.ok}}"` and `menu: [outlet]`. Expansion drops the entire row before the Swift emitter can lower its text, so the build succeeds and the row vanishes. An unknown binding must fail the build even when the submenu is empty.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: function
- cause: pruning the parent before expression checking
- confidence: sure

## A repo template symlink can make builds depend on a file outside the repo
- where: internal/spec/template/source.go:56 (repoTemplates.Template)
- scenario: Commit `menubar/templates/health.yaml` as a symlink to a shared template elsewhere on the developer's Mac and use `health`. The local build reads the external file, while CI fails if the target is absent or builds different menu behavior if the target differs. The template source promises to read only within the repo.
- evidence: read
- severity: medium
- fix: internal/spec/template/source.go
- size: function
- cause: following symlinks without checking the resolved path
- confidence: sure

## A quoted empty final state condition silently becomes a fallback
- where: internal/spec/template/state.go:38 (ParseStates)
- scenario: A one-state list written as `state: [{ready: ""}]` builds and emits `ready = true`. The schema requires the last value to be absent/null. An empty condition supplied as a string should fail instead of making every `when: ready` match.
- evidence: read
- severity: low
- fix: internal/spec/template/state.go
- size: line
- cause: explicit empty string and null share the fallback sentinel
- confidence: sure

## A template's second YAML document is silently ignored
- where: internal/spec/template/use.go:90 (expandUse)
- scenario: Add `---` before a template's `menu:` block after its `watch:` block. The build loads the watch and emits none of the template's menu rows because `yaml.Unmarshal` reads the first document only. The single-document template format should reject the extra document at build time.
- evidence: read
- severity: medium
- fix: internal/spec/template/use.go
- size: function
- cause: single decode without checking for a second document
- confidence: sure

## Template parameters accept YAML scalar types excluded by the schema
- where: internal/spec/template/params.go:31 (bindParams)
- scenario: Declare `params: {noun: 2026-12-18}` with an unquoted YAML timestamp, or pass that scalar as the shipped service's `noun`. The binder accepts the timestamp's raw spelling and displays it as text. The allowed parameter types are string, number and boolean, so an author must quote a date intended as a string. The argument branch has the same kind-only check.
- evidence: read
- severity: low
- fix: internal/spec/template/params.go
- size: function
- cause: accepting scalar nodes without checking their YAML tags
- confidence: sure

## A missing-template error can recommend a shipped template that the same source refuses
- where: internal/spec/template/source.go:84 (repoTemplates.Names)
- scenario: With a leftover `menubar/templates/Service.yaml`, misspell `service` as `servce`. The error lists `service` among the available templates. Correcting the spelling then fails because lookup rejects the case-insensitive collision. The list should contain usable names or report the collision directly.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: function
- cause: listing shipped names before checking repo collisions
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 6 findings, files read: 6 -->
