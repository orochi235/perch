## Editor accepts blank quit prompts and button labels that the build rejects
- where: internal/schema/schema.go:46 (JSON, app.quit)
- scenario: Set `quit: [{confirm: ""}]` under `app`, or set `buttons: [{text: ""}]` on a rule with a valid question. Both satisfy the schema's required string fields. The build rejects the former at `app.quit[0].confirm` and the latter at `app.quit[0].buttons[0].text` in `Spec.validateQuit`.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: line
- cause: required strings have no minimum length
- confidence: sure

## Editor accepts a zoom range with no room to zoom
- where: internal/schema/schema.go:162 (JSON, window.zoom)
- scenario: Set `zoom: {min: 1, max: 1, step: 0.1}` on a window with a valid URL. It passes the schema because 1 meets both inclusive bounds. `Window.validate` rejects it because the minimum must be strictly below the maximum. This is the one equal-endpoint case the other bounds leave open.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: independent bounds permit two endpoints of 1
- confidence: sure

## Editor accepts top-level toggles after their checkmark column is disabled
- where: internal/schema/schema.go:34 (JSON, app.gutter)
- scenario: Declare a launchagent watch named `worker`, set `app.gutter: false`, and put `{toggle: worker.enabled}` directly in `menu`. The editor sees a valid menu item, but `Spec.validateItems` rejects it because its checkmark cannot be drawn. The same combination is already checked for a literal submenu.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: function
- cause: gutter and toggle constraint only checks submenus
- confidence: sure

## Editor accepts window actions when there is no window
- where: internal/schema/schema.go:285 (JSON, menu window action)
- scenario: Use `menu: [{text: Dashboard, window: open}]` in an otherwise valid file with no top-level `window`. The schema accepts the action at any depth, including in a submenu. `Spec.validateAction` rejects it before Swift is emitted since there is no window to open.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: function
- cause: window verbs are checked without the enclosing declaration
- confidence: sure

## Editor accepts shortcuts in submenus repeated by each
- where: internal/schema/schema.go:251 (JSON, menu shortcut exclusion)
- scenario: Use a parent with `each: jobs.data` where `data` is a declared list, and give its submenu `{text: Reload, run: [jobs], key: cmd+r}`. The schema checks the shortcut against the child alone, so it passes. `parseItems` carries the repeated context to the child and `checkLook` rejects a shortcut that every copy would share.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: function
- cause: recursive menu schema loses ancestor each context
- confidence: sure

## Editor rejects command arguments perch passes through as text
- where: internal/schema/schema.go:179 (JSON, argv)
- scenario: Write `run: [sleep, 5]` for a watch or action. The editor rejects the second element as a number, but `node.Strings` deliberately keeps an unquoted number as written, and `node.CheckArgv` accepts the resulting string "5".
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: line
- cause: argv schema requires a YAML string type for every scalar
- confidence: sure

## Editor accepts status artwork with an incompatible inherited tint
- where: internal/schema/schema.go:139 (JSON, status icon and tint exclusion)
- scenario: Use an app symbol with `tint: {color: teal, style: glyph}`, then set `status: [{icon: {asset: busy}}]` with a valid PNG. The editor accepts the rule since the rule itself has no tint. Likewise it accepts a rule that sets glyph tint when the artwork is inherited from the app. `Spec.validate` combines overrides with the app defaults before calling `CheckTint` and rejects both.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: function
- cause: icon and tint compatibility only checked within one mapping
- confidence: sure

## Shared HTTP URL check accepts invalid ports and incomplete IPv6 hosts
- where: internal/schema/schema.go:180 (JSON, httpURL)
- scenario: Set `window.url: "http://localhost:abcd/"` or use the same URL for an HTTP watch or literal POST action. The regex is satisfied by the first character of the host, while `CheckHTTPURL` rejects the malformed port when it parses the entire URL. A missing closing bracket in `http://[::1` passes the editor for the same reason.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: function
- cause: URL regex only tests a prefix of the authority
- confidence: sure

