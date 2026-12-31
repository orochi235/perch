## A field item silently accepts an explicit empty badge list
- where: internal/spec/look/badge.go:21 (Badges.IsZero)
- scenario: A search item such as `{field: Search, run: [search, "{{query}}"], badges: []}` builds and displays the search field. The reference says a field item takes no `badges:`. ParseBadges constructs a non-nil empty list, but checkField uses IsZero, which treats it like an omitted key and skips the error.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go, internal/schema/schema.go
- size: line
- cause: validation checks badge content instead of key presence
- confidence: sure

## A literal badge position outside start and end fails instead of defaulting to end
- where: internal/spec/look/badge.go:124 (parseBadge)
- scenario: A list badge such as `{text: Ready, at: middle}` fails the build. The badge reference says an `at` that gives neither `start` nor `end` is `end`. With `at: "{{'middle'}}"` the same value reaches MenuBadge and goes after the label. If the fallback is meant only for resolved holes, the reference needs to say so explicitly.
- evidence: read
- severity: low
- fix: docs/schema.md, internal/schema/schema.go
- size: line
- cause: the parser's literal position check has a narrower contract than the reference
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 2 findings, files read: 4 -->
