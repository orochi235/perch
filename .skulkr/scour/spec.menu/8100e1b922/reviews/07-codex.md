## A merged empty action bypasses the action presence check
- where: internal/spec/menu/menu.go:354 (checkClickTargets)
- scenario: Write a menu item {text: Open, <<: {open: null}}. Strict YAML decoding applies the merge, but checkClickTargets sees only text and the merge key. Open decodes empty and the emitter makes an inert label. The equivalent direct open key fails the build.
- evidence: read
- severity: low
- fix: internal/spec/node/strict.go
- size: function
- cause: presence check skips effective merged keys
- confidence: sure

## Boolean and numeric quit button labels pass string validation
- where: internal/spec/menu/quit.go:89 (parseQuitButton)
- scenario: Write buttons: [{text: true}] in a valid quit rule. yaml.v3 coerces the boolean into a Go string and validateQuit checks only emptiness. The alert offers a button labeled true whereas the schema requires a string and confirm/detail already enforce that distinction.
- evidence: read
- severity: low
- fix: internal/spec/menu/quit.go
- size: line
- cause: implicit YAML scalar coercion
- confidence: sure

## Clearing each silently turns a repeated command into a single command
- where: internal/spec/menu/menu.go:237 (parseItem)
- scenario: Change {text: Refresh, each: jobs.data.rows, run: [refresh]} to each: null while editing the expression. YAML decodes that to an empty string, and menuGen.item skips LowerList altogether. The app builds and always offers one Refresh row, even when there are no jobs. A written each must name a list or fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: function
- cause: absent and empty repetition expressions share a zero value
- confidence: sure

## A numeric or boolean field placeholder is accepted as text
- where: internal/spec/menu/menu.go:270 (parseItem)
- scenario: Write {field: false, run: [find, "{{query}}"]}. The placeholder decodes through Strict into a Go string, so the Swift emitter creates a search field labeled false. The schema takes a string and documents an explicit empty string for no placeholder, so a boolean should fail the build.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: implicit YAML scalar coercion
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 4 findings, files read: 6 -->
