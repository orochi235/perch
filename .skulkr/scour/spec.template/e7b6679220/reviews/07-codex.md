## State conditions accept bare YAML booleans despite requiring a string
- where: internal/spec/template/state.go:41 (ParseStates)
- scenario: Write `state: [{down: false}, {up: null}]`. The parser copies the bare boolean's spelling into Cond and the Swift renderer lowers it as a CEL constant, so the app builds with down permanently unreachable. The schema requires the condition to be a string, so the build should ask for quotes.
- evidence: read
- severity: low
- fix:
- size: function
- cause: scalar kind checked without checking its tag
- confidence: sure

## Selecting a FIFO as a template can block a build indefinitely
- where: internal/spec/template/source.go:56 (repoTemplates.Template)
- scenario: A developer experimenting with generated templates leaves a named pipe at `menubar/templates/health.yaml`. A spec using health passes the inside-project check and blocks opening the pipe when no writer is connected. Template discovery and lookup should admit regular files and symlinks to regular files, so the build can report an invalid template source.
- evidence: read
- severity: low
- fix:
- size: function
- cause: lookup never requires a regular file
- confidence: sure

## The shipped service template rejects valid labels that look like YAML numbers
- where: internal/spec/template/params.go:102 (substitute)
- scenario: Use `service: {label: "123"}` to monitor a job with label 123. The shipped template inserts the value into an unquoted launchagent field, so tag resolution makes it an integer and the watch parser rejects it. A direct watch with `launchagent: "123"` passes the same label grammar. Quoting the argument again cannot help because binding keeps only its spelling.
- evidence: read
- severity: low
- fix: internal/spec/template/shipped/service.yaml
- size: line
- cause: shipped template leaves a string-only substitution unquoted
- confidence: sure

## The submenu outlet documentation omits the restriction on repeated submenus
- where: internal/spec/template/outlets.go:167 (menuMarks)
- scenario: Put `- outlet: controls` in the submenu of an item with `each: fleet.data.jobs`, with a service use filling controls. The reference says outlets may sit in submenus and that each repeats the item and its submenu. The build expressly forbids this combination, so the outlet documentation should state the restriction before an author tries this placement.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: documented submenu placement omits the ancestor check
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 4 findings, files read: 6 -->
