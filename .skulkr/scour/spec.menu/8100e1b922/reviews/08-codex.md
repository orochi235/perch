## An explicit quit: false becomes an inert menu row
- where: internal/spec/menu/menu.go:391 (actionFrom)
- scenario: Write `{text: Exit, quit: false}`. The build accepts it and renders Exit as a disabled label because only true sets ActionQuit. The action table allows only true, so the build should reject the row.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: function
- cause: boolean zero value erases an explicitly written action
- confidence: sure

## A menu item can supply a POST URL without a JSON body
- where: internal/spec/menu/menu.go:383 (actionFrom)
- scenario: Write `{text: Refresh, post: {url: "https://example.com/refresh"}}`. Validation checks only the URL, node.JSON returns an empty string for the absent body, and Actions.swift sends empty bytes marked application/json. The documented action takes a URL and a YAML body, so a missing body should fail the build. Explicit `body: null` can express a JSON null.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: line
- cause: missing body and serialized body share the same unchecked path
- confidence: sure

## A merged empty action bypasses the check for empty click targets
- where: internal/spec/menu/menu.go:354 (checkClickTargets)
- scenario: Write `- {<<: {open: null}, text: Open dashboard}`. Strict YAML decoding merges the open key into the action fields, while the empty-action check sees only the outer merge key. Open decodes to an empty string, and the emitted row is disabled instead of the build flagging the empty action. The same helper also runs on quit buttons, where a merged empty action turns into a button that simply quits.
- evidence: read
- severity: low
- fix: internal/spec/menu/quit.go
- size: function
- cause: presence checks inspect raw pairs while decoding uses merged keys
- confidence: sure

## A search field accepts a numeric placeholder
- where: internal/spec/menu/menu.go:272 (parseItem)
- scenario: Write `{field: 123, run: [echo, "{{query}}"]}` after omitting the quotes around a numeric placeholder. The scalar is decoded into a Go string and emitted as placeholder text. The schema requires a string, and node.String already rejects this YAML coercion for other string fields.
- evidence: read
- severity: low
- fix:
- size: line
- cause: direct YAML string decoding coerces scalar types
- confidence: sure

## A quit button accepts non-string text
- where: internal/spec/menu/quit.go:81 (rawQuitButton)
- scenario: Write `buttons: [{text: true}]` under a valid quit rule. YAML decoding turns true into the string "true", so the required-text validation passes and the alert shows a button labeled true. Button text is specified as a string, so the build should reject the boolean.
- evidence: read
- severity: low
- fix:
- size: function
- cause: direct YAML string decoding coerces scalar types
- confidence: sure

## Clearing enabled silently makes an action live again
- where: internal/spec/menu/look.go:47 (parseLook)
- scenario: Leave `enabled:` blank while replacing a condition on a destructive run item. itemFields decodes the null into an empty string, itemLook omits the condition, and Draw.enable defaults the action to live. A written condition without a value should stop the build, as an empty when does.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: function
- cause: decoding into a string loses the distinction between null and absent
- confidence: sure

## An empty each silently turns a repeated row into one ordinary row
- where: internal/spec/menu/menu.go:242 (parseItem)
- scenario: Clear the list expression from an item with a constant label and action, leaving `each:` on its own line. The decoder maps null to an empty string and render/menu.go skips LowerList, so the item appears once even before any job exists. A written each requires a list expression and should fail the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the parser uses one empty string for an omitted key and a missing expression
- confidence: sure

## An always-disabled Quit suppresses the only working Quit for an accessory app
- where: internal/spec/menu/quit_item.go:17 (quits)
- scenario: In a widget with no window, leave `{text: Quit, quit: true, enabled: false}` as its only quit row. AddQuit counts the action, then Draw.enable disables it on every open. The widget has no Dock tile or main-menu quit route. The build should refuse an explicitly unusable quit item or supply a usable fallback.
- evidence: read
- severity: medium
- fix: internal/spec/menu/look.go
- size: function
- cause: fallback suppression counts an action that cannot be activated
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 8 findings, files read: 6 -->
