## An explicit false quit action silently becomes a label
- where: internal/spec/menu/menu.go:436 (actionFrom)
- scenario: `{text: Quit helper, quit: false}` builds as an inert row alongside the automatically added Quit item. The action only accepts true and should fail the build. A false quit key can also sit alongside a second action without triggering the one-action rule.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: action presence inferred from the boolean value
- confidence: sure

## Search fields accept and silently discard explicit label keys
- where: internal/spec/menu/menu.go:348 (checkField)
- scenario: `{field: Search, text: "", subtitle: "", badges: [], run: [find, "{{query}}"]}` builds as a search field. The schema forbids the label and label styling keys on fields. The checks treat an explicit empty label, subtitle, weight or badges list as if the key were absent.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: function
- cause: forbidden keys checked by decoded value instead of presence
- confidence: sure

## Swift hooks reject valid identifiers with non-ASCII letters
- where: internal/spec/menu/menu.go:502 (parseSwiftAction)
- scenario: A user defines `static func ouvrirPréférences()` on `Réglages` in Sources and writes `swift: Réglages.ouvrirPréférences`. Both identifiers are valid in Swift and fit the documented Type.method form, but perch refuses the action before the backend can emit the method reference.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: function
- cause: Swift identifier check restricted to ASCII
- confidence: sure

## An interpolated quit button can be labeled Cancel and still quit
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: A quit rule has a button with `text: "{{labels.out}}"`, and the run watch named labels returns Cancel. The build checks the raw template, and the runtime shows two Cancel buttons. The first one quits, or runs its configured action and then quits. A blank watch value can also produce a blank quit button. The schema forbids both resolved labels.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: button label constraints checked only before interpolation
- confidence: sure

## An explicitly false header flag prevents ordinary shortcut and toggle rows
- where: internal/spec/menu/look.go:88 (checkLook)
- scenario: `{text: Refresh, header: false, key: cmd+r, run: [refresh]}` fails with “a section header takes no key” even though the row can never be drawn as a header. A launchagent toggle with `header: false` is similarly refused. Omitting the flag gives the same rendering and allows both rows.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go
- size: function
- cause: header restrictions triggered by condition presence even when it is literally false
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 5 findings, files read: 6 -->
