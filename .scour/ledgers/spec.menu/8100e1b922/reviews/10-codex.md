## An interpolated quit button can masquerade as Cancel and terminate the app
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: Set a quit button's text to `{{'Cancel'}}`, or to a watch's output that sometimes reads Cancel. Validation checks the template source, then the emitter renders that string as a quitting choice and the runtime appends another Cancel. Clicking the configured Cancel terminates the app. An interpolation resolving to an empty string likewise produces a choice with no valid label.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: label validation before interpolation
- confidence: sure

## An explicitly false header blocks an otherwise valid shortcut or toggle
- where: internal/spec/menu/look.go:88 (checkLook)
- scenario: A template-controlled row with `{text: Refresh, run: [refresh], key: cmd+r, header: false}` fails to build. The same happens to a launchagent toggle with `header: false`. The parser rejects both on the presence of a header expression even though this expression cannot make a header.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: tests for header presence instead of whether it can hold
- confidence: sure

## A run action cannot supply its command as a template hole
- where: internal/spec/menu/menu.go:393 (actionFrom)
- scenario: With an exists watch named `ready`, use `run: ["{{ready.ok ? '/usr/bin/true' : '/usr/bin/false'}}"]`. The menu action syntax and editor schema accept an argv string with a hole, and both possible commands are nonempty. Build validation removes the hole before checking the command and reports an empty argv element. The Swift emitter could lower the argument and the runtime could execute either resulting path.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go, internal/spec/validate.go
- size: function
- cause: tests the literal remainder as the complete command
- confidence: sure

## A search field silently accepts label options written with empty values
- where: internal/spec/menu/menu.go:348 (checkField)
- scenario: Convert a menu item into `{field: Search, text: "", subtitle: "", badges: [], open: 'https://example.com/?q={{query}}'}`. The schema reference excludes label and badge options on fields. The parser checks decoded contents, so it accepts these keys and the emitter drops them. The same occurs for an explicit empty `menu: []`.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: checks decoded zero values instead of key presence
- confidence: sure

## Clearing a quit rule's buttons silently replaces them with the default Quit
- where: internal/spec/menu/quit.go:36 (rawQuitRule)
- scenario: Leave `buttons:` with no value while editing a rule that stops a service on quit. The schema requires the written value to be a list. Decoding into a slice accepts null, so the emitted prompt offers a default Quit with no service action instead of reporting the incomplete edit.
- evidence: read
- severity: low
- size: function
- cause: typed YAML slice erases explicit null
- confidence: sure

## A literal empty weight passes the build and fails editor validation
- where: internal/spec/menu/look.go:41 (parseLook)
- scenario: Set a row's `weight: ""` while editing its appearance. The editor schema allows the named weights and templates containing a hole. The parser treats a written empty string as omission, so the emitted item uses its default font. A dynamic hole that resolves to empty already has a separate documented fallback.
- evidence: read
- severity: low
- size: line
- cause: empty string and omission share the validation path
- confidence: sure

## Swift actions reject valid identifiers containing accented letters
- where: internal/spec/menu/menu.go:502 (parseSwiftAction)
- scenario: A Swift source declares `struct Café { static func ouvrir() {} }` and the menu specifies `swift: Café.ouvrir`. The documented Type.method form names a valid static method, but parsing stops before emitting the call because the identifier pattern allows only ASCII.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: design
- cause: ASCII-only Swift identifier pattern
- confidence: sure

## An unfinished text value can build an unlabeled action
- where: internal/spec/menu/menu.go:251 (parseItem)
- scenario: Leave `text:` empty on a row that still has `run: [refresh]`. The documented `text` type and editor schema require a string when the key is written. The parser turns the YAML null into an empty string, and the Swift emitter adds an enabled action with no title. An explicitly empty string remains available for a deliberately unlabeled row.
- evidence: read
- severity: low
- size: line
- cause: optional string parser conflates null with omission
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 8 findings, files read: 6 -->
