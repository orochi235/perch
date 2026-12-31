## A POST silently replaces a run or open action on the same entry
- where: internal/spec/menu/menu.go:410 (actionFrom)
- scenario: A menu item or quit button with both `post: {url: "https://example.com/save"}` and `run: [echo, saved]` builds and sends the POST when selected. The run is discarded. The same happens with `open` in place of `run`. Both forms must fail the build because only one action is allowed.
- evidence: read
- severity: medium
- size: line
- cause: POST is omitted from the action conflict list
- confidence: sure

## An interpolated quit button can show a second Cancel that quits
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: Set a quit button's text to `"{{label.out}}"`, with a run watch named `label` that returns `Cancel`. The source passes the literal label check in validateQuit. emitQuit supplies the interpolated string to Quit.should, which adds it beside the implicit Cancel. Selecting the configured Cancel executes its action and can quit. A blank watch result can likewise create an unlabeled quit choice. The reserved and nonblank label rules must apply to the displayed choice.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: label validation precedes interpolation
- confidence: sure

## A null quit button list silently substitutes the default Quit button
- where: internal/spec/menu/quit.go:36 (rawQuitRule)
- scenario: Leave `buttons:` blank while editing a quit prompt. The slice decodes to nil and the alert uses its implicit Quit button. The schema requires a list for a written buttons key, so this must fail the build.
- evidence: read
- severity: low
- size: function
- cause: slice decoding conflates null and omitted
- confidence: sure

## A missing menu label value builds an empty row
- where: internal/spec/menu/menu.go:251 (parseItem)
- scenario: Write `- text:` while drafting the menu. node.String returns an empty string for YAML null. The emitter adds an empty-title item and the runtime keeps it as a blank row. A written text key requires a string and should fail the build.
- evidence: read
- severity: low
- size: line
- cause: optional string reader conflates null and omitted
- confidence: sure

## Blank menu styling values bypass string and weight validation
- where: internal/spec/menu/look.go:37 (parseLook)
- scenario: In a row with text, write `weight:` or `weight: ""`, or leave `subtitle:` blank. The parser returns an empty look value and the emitter skips it. A written weight must supply a font weight or a template, and a written subtitle must supply a string. These forms should fail the build.
- evidence: read
- severity: low
- size: function
- cause: empty look values are treated as omitted before validation
- confidence: sure

## A null quit prompt detail is silently discarded
- where: internal/spec/menu/quit.go:61 (ParseQuit)
- scenario: A rule with `confirm: Quit?` and a bare `detail:` builds and shows the question without detail. The schema requires a string for a written detail key, so the build should report the null value.
- evidence: read
- severity: low
- size: line
- cause: optional string reader conflates null and omitted
- confidence: sure

## Files read
internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 6 findings, files read: 6 -->
