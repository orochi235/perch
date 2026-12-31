## An interpolated Quit button can impersonate Cancel
- where: internal/spec/menu/quit.go:89 (parseQuitButton)
- scenario: Put `{text: "{{'Cancel'}}"}` in a quit rule. The raw template passes the label check in `Spec.validateQuit`. The renderer evaluates it and `Quit.should` adds it alongside the implicit Cancel, so clicking the first Cancel quits. A template resolving to an empty string likewise produces a blank quitting button, despite the documented label restrictions. Reject statically invalid labels at build time and keep dynamically invalid labels from being presented as quitting choices.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: label validation sees the template source only
- confidence: sure

## A null quit button list silently selects the default Quit button
- where: internal/spec/menu/quit.go:36 (rawQuitRule)
- scenario: Write `app.quit: [{confirm: "Quit?", buttons:}]` within the app block while filling in a custom prompt. YAML decoding leaves the Go slice nil and the emitted alert supplies a Quit button. A written `buttons` must be a list, and the documented default applies when the list is omitted.
- evidence: read
- severity: low
- size: function
- cause: slice decoding erases the distinction between null and absent
- confidence: sure

## Search fields accept and discard forbidden label keys
- where: internal/spec/menu/menu.go:348 (checkField)
- scenario: Set `{field: Search, text: "", subtitle: "", badges: [], run: [find, "{{query}}"]}`, for example when extending a shared YAML mapping. The parser tests the decoded values and accepts the row, then the field renderer emits only the placeholder and action. The documented field variant takes none of these label keys, so their presence should be rejected.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: field exclusions test decoded content instead of key presence
- confidence: sure

## A command supplied entirely by a template hole fails argv validation
- where: internal/spec/menu/menu.go:388 (actionFrom)
- scenario: Use `run: ["{{it.cmd}}", --status]` on an `each:` driven by a shaped list with an absolute executable path in each row. The argument lowers to a single Swift string and the runner can execute that argv, but `CheckArgv` substitutes empty text for every hole and rejects the resulting empty first argument before lowering. The documented argv and CEL interpolation rules allow the hole to supply the command as one element.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go, internal/spec/validate.go, internal/schema/schema.go
- size: function
- cause: argv validation treats an unknown interpolation as definitely empty
- confidence: sure

## Agent actions and toggles overwrite explicitly empty labels
- where: internal/spec/menu/verbs.go:37 (ApplyVerbDefaults)
- scenario: Write `{agent: worker.stop, text: "", icon: stop.circle, badges: [{text: Stop Worker}]}` to show only the icon and badge. Menu items support icon-and-badge-only presentation, and the default verb label is documented for omitted text. The parser collapses omitted and explicitly empty text into the same value, so the renderer receives a new “Stop” label beside the badge. The toggle branch has the same issue.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: design
- cause: text presence is lost before applying defaults
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 5 findings, files read: 6 -->
