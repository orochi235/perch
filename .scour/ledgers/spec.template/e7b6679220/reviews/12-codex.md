## An unfilled default outlet removes a conditional section header
- where: internal/spec/template/outlets.go:194 (expandMenuOutlets)
- scenario: Declare a disk watch and a menu row with `text: Backup`, `header: disk.ok`, and `menu: [outlet]`, with no use filling that outlet. Even when the disk is mounted, expansion removes the entire row before Swift sees it. The documented header behavior keeps the label and drops its submenu when the header condition holds, which is also what the runtime does if the outlet is filled.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: outlet pruning discards the host row before its header condition can run
- confidence: sure

## Missing-template suggestions include templates the build cannot read
- where: internal/spec/template/source.go:82 (repoTemplates.Names)
- scenario: A teammate's checkout has a regular `menubar/templates/health.yaml` that the build account can stat but cannot read. A misspelled template name suggests `health` as available, then using that name fails with permission denied. The suggestion list promises to include only usable templates.
- evidence: read
- severity: low
- fix:
- size: function
- cause: listing checks file type and location without checking read access
- confidence: sure

## Two uses of one template can expand different revisions in a single build
- where: internal/spec/template/use.go:65 (ParseUses)
- scenario: Configure `daemon` and `client` to use the same local template. Save a change to its menu layout after the build reads it for `daemon` and before it reads it for `client`. The build can succeed with the old layout for one use and the new layout for the other, despite both naming the same template. Both expansions should start from the same template contents.
- evidence: read
- severity: low
- fix:
- size: function
- cause: each use reloads the template independently within one parse
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 3 findings, files read: 6 -->
