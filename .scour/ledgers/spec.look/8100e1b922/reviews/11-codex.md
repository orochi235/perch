## Search fields silently accept and discard an explicit empty badge list
- where: internal/spec/look/badge.go:21 (Badges.IsZero)
- scenario: A search row written as `{field: Search, run: [search, '{{query}}'], badges: []}` builds and drops the badge option. The schema says a field takes no badges, so an explicit empty list should be refused just as a nonempty list is.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: An empty badge list and an omitted key share the same zero check
- confidence: sure

## A literal newline can satisfy the badge content check and leave an empty menu row
- where: internal/spec/look/badge.go:102 (parseBadge)
- scenario: A badge-only row written as `{badges: [{text: "\n"}]}` passes the parser's content check. The emitter preserves the newline, and Swift's `Badges.shown` removes it and drops the badge, leaving the row without a title. The parser already refuses a literal empty badge without a symbol and should apply that check to literal text that will be empty after line folding too.
- evidence: read
- severity: low
- fix:
- size: line
- cause: The static content check runs on the text before line folding
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 2 findings, files read: 4 -->
