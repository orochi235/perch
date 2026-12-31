## A binary-tagged icon can pass the blank-name check
- where: internal/spec/look/icon.go:110 (parseIconName)
- scenario: With `app.icon: !!binary IA==`, the YAML scalar contains the base64 spelling of one space. The build accepts the icon and emits a lookup for a single space, so the app opens with an empty status item. A blank icon is supposed to be rejected, as it is when written as `icon: " "`. The same bypass works in the menu's `{symbol: ...}` form.
- evidence: read
- severity: low
- fix:
- size: function
- cause: blank check runs before YAML scalar decoding
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 1 findings, files read: 4 -->
