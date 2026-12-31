## Literal plain badges accept an explicitly empty background
- where: internal/spec/look/badge.go:114 (parseBadge)
- scenario: Add `badges: [{text: Ready, plain: true, bg: ""}]` to a menu item. The parser accepts it because the decoded background is empty. The Swift emitter carries that background into the badge and the plain rendering path ignores it. The schema reference says plain badges take no `bg` and reserves the exception for a condition in a hole, so this spec should fail at build time.
- evidence: read
- severity: low
- fix: internal/schema/schema.go, internal/schema/schema_test.go
- size: line
- cause: background value checked in place of key presence
- confidence: sure

## Binary-tagged whitespace bypasses the required icon-name check
- where: internal/spec/look/icon.go:111 (parseIconName)
- scenario: Set `app.icon: !!binary IA==` in an otherwise valid app. The blank check sees the nonempty base64 spelling, then yaml.v3 decodes it into a single space through `node.String`. The app's required-icon check sees a nonempty symbol, and the Swift emitter writes `MenuIcon.symbol(" ")`, so the status item has no image. The equivalent `icon: " "` is refused at build time. The menu symbol mapping has the same pre-decode blank check.
- evidence: read
- severity: low
- fix: internal/spec/node/string.go
- size: line
- cause: blank check runs before scalar decoding
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 2 findings, files read: 4 -->
