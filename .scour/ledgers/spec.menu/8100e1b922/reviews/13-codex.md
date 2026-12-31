## A quit button can interpolate to Cancel and terminate the app
- where: internal/spec/menu/quit.go:97 (parseQuitButton)
- scenario: Give a quit button the text `"{{'Cancel'}}"`, or interpolate a watch field that returns `Cancel`. The build accepts the raw template because the reserved-label check sees the braces. The renderer passes the result to the alert, which adds its own Cancel too. Clicking the interpolated Cancel uses the terminating button's response index and quits, running its action first if present. The reserved label should be enforced after interpolation as well. The same gap permits a template that resolves to an empty or whitespace-only button label.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: quit label validation runs only on the template source
- confidence: sure

## An explicit null button list becomes the default Quit button
- where: internal/spec/menu/quit.go:36 (rawQuitRule)
- scenario: Write `quit: [{confirm: Stop the helper?, buttons: null}]` in the app block. The schema requires an array when buttons is present, but decoding directly to a slice yields the same nil slice as an absent key. The build succeeds and the prompt shows the implicit Quit action. It should reject the malformed list.
- evidence: read
- severity: low
- fix:
- size: function
- cause: decoding to a slice erases an explicit null
- confidence: sure

## An empty font weight passes build validation and silently uses the menu default
- where: internal/spec/menu/look.go:41 (parseLook)
- scenario: Write `{text: Refresh, weight: "", run: [refresh]}`. The schema admits listed weight names and templates. The parser bypasses the check for the empty string and the renderer omits the weight. An invalid literal should be rejected at build time. A weight template that evaluates to an empty string can still use the documented default.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the validator tests the decoded value for presence
- confidence: sure

## Explicit null menu labels and subtitles pass string validation
- where: internal/spec/menu/menu.go:251 (parseItem)
- scenario: Write `{text: null, open: /tmp}` or give a labeled row `subtitle: null`. Both keys require strings. The parser uses a reader that maps YAML null to the empty string, so the build succeeds and emits an untitled action or silently drops the subtitle. An explicit null should be rejected while omission and an empty string remain valid.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go
- size: line
- cause: optional string reader conflates null and omission
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 4 findings, files read: 6 -->
