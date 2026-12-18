## Search fields accept indent expressions that never get checked or used
- where: internal/spec/menu/menu.go:304 (checkField)
- scenario: Add `indent: missing.depth` to the documented GitHub search field. The build succeeds and the field is unindented. The unsupported setting should produce a build error.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: indent omitted from field exclusions
- confidence: sure

## An action inside a repeated submenu can get a duplicated shortcut
- where: internal/spec/menu/look.go:54 (checkLook)
- scenario: Add `key: cmd+l` to the Logs item in the documented per-job submenu. With two jobs, both Logs actions receive the same shortcut even though the schema rules out assigning one shortcut to multiple instances of a repeated item.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/spec/validate.go
- size: function
- cause: shortcut validation ignores ancestor repetition
- confidence: sure

## Quit buttons silently discard toggle and presentation settings
- where: internal/spec/menu/quit.go:66 (parseQuitButton)
- scenario: Write a quit button as `{text: Start at Login, toggle: svc.enabled}`. The parser accepts it, but the button just quits and does not flip the setting. Unsupported item keys should be rejected, including known row presentation keys such as `enabled`.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: quit buttons decode the full menu-item field set
- confidence: sure

## An empty search placeholder turns the field into an ordinary action
- where: internal/spec/menu/menu.go:251 (parseItem)
- scenario: Set `field: ""` on a search row to omit placeholder text. An action using `query` then fails to lower because the emitter sees an ordinary action, while a static action becomes a blank menu row. The empty placeholder should preserve the field or be rejected explicitly.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: placeholder text doubles as the field discriminator
- confidence: sure

## Explicit empty action values can silently turn actions into labels
- where: internal/spec/menu/menu.go:326 (actionFrom)
- scenario: Leave `open:` empty on an Open Dashboard row during configuration. The build accepts the row as a disabled label. An explicitly supplied action with no target should fail validation. Empty values for other string action keys and `run: null` are lost in the same dispatch.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: action presence inferred from decoded zero values
- confidence: sure

## A literal zero font size is rejected instead of selecting the menu default
- where: internal/spec/menu/look.go:30 (parseLook)
- scenario: Set `size: 0` on a row to use the menu font as documented. The build rejects it as outside 6 to 32, while a CEL expression evaluating to zero reaches the runtime and uses the default.
- evidence: read
- severity: low
- fix: internal/spec/node/number.go, internal/schema/schema.go
- size: function
- cause: literal range check excludes the default-size sentinel
- confidence: sure

## Quoting and padding a constant header bypasses the no-action rule
- where: internal/spec/menu/look.go:69 (checkLook)
- scenario: Use `header: " true "` beside `run: [refresh]`. The literal comparison misses the constant, CEL lowers it to true, and runtime tidy discards the action on every redraw. The equivalent `header: true` is rejected.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: unnormalized constant comparison
- confidence: sure

## Login policy actions disappear when the LaunchAgent plist is missing
- where: internal/spec/menu/verbs.go:14 (verbGuard)
- scenario: A LaunchAgent plist has been removed but its disabled override remains. A row with `agent: svc.enable` stays hidden even though the watch reports disabled. The reference promises Enable while disabled, and the runtime enable action only uses the launchd target. Disable has the symmetric extra restriction. The installed check is documented separately for toggle rows.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: login policy guards require a plist they never use
- confidence: sure

## A guarded final quit rule is accepted despite the required fallback
- where: internal/spec/menu/quit.go:38 (ParseQuit)
- scenario: Remove the bare fallback from the documented two-rule quit prompt. Perch builds, and when the service is unloaded, generated renderQuit returns nil and quits without asking. The reference says the last rule is bare, so the incomplete block should fail at build time.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: line
- cause: quit validation checks fallback order but never requires a fallback
- confidence: sure

## Files read

internal/spec/menu/hotkey.go
internal/spec/menu/look.go
internal/spec/menu/menu.go
internal/spec/menu/quit.go
internal/spec/menu/quit_item.go
internal/spec/menu/verbs.go

<!-- done: 9 findings, files read: 6 -->
