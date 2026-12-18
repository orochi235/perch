## Template color fields reference a path the schema generator removes
- where: internal/schema/schema.go:165 (TemplateJSON)
- scenario: A template uses `icon: {symbol: tray, fg: teal}` or a badge with `bg: green` → the emitted template schema references `#/definitions/tintColor/oneOf/1`, but parameter widening moves `tintColor.oneOf` under `anyOf[0]`. Editors cannot resolve the system-color branch for valid template colors.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: reference into a schema subtree that gets rewrapped
- confidence: sure

## Template schema emits null descriptions
- where: internal/schema/schema.go:351 (acceptParams)
- scenario: Run `perch schema -template` → widening an undescribed boolean or pattern, such as a quit action or an asset name, emits `"description": null`. Draft-07 requires description to be a string, so schema validators that check the meta-schema reject the generated schema.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: absent optional description copied as nil
- confidence: sure

## The editor rejects valid fractional Go durations
- where: internal/schema/schema.go:31 (JSON)
- scenario: Set `app.interval: .5s` or a run watch's `timeout: .5s` → the build accepts the positive duration through time.ParseDuration, while both editor patterns require a digit before the decimal point.
- evidence: read
- severity: low
- fix:
- size: line
- cause: narrower duration grammar in the editor
- confidence: sure

## The watch schema accepts qualifiers on incompatible sources
- where: internal/schema/schema.go:75 (JSON)
- scenario: Add `timeout: 2s` to an HTTP watch, `plist: ~/worker.plist` to a run watch, `json: true` to an exists watch, or `shape: int` to a run watch without JSON decoding → the editor accepts the watch because only the source keys are mutually exclusive. watchFromRaw or Watch.Validate then rejects it.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: qualifier constraints missing from source variants
- confidence: sure

## The editor accepts menu actions that cannot coexist
- where: internal/schema/schema.go:208 (JSON)
- scenario: Add `open: https://example.com` to an existing item with `run: [example]`, or leave a run action on an item converted to a submenu or toggle → the editor accepts the item, but actionFrom, parseItem or checkToggle rejects the conflict during the build.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: independent properties for mutually exclusive behaviors
- confidence: sure

## The quit button schema permits multiple actions
- where: internal/schema/schema.go:51 (JSON)
- scenario: Add `agent: worker.stop` to a labeled quit button that already has `run: [cleanup]` → the editor accepts both actions. parseQuitButton delegates to actionFrom, which refuses multiple actions.
- evidence: read
- severity: low
- fix:
- size: function
- cause: missing action mutual exclusion
- confidence: sure

## The editor accepts search fields without a compatible action
- where: internal/schema/schema.go:215 (JSON)
- scenario: Write `- {field: Search}` or convert a Quit row to `- {field: Search, quit: true}` → both entries validate in the editor, but checkField requires one of run, open, post or swift.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: search fields share unconstrained menu properties
- confidence: sure

## The editor accepts repeated or non-actionable menu shortcuts
- where: internal/schema/schema.go:223 (JSON)
- scenario: Put `key: cmd+r` on an item expanded by `each:`, or on a text-only item → the editor accepts the shortcut while checkLook rejects it. The completion description also omits toggles, although checkLook accepts their shortcuts.
- evidence: read
- severity: low
- fix:
- size: function
- cause: key validation checks spelling only
- confidence: sure

## The shortcut patterns accept duplicate modifiers
- where: internal/schema/schema.go:35 (JSON)
- scenario: Type `cmd+cmd+r` in app.hotkey or a menu item's key → the editor accepts both patterns, but ParseHotkey rejects a modifier written twice.
- evidence: read
- severity: low
- fix:
- size: line
- cause: repeatable modifier groups lack uniqueness
- confidence: sure

## The tint schema advertises opacity combinations the build refuses
- where: internal/schema/schema.go:191 (JSON)
- scenario: Set `tint: {color: "#ff000080", opacity: 0.5}` → the editor accepts it and the description says opacity replaces the hex alpha, but ParseTint rejects giving both. A numeric `opacity: 1.5` also passes the editor and fails the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: missing alpha exclusion and numeric bounds
- confidence: sure

## The editor accepts tint options that the selected style cannot draw
- where: internal/schema/schema.go:186 (JSON)
- scenario: Change a dot tint with `size: large` to `style: chip`, or put `wrap: all` on a default dot tint → the editor accepts the combination. ParseTint rejects dot placement options for other styles and chip wrapping for any other style.
- evidence: read
- severity: low
- fix:
- size: function
- cause: style-specific properties lack conditional constraints
- confidence: sure

## Badge schema accepts a background on plain badges and misstates symbol-only rendering
- where: internal/schema/schema.go:217 (JSON)
- scenario: Change a colored pill to `plain: true` while keeping `bg: teal` → the editor still accepts it although parseBadge rejects the combination. The same completion text says a badge with empty text disappears, but a badge with a known symbol and empty text still draws in Badge.swift.
- evidence: read
- severity: low
- fix:
- size: function
- cause: missing plain badge constraint and stale help text
- confidence: sure

## Template font weights cannot use a parameter in the editor
- where: internal/schema/schema.go:380 (refusesHole)
- scenario: Define a template parameter `emphasis: bold` and set a menu item's `weight: ${emphasis}` → substitution gives parseLook the accepted weight bold, but the template editor flags the value. The weight schema uses anyOf, which refusesHole skips when deciding whether to add the parameter alternative.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: parameter widening skips anyOf
- confidence: sure

## Editor name rules allow a bare underscore that the parser reserves
- where: internal/schema/schema.go:70 (JSON)
- scenario: Use `_` as a watch or state name, a use alias, or a declared shape field → the editor's identifier pattern accepts it and the reserved-name list omits it, but node.CheckName rejects it.
- evidence: read
- severity: low
- fix:
- size: function
- cause: reserved identifier missing from editor rules
- confidence: sure

## A literal header can carry an action or submenu in the editor
- where: internal/schema/schema.go:224 (JSON)
- scenario: Turn an existing clickable row into `header: true` while leaving its run action or submenu in place → the editor accepts it, but checkLook refuses the unreachable behavior. A conditional header can validly share a row with either, which the current description also fails to explain.
- evidence: read
- severity: low
- fix:
- size: function
- cause: missing conditional header constraints
- confidence: sure

## The editor accepts a submenu gutter setting on a leaf
- where: internal/schema/schema.go:225 (JSON)
- scenario: Add `gutter: false` to a text-only menu item → the editor accepts it although parseLook rejects the setting because there is no submenu to apply it to.
- evidence: read
- severity: low
- fix:
- size: line
- cause: no dependency on the submenu property
- confidence: sure

## Window actions pass editor validation without a window
- where: internal/schema/schema.go:241 (JSON)
- scenario: Remove the top-level window block while a nested menu item still says `window: open` → the editor accepts the remaining configuration, but validateAction reports that there is no window to open.
- evidence: read
- severity: low
- fix:
- size: design
- cause: menu schema does not depend on the enclosing window declaration
- confidence: sure

## Status icon schema accepts dynamic symbol names the build forbids
- where: internal/schema/schema.go:125 (JSON)
- scenario: Move a menu icon such as `"{{ready ? 'checkmark' : 'xmark'}}"` into a status rule or app.icon → the editor still accepts the bare string while ParseIcon rejects interpolation for status item icons.
- evidence: read
- severity: low
- fix:
- size: line
- cause: static symbol branch lacks the interpolation restriction
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 18 findings, files read: 1 -->
