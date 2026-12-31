## Template suggestions can list a shipped template that lookup refuses
- where: internal/spec/template/source.go:72 (repoTemplates.Names)
- scenario: Call TemplatesIn on a project whose menubar/templates is a regular file, for example after creating it at the wrong path. Template("service") fails at ReadDir before it can use the embedded template, but Names() reports service as usable. A listing of usable templates should omit it while that error prevents lookup.
- evidence: read
- severity: low
- size: line
- cause: directory errors fall back to the shipped names in listing only
- confidence: sure

## An empty outlet removes a row that should still appear as a header
- where: internal/spec/template/outlets.go:181 (expandMenuOutlets)
- scenario: With no uses filling the default outlet, write a valid menu item such as {text: Services, header: disk.ok, menu: [outlet]} and use an exists watch named disk. When the disk exists, the row should be a section header because header takes precedence over its submenu. Expansion drops the entire row before the poll condition can run. If an outlet is filled but all of its items are guarded away, the same header survives through runtime tidy.
- evidence: read
- severity: medium
- size: function
- cause: pruning an empty submenu also removes its conditional header
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 2 findings, files read: 6 -->
