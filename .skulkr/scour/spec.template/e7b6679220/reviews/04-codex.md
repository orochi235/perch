## An empty default outlet after the status fallback rejects a valid rule list
- where: internal/spec/template/outlets.go:233 (PlaceStatus)
- scenario: Leave a final `- outlet` after the unconditional icon rule while temporarily removing the uses that fill it. Expansion would leave the fallback last and every emitted rule reachable, but PlaceStatus rejects the marker before checking whether it contributes any rules.
- evidence: read
- severity: low
- fix: internal/spec/template/outlets.go
- size: line
- cause: reachability checked before outlet expansion
- confidence: sure

## A repo template lookup stats linked files outside the project before checking containment
- where: internal/spec/template/source.go:132 (repoTemplates.files)
- scenario: Point `menubar/templates/service.yaml` outside the repo. If the target is a directory, `use: {worker: {service: {label: dev.example.worker}}}` uses the shipped template, but if the same target is a file or is missing, the link shadows the shipped template and the build fails. An out-of-repo link should be refused independently of its target's type.
- evidence: read
- severity: medium
- fix: internal/spec/template/source.go
- size: function
- cause: target classification precedes containment check
- confidence: sure

## A template directory is omitted from suggestions but still opened as a file
- where: internal/spec/template/source.go:49 (repoTemplates.Template)
- scenario: With a directory named `menubar/templates/health.yaml` and no shipped health template, `use: {server: {health: {}}}` reaches os.ReadFile and fails with a directory error. Names already skips directories and Template should likewise report that no template exists by that name.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: line
- cause: lookup ignores the enumerated directory flag
- confidence: sure

## The shipped service rejects a valid quoted label that resembles a YAML boolean or number
- where: internal/spec/template/params.go:102 (substitute)
- scenario: Use `service: {label: "123"}` for a LaunchAgent labeled `123`. That label satisfies CheckLabel and works when written directly as `launchagent: "123"`. The shipped template substitutes it into unquoted `launchagent: ${label}`, clears its string tag, and watch parsing rejects the result as a number. A label such as `"true"` fails the same way.
- evidence: read
- severity: low
- fix: internal/spec/template/shipped/service.yaml
- size: line
- cause: shipped template leaves its string placeholder unquoted
- confidence: sure

## Parameters accept scalar tags outside the documented argument types
- where: internal/spec/template/params.go:32 (bindParams)
- scenario: Set a noun default to `!!binary SGVsbG8=` or pass that value as an argument to the shipped service. Both paths accept the node solely because it is scalar and use its encoded Value, so menu text contains `SGVsbG8=`. The template schema permits string, number and boolean values, so explicitly typed binary should fail at build time.
- evidence: read
- severity: low
- fix: internal/spec/template/params.go
- size: function
- cause: parameter binding checks node kind without checking scalar tag
- confidence: sure

## A nonregular template entry can block the build waiting for input
- where: internal/spec/template/source.go:55 (repoTemplates.Template)
- scenario: A local template author creates `menubar/templates/health.yaml` as a named pipe to supply generated YAML and runs perch with `use: {server: {health: {}}}` while no writer is connected. The entry passes discovery and containment and os.ReadFile blocks opening the pipe. The template source should refuse entries that do not resolve to regular files.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: function
- cause: lookup opens any filesystem entry with a matching name
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 6 findings, files read: 6 -->
