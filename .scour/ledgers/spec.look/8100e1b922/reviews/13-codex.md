## Unquoted YAML dates bypass the look fields' string checks
- where: internal/spec/look/icon.go:64 (text)
- scenario: Write a menu badge as `{text: 2026-12-30}` to label a deadline. YAML tags the unquoted date as a timestamp, but the badge's text reader passes it to node.String, which rejects numeric and boolean tags and lets yaml.v3 decode the timestamp into a Go string. Swift receives and draws the date. The schema requires a string and the build should ask for quotes, as it does for an unquoted numeric label.
- evidence: read
- severity: low
- fix: internal/spec/node/string.go
- size: function
- cause: string decoder accepts the timestamp scalar tag
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 1 findings, files read: 4 -->
