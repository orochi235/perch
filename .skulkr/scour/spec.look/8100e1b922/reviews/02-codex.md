## Inline badges reject interpolated placement
- where: internal/spec/look/badge.go:98 (parseBadge)
- scenario: An each row uses `at: "{{it.urgent ? 'start' : 'end'}}"` on a badge. The schema says each inline badge field takes holes, but the parser rejects this before CEL lowering. The side should follow the row.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go
- size: function
- cause: placement is validated and emitted as a literal
- confidence: sure

## Inline badges reject interpolated plain styling
- where: internal/spec/look/badge.go:46 (rawBadge)
- scenario: An each row takes `plain: "{{it.compact}}"` from a declared boolean field and supplies no background. The schema says each inline badge field takes holes, but strict YAML decoding rejects the string before CEL sees it. Expression-backed badge lists already let data choose plain styling.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/badge.go
- size: design
- cause: plain styling only has a YAML boolean representation
- confidence: sure

## A multiline interpolation is rejected in menu icon and badge colors
- where: internal/spec/look/icon.go:116 (checkColor)
- scenario: A YAML literal block for fg contains an opening `{{`, a line break, and `it.live ? 'green' : 'red' }}` on the next line. LowerTemplate accepts the whitespace inside that hole, but checkColor sees no hole and rejects the whole value as an invalid literal color.
- evidence: read
- severity: low
- size: function
- cause: the validation regexp cannot span a newline
- confidence: sure

## Asset validation rejects holes the template compiler can lower
- where: internal/spec/look/icon.go:106 (parseIconName)
- scenario: A menu item uses `asset: "{{it.name == 'a}}b' ? 'folder' : 'tray'}}"` for two existing assets. The parser consumes through the braces inside the CEL string and rejects the remaining expression as filename characters. LowerTemplate skips braces inside strings and would interpolate a valid name. A YAML literal block that splits the expression across lines also fails here.
- evidence: read
- severity: low
- fix: internal/celswift/template.go
- size: design
- cause: asset validation and lowering disagree on hole boundaries
- confidence: sure

## An empty status condition becomes an unconditional match
- where: internal/spec/look/status.go:70 (ParseStatus)
- scenario: A final rule written as `{when: "", dim: true}` builds and dims the status item whenever earlier rules miss. The schema makes omission the unconditional form. An explicitly empty condition is invalid CEL and should fail the build.
- evidence: read
- severity: medium
- size: function
- cause: a decoded empty string also represents an omitted condition
- confidence: sure

## An empty status badge expression bypasses build validation
- where: internal/spec/look/status.go:70 (ParseStatus)
- scenario: A user writes `badge: ""` to specify an empty badge. This is an empty YAML string containing no CEL expression. The generated face leaves the badge blank and the build succeeds because emitFace skips empty strings. To specify an empty result the badge value must contain a CEL string literal, as in `badge: '""'`.
- evidence: read
- severity: low
- size: function
- cause: a decoded empty string also represents an omitted badge
- confidence: sure

## A blank scalar icon silently drops the requested override
- where: internal/spec/look/icon.go:83 (parseIconName)
- scenario: A status rule has `icon: ""`, or a labeled menu item has an icon value left blank. The parser returns a zero Icon and Swift either retains the app icon or omits the menu icon. An explicitly supplied icon with no name should be a build error, as an empty asset mapping already is.
- evidence: read
- severity: low
- size: line
- cause: explicit empty icon values share the omitted icon representation
- confidence: sure

## Hexadecimal opacity literals bypass the range check
- where: internal/spec/look/tint.go:158 (ParseTint)
- scenario: `tint: {color: red, style: chip, opacity: 0x2}` supplies the numeric literal 2 outside the required 0–1 range. ParseFloat fails, CEL lowers it as an integer, and the generated Tint passes 2 to runtime drawing, which clamps it to full opacity. The same value written as `2` fails the build.
- evidence: read
- severity: low
- size: function
- cause: range validation only handles literals accepted by ParseFloat
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 8 findings, files read: 4 -->
