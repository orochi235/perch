## Unquoted YAML dates pass string-only badge and asset checks
- where: internal/spec/look/icon.go:67 (text), internal/spec/look/icon.go:139 (parseIconName)
- scenario: Write `badges: [{text: 2026-12-30}]` on a menu item, or `icon: {asset: 2026-12-30}` with a matching PNG. YAML resolves the unquoted value as a timestamp. The build accepts it and emits the date as badge text or an asset name. These fields take strings, so the build should require quotes.
- evidence: read
- severity: low
- fix: internal/spec/node/string.go
- size: line
- cause: The string reader rejects selected YAML tags and decodes other scalar tags into strings.
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 1 findings, files read: 4 -->
