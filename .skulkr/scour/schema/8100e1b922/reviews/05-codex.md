## Quit prompts may pass editor validation with the fallback first
- where: internal/schema/schema.go:39 (JSON)
- scenario: `quit: [{confirm: Quit now}, {when: worker.loaded, confirm: Stop worker?}]` passes because the array contains a bare rule. The build rejects the bare rule before the last position. The same schema also accepts two bare rules.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: existence check without ordering
- confidence: sure

## State lists may pass editor validation with the fallback first
- where: internal/schema/schema.go:111 (JSON)
- scenario: `state: [{down: null}, {up: worker.ok}]` passes because the array contains a null condition. CheckStates rejects the first rule because the fallback must be last. Two null conditions also pass the editor.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: existence check without ordering
- confidence: sure

## The editor accepts status rules after an unconditional rule
- where: internal/schema/schema.go:131 (JSON)
- scenario: Start with a fallback `{icon: tray}` and append `{when: worker.ok, icon: checkmark}`. Both records pass the editor schema. The build rejects the unreachable second rule.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: item-only validation
- confidence: sure

## Empty quit questions and button labels pass editor validation
- where: internal/schema/schema.go:46 (JSON)
- scenario: A fallback rule with `confirm: ""`, or a quit button with `text: ""`, passes the editor schema. The build requires a nonempty question and label so the prompt has something to ask and its buttons can be distinguished from Cancel.
- evidence: read
- severity: low
- fix:
- size: line
- cause: presence without minimum length
- confidence: sure

## The editor accepts top-level toggles with the app gutter hidden
- where: internal/schema/schema.go:34 (JSON)
- scenario: Set `app.gutter: false` and put `{toggle: worker.enabled}` in the top-level menu for a launchagent watch. The editor accepts it. The build rejects the toggle because it has nowhere to draw its checkmark. The equivalent direct-child rule already exists for submenus.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: missing top-level gutter dependency
- confidence: sure

## The editor accepts shortcuts inherited by every repeated submenu
- where: internal/schema/schema.go:251 (JSON)
- scenario: A row with `each: fleet.data.jobs` opens a submenu containing `{text: Logs, key: cmd+l, open: /tmp}`. The editor checks only the shortcut row, which has an action and no local each. The build propagates the repeated flag into the submenu and rejects a shortcut shared by every row.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: repetition context lost in recursion
- confidence: sure

## The editor misses tint conflicts between app defaults and status overrides
- where: internal/schema/schema.go:137 (JSON)
- scenario: Set `app.icon: {asset: logo}` and `status: [{tint: {color: red, style: glyph}}]`. The editor accepts the rule because it carries no icon. The build inherits the asset and refuses glyph tint on it. The inverse, an asset status icon inheriting a glyph tint from the app, also passes the editor.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: checking local pairs instead of effective pairs
- confidence: sure

## The editor accepts common HTTP URL typos
- where: internal/schema/schema.go:180 (JSON)
- scenario: A watch or window with `http://localhost:abc/` or `http://local host/` passes because the regex only requires one valid-looking host character. CheckHTTPURL calls url.Parse and rejects the invalid port or space. The same definition is used by literal POST URLs.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: HTTP host prefix check
- confidence: sure

## Symbol-only badge completion text misstates when the badge draws
- where: internal/schema/schema.go:261 (JSON)
- scenario: A badge `{symbol: network}` has no text and is accepted by the schema and parser. The editor description says a badge whose text resolves to nothing is not drawn. Badge.swift draws this badge when macOS recognizes the symbol, as the reference describes.
- evidence: read
- severity: low
- fix:
- size: line
- cause: stale badge visibility description
- confidence: sure

## A window with no zoom range passes editor validation
- where: internal/schema/schema.go:162 (JSON)
- scenario: `zoom: {min: 1, max: 1, step: 0.1}` satisfies the separate min and max bounds. The build rejects it because there is no range to zoom through. Equality is possible only at 1, so the editor can catch it without comparing arbitrary properties.
- evidence: read
- severity: low
- fix:
- size: line
- cause: missing equality exclusion
- confidence: sure

## The editor accepts mistyped template filenames in use entries
- where: internal/schema/schema.go:124 (JSON)
- scenario: `use: {daemon: {my-service: {}}}` passes validation even though CheckTemplateName refuses the hyphen before looking up the template. This is a plausible spelling for a repo's own template, and the schema already has equivalent identifier checks for parameter and outlet names.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: unchecked template mapping key
- confidence: sure

## A parameterized separator is rejected in the template editor
- where: internal/schema/schema.go:335 (TemplateJSON)
- scenario: A template with `params: {row: separator}` and `menu: {default: ['${row}']}` builds with a separator after scalar substitution. The template editor rejects the parameterized row because the bare item enum is inside a oneOf branch and acceptParamsWithin never widens that branch itself. Nested menu lists have the same problem.
- evidence: read
- severity: low
- fix:
- size: line
- cause: bare item variant bypasses parameter widening
- confidence: sure

## Quoting a numeric literal bypasses the editor's menu bounds
- where: internal/schema/schema.go:262 (JSON)
- scenario: `size: "40"` and `indent: "20"` both pass as strings even though the parser recognizes them as literals and rejects the same ranges it rejects for unquoted numbers. Tint opacity has the same gap for `opacity: "1.5"`. Expressions that actually depend on polled data still need the string branch.
- evidence: read
- severity: low
- fix:
- size: function
- cause: expression branch admits out-of-range literals
- confidence: sure

## A gutter setting is accepted on an empty submenu
- where: internal/schema/schema.go:254 (JSON)
- scenario: An item with `text: Tools`, `menu: []` and `gutter: false` passes the editor and build. The schema dependency and parseLook both check that the menu key is present. No submenu opens, so the gutter setting has no effect even though it is defined only for a submenu the item opens.
- evidence: read
- severity: low
- fix: internal/spec/menu/look.go
- size: function
- cause: empty submenu treated as present for gutter
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 14 findings, files read: 1 -->
