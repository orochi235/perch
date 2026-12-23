## A Swift action's type can be shadowed by the generated menu array
- where: internal/backend/swiftappkit/render/menu.go:269 (action)
- scenario: Define a valid Swift type `enum menu { static func reload() {} }` in Sources and add a row with `swift: menu.reload`. The parser accepts this dotted identifier. The emitted reference is inside the scope of `var menu: [MenuNode]`, so Swift resolves the receiver to the array and rejects the generated app. A field action has the same problem with the closure emitted on line 267.
- evidence: read
- severity: low
- size: function
- cause: unqualified user type references share a scope with generated locals
- confidence: sure

## Quit button labels bypass menu text interpolation
- where: internal/backend/swiftappkit/render/quit.go:49 (emitQuit)
- scenario: With a launchagent watch `svc`, give a quit button `text: "Stop {{svc.label}} and quit"`. The documented button text uses the menu item key, but the renderer passes a literal to QuitChoice and NSAlert displays the braces. A misspelling such as `{{svc.lable}}` also escapes build-time expression checking on this path.
- evidence: read
- severity: medium
- size: line
- cause: button text is quoted directly instead of lowered as a template
- confidence: sure

## An empty each expression silently turns a repeater into a single row
- where: internal/backend/swiftappkit/render/menu.go:86 (item)
- scenario: Set a menu item to `{text: Refresh, each: "", run: [refresh]}` while editing what it iterates. The parser stores the empty string, so the renderer skips LowerList and emits one actionable row. A present each key requires a list expression and should fail the build when empty.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: an empty expression and an omitted key share the same value
- confidence: sure

## Empty menu conditions silently take their omitted defaults
- where: internal/backend/swiftappkit/render/look.go:42 (itemLook)
- where: internal/backend/swiftappkit/render/menu.go:125 (item)
- scenario: A command row with `enabled: ""` builds and remains clickable because no enabled override reaches Draw.enable. Likewise, `header: ""` and `separator: ""` silently drop the respective behavior. Each supplied key requires a condition and an empty value should fail the build, as it does for when.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/spec/menu/look.go
- size: function
- cause: optional string fields discard the distinction between absent and empty conditions
- confidence: sure

## Files read

internal/backend/swiftappkit/render/badge.go
internal/backend/swiftappkit/render/face.go
internal/backend/swiftappkit/render/look.go
internal/backend/swiftappkit/render/menu.go
internal/backend/swiftappkit/render/quit.go
internal/backend/swiftappkit/render/render.go
internal/backend/swiftappkit/render/results.go
internal/backend/swiftappkit/render/states.go

<!-- done: 4 findings, files read: 8 -->
