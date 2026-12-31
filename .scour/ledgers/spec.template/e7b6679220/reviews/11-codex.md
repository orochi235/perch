## The template reference omits that POST body keys never get parameter substitution
- where: internal/spec/template/params.go:106 (substitute)
- scenario: A webhook template with `params: {field: message}` and `post: {url: "https://example.com/hook", body: {"${field}": Ready}}` builds and sends a JSON property literally named `${field}`. The reference promises build-time replacement of `${name}`, so the payload should have a `message` property. A misspelling such as `${feild}` in the same position also evades the documented build error.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: substitution skips all mapping keys, including POST data keys
- confidence: sure

## Template suggestions can offer shipped templates that lookup refuses
- where: internal/spec/template/source.go:75 (repoTemplates.Names)
- scenario: Replace `menubar/templates` with a dangling symlink after moving the template directory. `Template("service")` returns the directory error before it reaches the shipped fallback, but `Names()` still reports `service` as usable. Both methods should agree when directory discovery prevents lookup.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: line
- cause: the listing and lookup use different fallbacks on discovery errors
- confidence: sure

## Unknown-template errors leave a blank list when every name is unavailable
- where: internal/spec/template/use.go:84 (expandUse)
- scenario: A repo has only `menubar/templates/Service.yaml`, which collides with the shipped `service`, and the author writes `use: {daemon: {servcie: {}}}`. Lookup finds no `servcie` and the source correctly returns no usable names, so the error ends with “the templates are ”. It should say there are no usable templates.
- evidence: read
- severity: low
- fix: internal/spec/template/use.go
- size: line
- cause: the diagnostic assumes a nonempty name list
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go
<!-- done: 3 findings, files read: 6 -->
