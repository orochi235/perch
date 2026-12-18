## Quit buttons accept menu presentation keys and silently discard them
- where: internal/spec/menu/quit.go:66 (parseQuitButton)
- scenario: A quit rule with `buttons: [{text: Quit, enabled: false}]` builds and offers a clickable Quit button. A quit button accepts a label and an optional action, so the unsupported setting should fail the build. The same path drops toggle, icon, badges, size, weight, indent, subtitle, key, header, gutter and separator, including any invalid expressions in them.
- evidence: read
- severity: medium
- fix: internal/spec/menu/quit.go
- size: function
- cause: shared menu item decoder with incomplete button key checks
- confidence: sure

## Field indentation bypasses expression validation and never reaches Swift
- where: internal/spec/menu/menu.go:304 (checkField)
- scenario: A search field with `indent: missingName` passes parsing and builds. The field branch emits its placeholder and action directly, bypassing itemLook, so the expression is never checked and a valid literal indent is ignored too. Unsupported indentation should fail at build time.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: incomplete search field appearance validation
- confidence: sure

## An empty search placeholder changes the kind of row
- where: internal/spec/menu/menu.go:253 (parseItem)
- scenario: `{field: "", run: [onto, find, "{{query}}"]}` describes a search field with a blank placeholder but fails lowering because the item takes the ordinary action path, where query is undefined. With a static command it instead builds an unlabeled action row. An empty string is a valid placeholder and should still select the field variant.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: empty placeholder doubles as the field presence marker
- confidence: sure

## A constant CEL expression cannot select the default font size
- where: internal/spec/menu/look.go:29 (parseLook)
- scenario: A template author sets `size: "0"` to select the system menu font. The schema allows a CEL expression yielding zero or less, and the Swift font code treats those values as the default. The parser rejects the constant as outside 6 to 32, even though an expression such as `w.ok ? 0 : 0` reaches the default on both branches.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go, internal/spec/node/number.go
- size: function
- cause: scalar tag discarded before literal range checks
- confidence: sure

## Login preference actions disappear when the watched plist is absent
- where: internal/spec/menu/verbs.go:14 (verbGuard)
- scenario: Remove a watched agent's plist while leaving its login setting disabled in launchd. The watcher still reads enabled as false, but `agent: worker.enable` disappears even though the documented condition for it is disabled. The runtime enable and disable actions address only the launchd label and never read the plist. The separate toggle is documented to require installation.
- evidence: read
- severity: medium
- fix: internal/spec/menu/verbs.go
- size: line
- cause: plist presence added to the one-way login preference guards
- confidence: sure

## A blank action value silently turns a menu item into a label
- where: internal/spec/menu/menu.go:326 (actionFrom)
- scenario: While wiring a menu, an author leaves `{text: Open dashboard, open: ""}` as a placeholder, or passes an empty template argument into the action. The item builds as a disabled label because the empty target is treated as omission. An explicitly supplied action without a target should fail the build. Empty agent, swift and window values take the same path.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/spec/menu/quit.go
- size: function
- cause: zero-value strings conflate absent action keys with invalid arguments
- confidence: sure

## An argv with a blank executable builds and fails on every click
- where: internal/spec/menu/menu.go:326 (actionFrom)
- scenario: `{text: Refresh, run: ["", "--refresh"]}` passes the runtime-independent validation because it has two arguments. The emitted action hands an empty executable name to the process runner, so clicking can only fail. A literal blank executable can be rejected at build time without disallowing an empty argument after a valid executable.
- evidence: read
- severity: low
- fix: internal/spec/validate.go
- size: line
- cause: argument count is checked without checking the executable
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 7 findings, files read: 6 -->
