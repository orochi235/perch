## A null or empty each silently draws one row
- where: internal/spec/menu/menu.go:239 (parseItem)
- scenario: A user leaves `each:` blank while writing a repeated menu row such as `{text: Refresh, each: "", run: [refresh]}`. The empty value becomes indistinguishable from an omitted key, so render/menu.go skips LowerList and emits one live Refresh item. A written list expression with no value should fail the build, like a blank when.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: expression presence lost during decoding
- confidence: sure

## A search field accepts numbers, booleans and null as placeholders
- where: internal/spec/menu/menu.go:271 (parseItem)
- scenario: `{field: true, run: [find, "{{query}}"]}` builds and draws a field with the placeholder "true". A bare `field:` also builds and draws a field with no placeholder. The schema requires a string and documents the explicit empty string for a placeholder-free field.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: YAML coercion into a Go string
- confidence: sure

## A gutter setting is accepted on an item that can never open a submenu
- where: internal/spec/menu/look.go:45 (parseLook)
- scenario: `{text: Reload, menu: [], gutter: false, run: [refresh]}` passes the gutter check because the menu key exists, then passes the action check because the parsed list is empty. The renderer emits a normal action item and the runtime never uses its gutter setting. The submenu-only setting should be rejected.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: checks key presence instead of submenu contents
- confidence: sure

## A parenthesized true header silently discards its action
- where: internal/spec/menu/look.go:71 (checkLook)
- scenario: Changing `{text: Reload, header: true, run: [refresh]}` to `header: '(true)'` turns a build error into a permanent header with no Reload action. CEL parses the parenthesized literal as the same boolean, and the Swift menu drops the action every time. Literal true should be rejected consistently.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: textual comparison for a CEL boolean literal
- confidence: sure

## A whitespace-only quit button can run an action with no visible label
- where: internal/spec/menu/quit.go:104 (parseQuitButton)
- scenario: `app.quit: [{confirm: Quit now?, buttons: [{text: " ", run: [stop-worker]}]}]` builds. Validation only checks for the empty string, and the runtime passes the space verbatim to NSAlert as the first and default button. Enter can run the stop command without a visible label identifying the choice. A blank button label should fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: line
- cause: required-label check does not trim whitespace
- confidence: sure

## A YAML merge can hide an empty action from the click-target check
- where: internal/spec/menu/menu.go:354 (checkClickTargets)
- scenario: `menu: [{text: Reload, <<: {run: null}}]` builds a disabled Reload label. YAML decoding applies the merge, but checkClickTargets only scans the outer map and sees the merge key. The merged null becomes a nil argv and disappears. The direct spelling `run: null` fails the build as documented. Quit buttons share this path.
- evidence: read
- severity: medium
- fix: internal/spec/node/alias.go, internal/spec/menu/quit.go
- size: function
- cause: scans raw keys after decoding merged fields
- confidence: sure

## Legacy YAML strings can turn a label into a Quit action
- where: internal/spec/menu/menu.go:391 (actionFrom)
- scenario: `{text: Exit, quit: "yes"}` fails the editor schema's boolean check but builds an app whose Exit item calls terminate. yaml.v3 coerces the string to true when decoding into the Go bool. Require a YAML boolean before interpreting it as Quit.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: YAML 1.1 compatibility coercion
- confidence: sure

## Standard YAML boolean spellings fail in menu conditions
- where: internal/spec/menu/menu.go:162 (itemFields)
- scenario: `{text: Reload, enabled: TRUE, run: [refresh]}` contains a valid YAML boolean and passes the editor schema. Decoding it into a Go string preserves the spelling TRUE. The Swift emitter passes it to CEL as an identifier and the build fails instead of producing an enabled row. The same conversion affects header and separator.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go
- size: function
- cause: YAML booleans lowered from raw spelling
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 8 findings, files read: 6 -->
