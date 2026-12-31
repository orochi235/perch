## A whitespace-only literal badge passes the content check and draws an empty pill
- where: internal/spec/look/badge.go:102 (parseBadge)
- scenario: A menu item with `badges: [{text: " ", bg: green}]` builds and shows a green pill with no text or symbol. A badge with no visible content should be rejected at build time when the content is entirely literal, as it is for `text: ""` without a symbol.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: the required-content check treats whitespace as a label
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 1 findings, files read: 4 -->
