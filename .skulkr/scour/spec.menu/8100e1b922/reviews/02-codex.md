## A search field silently discards indent
- where: internal/spec/menu/menu.go:304 (checkField)
- scenario: Add `indent: 2` to the documented GitHub search field. The parser accepts it, but render.field emits only the placeholder and action, and Draw.menu constructs the field without applying Look. Reject the unsupported option at build time or honor it.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Menu.swift if supporting indentation
- size: line
- cause: incomplete field appearance validation
- confidence: sure

## Quit buttons silently accept menu-only options
- where: internal/spec/menu/quit.go:66 (parseQuitButton)
- scenario: Moving a labeled command into a quit prompt with `key: cmd+r` or `enabled: false` builds successfully. QuitButton keeps only Text and Action, so the shortcut disappears and the button remains actionable. The button mapping should reject keys outside its label and supported actions.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go if sharing action fields
- size: design
- cause: quit buttons decode the full menu item shape
- confidence: sure

## An empty open action becomes an inert menu label
- where: internal/spec/menu/menu.go:333 (actionFrom)
- scenario: Set `open: ""` on a labeled menu item while filling in its destination. The parser constructs ActionNone and the renderer emits a disabled label. A declared action with no target should fail the build.
- evidence: read
- severity: medium
- size: function
- cause: zero value conflates action presence with contents
- confidence: sure

## A literal header can bypass the action restriction with whitespace
- where: internal/spec/menu/look.go:71 (checkLook)
- scenario: Write `header: " true "` alongside a run action. The exact-text check accepts it, CEL lowers it to true, and tidy removes the action on every render. The equivalent `header: true` fails the build.
- evidence: read
- severity: low
- size: line
- cause: literal check ignores expression whitespace
- confidence: sure

## An empty search placeholder strips the search field
- where: internal/spec/menu/menu.go:251 (parseItem)
- scenario: Change the documented GitHub search field to `field: ""` to leave its placeholder blank. The compiled item loses the field variant, so the URL is lowered outside a query scope and the valid action's `query` reference fails. With a static action the same mapping builds as a regular menu item instead.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/preview if updating field consumers
- size: design
- cause: placeholder text doubles as the field discriminant
- confidence: sure

## An explicitly empty shortcut passes the build and disappears
- where: internal/spec/menu/hotkey.go:78 (ParseHotkey)
- scenario: Leave `app.hotkey: ""` or `key: ""` on a menu action. The documented shortcut grammar requires a key, and the editor schema rejects the empty string, but the build treats it as an omitted shortcut and generates no binding.
- evidence: read
- severity: low
- fix: internal/spec/spec.go, internal/spec/menu/menu.go, internal/spec/menu/look.go
- size: design
- cause: shortcut callers discard presence information
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 6 findings, files read: 6 -->
