## YAML merges bypass the check for empty actions
- where: internal/spec/menu/menu.go:354 (checkClickTargets)
- scenario: Write a menu row as `{text: Open folder, <<: {open: ""}}`. Strict YAML decoding applies the merge, but the empty-action check only examines the outer keys. The decoded empty string becomes ActionNone and the backend emits an inert label. The equivalent row with a direct `open: ""` is rejected.
- evidence: read
- severity: medium
- fix: internal/spec/node/strict.go
- size: function
- cause: action presence checked before YAML merge resolution
- confidence: sure

## A numeric search placeholder is accepted as a string
- where: internal/spec/menu/menu.go:272 (parseItem)
- scenario: Write `{field: 123, open: "/tmp/{{query}}"}`. Strict decoding into a Go string coerces the YAML integer to "123", and the renderer emits that placeholder. The documented string type should require quoting the number.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: coercing scalar decoder for a string field
- confidence: sure

## Quit button labels have weaker type checks than prompt text
- where: internal/spec/menu/quit.go:89 (parseQuitButton)
- scenario: In a quit rule, `buttons: [{text: true}]` emits a button labeled "true" because the decoder coerces the boolean into a Go string. The prompt's `confirm: true` is refused by node.String. The button label is also a string and should require quoting.
- evidence: read
- severity: low
- fix: internal/spec/menu/quit.go
- size: function
- cause: quit labels bypass strict string parsing
- confidence: sure

## Clearing an each expression changes a repeated action into a single action
- where: internal/spec/menu/menu.go:241 (parseItem)
- scenario: Replace the list expression on a repeated maintenance item with a blank `each:`, leaving the label and its fixed `run: [make, refresh]` unchanged. YAML decodes the null into an empty string, so the renderer skips list lowering and emits a single actionable row. A written `each:` must name a list and should fail the build when cleared.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: function
- cause: omitted and empty each expressions collapse to the same value
- confidence: sure

## A gutter setting can be attached to a row that has no submenu
- where: internal/spec/menu/look.go:45 (parseLook)
- scenario: Write `{text: Refresh, run: [make, refresh], menu: [], gutter: false}`. The presence of the empty menu key satisfies the gutter check. The renderer emits an ordinary action and only uses the gutter setting for actual submenus, so the setting is silently dropped. The same gutter setting without the empty list already fails validation.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: submenu existence checked by YAML key presence
- confidence: sure

## A custom Cancel button quits the app beside the real Cancel button
- where: internal/spec/menu/quit.go:104 (parseQuitButton)
- scenario: Add `buttons: [{text: Cancel}, {text: Quit Helper}]` to a quit prompt expecting the usual confirmation choices. The runtime appends its own Cancel, so the dialog shows two identically labeled buttons. The first is the default and choosing it terminates the app, while the last cancels. Reject the reserved label at build time so the implicit Cancel is unambiguous.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/schema/schema.go
- size: line
- cause: custom choice labels can duplicate the implicit cancel action
- confidence: sure

## Parenthesizing a literal header allows an unreachable Quit action
- where: internal/spec/menu/look.go:70 (checkLook)
- scenario: Write `{text: Quit, header: "(true)", quit: true}` as the only custom Quit row. The literal-text guard accepts it, AddQuit sees a Quit action and suppresses the fallback, and CEL lowers the parenthesized literal to true. The runtime strips the action and draws a header. The equivalent `header: true` form is correctly rejected.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/look.go
- size: function
- cause: literal header check compares source spelling
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 7 findings, files read: 6 -->
