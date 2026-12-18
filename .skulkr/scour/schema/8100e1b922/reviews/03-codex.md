## Template schema emits a dangling reference for icon and badge colors
- where: internal/schema/schema.go:165 (TemplateJSON)
- scenario: A template using `icon: {symbol: tray, fg: teal}` builds, but the editor schema points to `#/definitions/tintColor/oneOf/1` after parameter widening has moved that branch inside an `anyOf` wrapper. Validation can no longer resolve the system-color branch.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: function
- cause: reference targets a branch relocated by parameter widening
- confidence: sure

## Editor accepts watch options the build refuses
- where: internal/schema/schema.go:75 (JSON)
- scenario: `{http: "https://example.com", timeout: 2m}`, `{exists: /tmp/ready, json: true}`, and `{run: [tool], shape: {ready: bool}}` each pass the editor schema. Watch parsing or validation rejects each because timeout needs run, exists does not decode JSON, and shape needs json enabled. A plist on a non-launchagent watch has the same schema gap.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: watch alternatives check kind presence but never constrain qualifiers
- confidence: sure

## Editor accepts tint options rejected during parsing
- where: internal/schema/schema.go:182 (JSON)
- scenario: `{color: "#33669980", opacity: 0.5}`, `{color: blue, style: chip, corner: top-left}`, `{color: blue, wrap: all}`, and `{color: blue, opacity: 2}` all pass editor validation. The build refuses competing alpha settings, dot controls on a chip, wrap outside chip style, and out-of-range opacity respectively.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: tint schema validates individual property types without their bounds and dependencies
- confidence: sure

## Editor accepts conflicting menu and quit-button actions
- where: internal/schema/schema.go:210 (JSON)
- scenario: A menu item or quit button with both `run: [tool]` and `open: https://example.com` gets no inline error, then fails when the parser selects its action. A menu item with both a populated submenu and an action also passes the schema and fails parsing.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: action properties lack mutual exclusion
- confidence: sure

## Editor accepts incompatible field and toggle configurations
- where: internal/schema/schema.go:213 (JSON)
- scenario: `{field: Search}` and `{field: Search, run: [tool], text: Search}` pass the editor schema but fail parsing because a field needs an action and cannot take text. A toggle paired with a run action or submenu also passes editor validation and fails parsing.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: menu item variants have no required or forbidden property combinations
- confidence: sure

## Template schema emits null descriptions that violate Draft 7
- where: internal/schema/schema.go:351 (acceptParams)
- scenario: Generating a template schema wraps the template menu item alternatives and fields such as status dim in a schema with `"description": null`. Draft 7 requires a string for that annotation, so schema consumers that validate against the metaschema can reject the generated document.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: line
- cause: absent annotation copied into the wrapper as a null value
- confidence: sure

## Duration fields reject ordinary fractional Go durations in the editor
- where: internal/schema/schema.go:31 (JSON)
- scenario: `app.interval: .5s` and a run watch with `timeout: .5s` build successfully through Go duration parsing, but the editor rejects both because the pattern requires digits before the decimal point. Conversely, `0s` passes the editor schema and fails both positive-duration checks.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: duration patterns diverge from the positive Go duration grammar
- confidence: sure

## Editor accepts shortcuts with duplicate modifiers
- where: internal/schema/schema.go:34 (JSON)
- scenario: `hotkey: cmd+cmd+space` and an actionable menu item with `key: cmd+cmd+r` pass the editor regex but fail ParseHotkey, which rejects any repeated modifier.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: shortcut patterns allow unbounded repeated modifiers
- confidence: sure

## Editor accepts plain badges with backgrounds and empty badges
- where: internal/schema/schema.go:217 (JSON)
- scenario: `badges: [{text: 8080/tcp, plain: true, bg: teal}]` passes inline validation but ParseBadges rejects a background on a plain badge. A badge with `text: ""` and no symbol also passes the schema and fails parsing.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: schema checks badge key presence without checking content or plain-mode exclusions
- confidence: sure

## Editor rejects empty optional icon and badge colors
- where: internal/schema/schema.go:161 (JSON)
- scenario: A menu icon `{symbol: tray, fg: "", bg: teal}` or badge `{text: Ready, bg: ""}` builds and draws with the omitted color's default, but the editor rejects the empty string.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: shared icon color schema omits the parser's empty-color case
- confidence: sure

## Editor accepts state lists with missing or premature fallbacks
- where: internal/schema/schema.go:93 (JSON)
- scenario: `state: [{ready: "disk.ok"}]` passes editor validation and fails the build because the last state has a condition. `state: [{unknown: null}, {ready: null}]` also passes editor validation and fails the build because the first fallback makes the next one unreachable.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: state entries validated independently of their positions
- confidence: sure

## Editor accepts menu shortcuts and gutters on items that cannot use them
- where: internal/schema/schema.go:223 (JSON)
- scenario: `{text: Ready, key: cmd+r}` passes editor validation but fails parsing because it has no action or toggle. An each item with an action and key also passes the schema but fails parsing because it repeats the shortcut. Similarly, `{text: Ready, gutter: false}` passes inline validation and fails parsing because there is no submenu.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: look properties lack constraints on the menu items they modify
- confidence: sure

## Editor accepts a plain string in a window URL field that needs a scheme and host
- where: internal/schema/schema.go:142 (JSON)
- scenario: `window: {url: localhost:4747}` gets no inline error and then fails the build. Adding `http://` supplies the URL structure expected by the parser.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: window URL validated as an unconstrained string
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 13 findings, files read: 1 -->
