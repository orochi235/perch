## Template discovery lists shipped templates that lookup cannot open
- where: internal/spec/template/source.go:75 (repoTemplates.Names)
- scenario: With a broken `menubar/templates` symlink, `Template("service")` returns the directory error before reaching the embedded template, while `Names()` returns `service` as usable. The discovery API should omit names that the same source refuses. The tests already require lookup to report a broken directory, so discovery needs to honor that decision.
- evidence: read
- severity: low
- fix:
- size: line
- cause: discovery falls back after a directory error
- confidence: sure

## A separator keeps an otherwise unfilled outlet submenu visible
- where: internal/spec/template/outlets.go:193 (expandMenuOutlets)
- scenario: With no use filling the default outlet, `{text: Controls, menu: [separator, outlet]}` leaves a disabled Controls row. Placement counts the separator as submenu content and keeps the parent. The Swift runtime then removes the orphan separator and turns the parent into a disabled label. Since the only content was an unfilled outlet and a separator with nothing to divide, placement should omit the submenu as it does for `menu: [outlet]`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: submenu emptiness counts orphan separators
- confidence: sure

## A missing-template error suggests repository files that cannot be read
- where: internal/spec/template/source.go:82 (repoTemplates.Names)
- scenario: A checked-out `menubar/templates/health.yaml` exists but its permissions deny read access to the account running perch. Typing `heath` in a use suggests `health` because classification only stats the file. Correcting the name immediately fails when lookup reads it. The suggestion list promises usable templates and should omit unreadable files.
- evidence: read
- severity: low
- fix:
- size: function
- cause: file classification checks metadata but ignores readability
- confidence: sure

## Files read
internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 3 findings, files read: 6 -->
