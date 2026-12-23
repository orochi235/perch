## A false Quit action silently becomes a label
- where: internal/spec/menu/menu.go:391 (actionFrom)
- scenario: A row written as `{text: Quit, quit: false}` builds successfully as an inert row and perch adds a second Quit row. The schema requires the written quit action to be true, so this should fail the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: action presence inferred from a decoded boolean
- confidence: sure

## An empty each expression silently produces one row
- where: internal/spec/menu/menu.go:241 (parseItem)
- scenario: Clearing a repeated row's expression to `each: ""` while leaving a fixed label and action builds a single actionable row. The written each key needs a list expression. The backend skips list lowering when Each is empty, so the mistake is never diagnosed.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: empty expression and absent key share a zero value
- confidence: sure

## A boolean field placeholder is accepted as display text
- where: internal/spec/menu/menu.go:270 (parseItem)
- scenario: `{field: true, run: [search, "{{query}}"]}` builds a search field labeled “true”. The schema requires a string placeholder. Strict decoding into a Go string coerces the YAML boolean, while node.String already rejects this coercion for other string settings.
- evidence: read
- severity: low
- fix:
- size: line
- cause: scalar coercion in typed YAML decoding
- confidence: sure

## A numeric open target is accepted as a path
- where: internal/spec/menu/menu.go:379 (actionFrom)
- scenario: `{text: Open report, open: 2026}` passes validation and generates an open action for the string “2026”. The documented open target is a string. The decoder coerces the number and validateAction has no Open case to reject it.
- evidence: read
- severity: low
- fix:
- size: function
- cause: scalar coercion in typed YAML decoding
- confidence: sure

## A blank enabled condition turns an action back on
- where: internal/spec/menu/look.go:48 (parseLook)
- scenario: A row with a run action and `enabled: ""` builds as a live action. The same happens with a cleared `enabled:` value. The backend sees an empty string and omits the override, and Draw.enable then defaults to live for an action. A written enabled condition that cannot be evaluated should fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: function
- cause: empty condition and absent override share a zero value
- confidence: sure

## Merging a blank action bypasses the action-presence check
- where: internal/spec/menu/menu.go:354 (checkClickTargets)
- scenario: An item written as `{text: Open report, <<: {open: null}}` builds as an inert label. The same null directly in the item is rejected. YAML decoding applies the merge, but the blank-key check walks only the outer mapping and misses the effective open key.
- evidence: read
- severity: low
- fix:
- size: function
- cause: presence validation ignores YAML merges
- confidence: sure

## A quit button with a whitespace-only label is accepted
- where: internal/spec/menu/quit.go:104 (parseQuitButton)
- scenario: `buttons: [{text: " ", agent: svc.stop}]` under a valid quit rule passes the required-text check and puts a visually unlabeled stop-and-quit button before Cancel. It can also be the default choice. A button needs a visible label to tell the user what it will do.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: line
- cause: required button text checked only for an empty string
- confidence: sure

## A numeric quit button label bypasses string validation
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: `buttons: [{text: 123}]` builds a button labeled “123”, but `confirm: 123` on the same rule is rejected. Both fields take strings. The question is read with node.String and the button label is decoded directly into a Go string, which coerces the number.
- evidence: read
- severity: low
- fix:
- size: function
- cause: inconsistent string decoding within quit prompts
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 8 findings, files read: 6 -->
