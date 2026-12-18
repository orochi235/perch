## Template JSON Schema emits null descriptions
- where: internal/schema/schema.go:351 (acceptParams)
- scenario: Run `perch schema -template`. Widening the menu item's boolean `quit` field emits `"description": null` because its original schema has no description. Draft-07 requires descriptions to be strings, so a validator that checks the schema against its meta-schema rejects it before checking any template.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: missing description copied as nil
- confidence: sure

## Template color schema references a path removed by parameter widening
- where: internal/schema/schema.go:331 (TemplateJSON)
- scenario: Generate the template schema and check a menu icon with `fg: teal`. Widening wraps `tintColor` in `anyOf`, but `iconColor` still refers to `#/definitions/tintColor/oneOf/1`. The reference cannot resolve, so the editor cannot validate system colors correctly even after the schema's null descriptions are corrected.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: reference into a rewritten definition
- confidence: sure

## Template font weights cannot use parameter defaults in the editor
- where: internal/schema/schema.go:380 (refusesHole)
- scenario: Declare template parameter `emphasis: bold` and use `weight: ${emphasis}` on a menu row. Substitution gives the parser the valid weight `bold`, but the editor rejects the source because neither branch of the weight's `anyOf` matches the hole and refusesHole only inspects `oneOf`.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: union detection omits anyOf
- confidence: sure

## Editor accepts rule sequences that perch refuses
- where: internal/schema/schema.go:93 (JSON), internal/schema/schema.go:115 (JSON), internal/schema/schema.go:35 (JSON)
- scenario: Move a state fallback ahead of a conditional state, leave the last state conditional, or append a conditional status or quit rule after an unconditional rule. Each sequence passes editor validation, but CheckStates or spec validation refuses it during the build because the sequence can leave no fallback or contains unreachable rules.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: item schemas omit ordering constraints
- confidence: sure

## Editor rejects fractional durations that perch builds and accepts zero durations that it rejects
- where: internal/schema/schema.go:31 (JSON), internal/schema/schema.go:87 (JSON)
- scenario: Set `app.interval: .5s` or a run watch's `timeout: .5s`. The documented Go duration is accepted by time.ParseDuration, while the editor requires digits before the decimal. Conversely, the editor accepts `0s` for either field, but both parser paths require a positive duration.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: duration regex diverges from the parser
- confidence: sure

## Editor accepts watch qualifiers that the build rejects
- where: internal/schema/schema.go:73 (JSON)
- scenario: Add `json: true` to an exists watch, add a shape to a run watch without `json: true`, or move a run watch's `timeout: 2m` unchanged to an HTTP watch. Each passes editor validation and then fails the build. The same applies to leaving a nonempty `plist` on a non-launchagent watch.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: watch kind alternatives constrain only the selector keys
- confidence: sure

## Editor accepts incompatible menu item actions and layouts
- where: internal/schema/schema.go:208 (JSON)
- scenario: Add a submenu to an existing row with `open: /Applications`, keep both `run` and `open` while changing the action, or pair `toggle: worker.enabled` with an explicit action. The editor accepts the row and perch refuses it. Quit buttons have the same missing action exclusivity at line 48.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: menu and quit-button properties are validated independently
- confidence: sure

## Editor accepts search fields that cannot submit or draw as specified
- where: internal/schema/schema.go:215 (JSON)
- scenario: Add `field: Search` without an action, or replace a normal row's text with a field while keeping its icon or agent action. The editor accepts these combinations and the parser rejects them in checkField. The schema also accepts the field alongside a submenu or badges, which the same check refuses.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: field rows lack their own action and appearance constraints
- confidence: sure

## Editor accepts badge entries that the parser rejects
- where: internal/schema/schema.go:217 (JSON)
- scenario: Change an existing pill to `plain: true` while retaining `bg: teal`, or clear its only content with `text: ""`. Both pass the schema but fail parseBadge. The first case requires dropping the background and the second requires a nonempty text or symbol.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: badge rules check field presence and types only
- confidence: sure

## Editor accepts tint controls that the build rejects and describes conflicting opacity as valid
- where: internal/schema/schema.go:184 (JSON)
- scenario: Change a dot with `size: medium` to `style: chip`, put `wrap: all` on the default dot, or enter `opacity: 1.5`. The editor accepts all three and ParseTint rejects them. It also accepts explicit opacity with an eight-digit hex color and says opacity replaces that alpha, but both the reference and ParseTint forbid combining them.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: tint schema omits range and style-dependent constraints
- confidence: sure

## Editor accepts repeated shortcut modifiers that perch refuses
- where: internal/schema/schema.go:34 (JSON), internal/schema/schema.go:223 (JSON)
- scenario: Edit `cmd+r` to `cmd+cmd+r` in either a global hotkey or an actionable menu item. The editor accepts it because the modifier groups can repeat without limits, while ParseHotkey diagnoses the second cmd.
- evidence: read
- severity: low
- fix:
- size: function
- cause: shortcut patterns omit modifier uniqueness
- confidence: sure

## Editor accepts menu shortcuts with no runnable target
- where: internal/schema/schema.go:223 (JSON)
- scenario: Add `key: cmd+r` to a plain label, an action repeated through `each:`, or a conditional header with an action. The shortcut string passes editor validation, but checkLook rejects each combination. The editor's hover description also omits toggle rows, which are valid shortcut targets.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: shortcut validity checks only the string pattern
- confidence: sure

## Editor accepts empty and interpolated status icon names that the build rejects
- where: internal/schema/schema.go:29 (JSON), internal/schema/schema.go:125 (JSON)
- scenario: Copy the documented conditional symbol expression from an each row into `app.icon` or `status[].icon`. The editor accepts the string, but ParseIcon refuses holes there. Clearing `app.icon` to an empty quoted value also passes the editor and fails spec validation because the required icon is missing.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unrestricted string alternatives for static icons
- confidence: sure

## Editor rejects empty optional colors accepted by the build
- where: internal/schema/schema.go:161 (JSON)
- scenario: Write `icon: {symbol: folder, fg: "", bg: teal}` to let the renderer choose foreground contrast, or leave the foreground empty on a badge. ParseIcon and ParseBadges treat an empty color as absent, while none of the editor schema's color alternatives accepts it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: color alternatives omit the parser's empty value
- confidence: sure

## Editor rejects spaces accepted around toggle negation
- where: internal/schema/schema.go:214 (JSON)
- scenario: Write `toggle: "! worker.enabled"` for a LaunchAgent. The parser trims the target after stripping the negation and emits the same inverse checkmark as `!worker.enabled`; the editor requires the watch name immediately after the exclamation point.
- evidence: read
- severity: low
- fix:
- size: line
- cause: toggle pattern omits parser whitespace normalization
- confidence: sure

## Editor accepts window zoom bounds in reverse order
- where: internal/schema/schema.go:145 (JSON)
- scenario: Enter `zoom: {min: 2, max: 0.5, step: 0.1}` after swapping the two values. Every field is positive so the editor accepts it, while window validation rejects a minimum at or above the maximum.
- evidence: read
- severity: low
- fix:
- size: design
- cause: draft-07 schema checks each bound independently
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 16 findings, files read: 1 -->
