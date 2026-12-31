## A separator keeps an otherwise unfilled outlet submenu visible
- where: internal/spec/template/outlets.go:192 (expandMenuOutlets)
- scenario: With no uses, `menu: [{text: More, menu: [outlet, separator]}]` keeps a disabled More row, while removing the separator removes More altogether. The separator has nothing beside it and runtime tidy discards it. The resulting submenu should be omitted like the same unfilled outlet submenu without a separator.
- evidence: read
- severity: low
- fix:
- size: function
- cause: raw child count includes discarded separators
- confidence: sure

## Missing-template errors leave the alternatives blank when every name is unavailable
- where: internal/spec/template/use.go:84 (expandUse)
- scenario: Leave a repo file named `service.yaml` in menubar/templates and request `use: {worker: {servcie: {}}}`. Lookup for servcie finds nothing and Names excludes the shadowed shipped service. The error ends with “the templates are ” instead of saying no templates are available.
- evidence: read
- severity: low
- fix:
- size: line
- cause: unconditional formatting of an empty name list
- confidence: sure

## Missing-template suggestions include files the build cannot read
- where: internal/spec/template/source.go:82 (repoTemplates.Names)
- scenario: A checkout has a readable menubar/templates directory and a regular health.yaml with no read permission for the build user. A typo such as `use: {worker: {heath: {}}}` suggests health because Stat can classify the file. Correcting the typo fails at ReadFile with permission denied. The list documented as usable should omit that entry.
- evidence: read
- severity: low
- fix:
- size: function
- cause: file classification checks type without checking readability
- confidence: sure

## The template reference does not say that parameter substitution skips POST body keys
- where: internal/spec/template/params.go:105 (substitute)
- scenario: A template declares `params: {field: message}` and uses `body: {"${field}": hello}` under a post action. The reference says `${name}` is replaced at build time, but the emitted action sends the literal key `${field}`. The schema implementation deliberately excludes keys from parameter substitution, so the reference should state that limit, especially where it documents interpolation in POST keys.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: the substitution documentation omits its value-only scope
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 4 findings, files read: 6 -->
