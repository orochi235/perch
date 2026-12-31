## Template discovery advertises shipped names that lookup cannot load
- where: internal/spec/template/source.go:76 (repoTemplates.Names)
- scenario: Move the templates directory to an external shared folder and leave a symlink at menubar/templates. The project's TemplateSource still advertises service in Names(), but Template("service") fails the directory check before it can select the shipped template. The same mismatch occurs with a broken templates-directory symlink. Names() promises only names that lookup can use and should omit service while lookup refuses it.
- evidence: read
- severity: low
- fix: internal/spec/template_source_test.go
- size: line
- cause: discovery falls back to shipped names after a directory error
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 1 findings, files read: 6 -->
