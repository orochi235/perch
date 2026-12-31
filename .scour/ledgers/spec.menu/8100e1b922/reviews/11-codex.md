## A quit button can render as Cancel and still quit the app
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: Set a quit button's text to `"{{'Cancel'}}"` or to a watch string that currently says Cancel. Validation compares the unexpanded template with Cancel. Swift expands the label and adds the implicit Cancel button too. Clicking the first Cancel quits, and can run its action first. A template that expands to empty or whitespace likewise produces an unlabeled quit choice, although the schema forbids blank button names.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: button names are validated before interpolation and used unchecked afterward
- confidence: sure

## Clearing the quit button list silently enables the default Quit action
- where: internal/spec/menu/quit.go:37 (rawQuitRule)
- scenario: Leave `buttons:` in a quit rule while editing its Stop and Quit choice. YAML null decodes into the same nil slice as an omitted key. The generated prompt offers the default Quit choice without the stop action. A written value that is not a list should fail the build.
- evidence: read
- severity: low
- size: function
- cause: direct slice decoding erases the difference between null and omission
- confidence: sure

## POST bodies lose data when YAML keys become the same JSON key
- where: internal/spec/menu/menu.go:423 (actionFrom)
- scenario: Write a POST body with `{1: numeric, "1": textual}`. The YAML keys have different types, but node.JSON uses their written text as the Go map key and keeps only the later value. Swift receives a JSON body with one key and sends it. Perch should reject the ambiguous body before the overwritten value disappears.
- evidence: read
- severity: low
- fix: internal/spec/node/strict.go
- size: function
- cause: JSON object construction overwrites keys after coercing them to strings
- confidence: sure

## A search field accepts forbidden label keys when their values are empty
- where: internal/spec/menu/menu.go:352 (checkField)
- scenario: Change a label to `{field: Find, text: "", subtitle: "", run: [find-item, "{{query}}"]}` and leave its old label keys behind. Perch accepts it because the decoded strings are empty. Swift emits just the search field and ignores both keys, although the field rules say it takes no text or label styling.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: field validation checks decoded values instead of key presence
- confidence: sure

## Omitting the Quit item's presentation leaves an unlabeled exit control
- where: internal/spec/menu/menu.go:309 (parseItem)
- scenario: Write `menu: [{quit: true}]` on an app without a window. The parser accepts an explicit Quit item without a label, icon or badges. AddQuit suppresses the labeled default and Swift draws a blank action row that quits when selected. A build should reject a Quit item with no visible presentation or give it a default label.
- evidence: read
- severity: medium
- fix: internal/spec/menu/quit_item.go, internal/schema/schema.go
- size: function
- cause: explicit quit detection does not require a usable control
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 5 findings, files read: 6 -->
