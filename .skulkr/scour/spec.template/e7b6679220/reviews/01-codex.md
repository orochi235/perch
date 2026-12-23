## An empty default outlet hides an invalid submenu condition
- where: internal/spec/template/outlets.go:190 (expandMenuOutlets)
- scenario: A submenu has `when: flleet.ok` and contains only a default outlet. With no use supplying items, expansion drops the parent before CEL lowering, so the build accepts the misspelled watch. Adding an unrelated use that fills the outlet makes the same condition fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/spec.go, internal/backend/swiftappkit/render/menu.go
- size: function
- cause: pruning before expression validation
- confidence: sure

## A quoted empty state condition silently becomes the fallback
- where: internal/spec/template/state.go:37 (ParseStates)
- scenario: Write the last state as `- ready: ""`, or give it a quoted parameter expression whose argument is empty. The parser records the same condition as for YAML null, and Swift emits an unconditional fallback. The schema requires the fallback to have no value and an explicit condition to be a valid expression.
- evidence: read
- severity: low
- fix:
- size: line
- cause: empty condition and absent condition share the same representation
- confidence: sure

## A directory named after a shipped template prevents using that template
- where: internal/spec/template/source.go:43 (repoTemplates.Template)
- scenario: Keep a directory named `Service.yaml` under `menubar/templates`, then use the shipped `service`. The directory triggers a shadowing error although discovery skips directories and there is no repo template file to shadow the shipped one.
- evidence: read
- severity: low
- fix:
- size: line
- cause: lookup checks directories as candidates
- confidence: sure

## Template parsing silently ignores additional YAML documents
- where: internal/spec/template/use.go:90 (expandUse)
- scenario: A repo template has a valid watch in its first document and an intended menu after a YAML `---`. Using it builds with the watch alone. Even a misspelled menu key in the second document goes unreported, since only the first document ever reaches strict decoding.
- evidence: read
- severity: low
- fix:
- size: function
- cause: single-document unmarshal discards trailing documents
- confidence: sure

## An empty outlet fragment is reported as both filled and unfilled
- where: internal/spec/template/outlets.go:118 (group)
- scenario: The app declares `- outlet: controls` and its one use provides `menu: {controls: []}`. The build says no use fills the controls outlet and then says the uses fill controls. Empty lists contribute no entries, so the error should describe the empty fragment or omit it from the outlets reported as filled.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the diagnostic counts fragment names while validation counts entries
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 5 findings, files read: 6 -->