## Editor rejects CEL holes containing escaped quotes in asset names and plain badges
- where: internal/schema/schema.go:260 (JSON, menu asset and badge plain patterns)
- scenario: With a string shape field `it.name`, write the asset string `{{ it.name == 'O\'Reilly' ? 'book' : 'other' }}` as a YAML block scalar, or the badge plain string `{{ it.name == 'O\'Reilly' }}`. The regexes treat the escaped apostrophe as a closing quote and reject the holes. `node.HoleEnd` skips the escape, so the asset name passes `FillHoles` validation or the condition passes `SoleHole`, and the emitter lowers the CEL comparison normally.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: line
- cause: hole regexes have no escape handling inside CEL strings
- confidence: sure

## Editor rejects a multiline CEL hole that supplies a POST URL
- where: internal/schema/schema.go:181 (JSON, postURL)
- scenario: Write a POST URL using a YAML literal block with `{{`, a line containing `'http://localhost:4747/reload'`, and then `}}`. `checkPostURL` accepts the whole hole before the scheme, and `LowerTemplate` can lower its string literal. The editor rejects it because the hole alternative uses a dot that cannot match line breaks.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: single-line regex for a multiline hole
- confidence: sure

## Editor accepts empty size and indent expressions that the parser rejects
- where: internal/schema/schema.go:262 (JSON, menu size and indent)
- scenario: Add `size: ""` or `indent: " "` to a labeled item. The schema accepts any string, while `node.Number` rejects a blank scalar. An author clearing a setting in the editor sees no inline error before the build fails.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: expression branches have no nonblank check
- confidence: sure

## Badge completion says symbol-only badges disappear when their text is empty
- where: internal/schema/schema.go:261 (JSON, badges description)
- scenario: Add `badges: [{symbol: network}]` or let a badge's text hole resolve to empty while keeping a known symbol. The editor description says a badge whose text resolves to nothing is not drawn. The schema itself accepts a symbol without text, and the renderer passes the symbol separately to the runtime, which draws the symbol-only badge.
- evidence: read
- severity: low
- fix:
- size: line
- cause: description omits the symbol when explaining badge visibility
- confidence: sure

## Editor accepts template names that perch refuses before looking for the file
- where: internal/schema/schema.go:124 (JSON, use entries)
- scenario: Put `use: {worker: {my-service: {}}}` in the app file and name the repo template `my-service.yaml`. The use entry passes the schema, which limits the mapping to one key but never checks that key. `expandUse` calls `CheckTemplateName` before lookup and rejects the hyphen.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: line
- cause: template selector mapping has no propertyNames rule
- confidence: sure

## Editor accepts a literal plain badge condition with a background that the build refuses
- where: internal/schema/schema.go:261 (JSON, plain badge background exclusion)
- scenario: Write `badges: [{text: Ready, plain: "{{ true }}", bg: teal}]`. The schema accepts a hole as the value of `plain` and excludes a background only for YAML boolean true. `parsePlain` extracts the condition `true`, and `parseBadge` refuses the background just as it would for boolean true.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: background exclusion only recognizes the boolean spelling
- confidence: sure

## Template schema treats an escaped parameter marker as an unresolved value
- where: internal/schema/schema.go:306 (paramHole)
- scenario: Set a template's status rule to `when: "true"` and `tint: "$${color}"`. The color definition is widened for any string containing `${color}`, so the editor accepts it even if the template declares no parameters. The documented escape produces literal `${color}` during substitution, and `ParseTint` rejects the result as an invalid color. The same widening occurs in other fields requiring an enum or a pattern.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: parameter pattern also matches the escaped marker
- confidence: sure

## Editor misses quoted out-of-range numeric literals
- where: internal/schema/schema.go:262 (JSON, positional numbers and tint opacity)
- scenario: Put `size: "36"` or `indent: "16"` on an item, or `opacity: "1.25"` in a tint mapping. The editor accepts each string through the CEL branch. The parser recognizes quoted numeric literals as literal values and applies the same bounds as for an unquoted number, so the build rejects them.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: function
- cause: unrestricted string alternatives bypass numeric bounds
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 16 findings, files read: 1 -->
