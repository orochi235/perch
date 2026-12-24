## Boolean headers can pass editor validation with a shortcut or toggle
- where: internal/schema/schema.go:241 (JSON)
- scenario: A row with `header: false`, `key: cmd+r`, and `run: [refresh]` passes the editor check because minLength does not constrain booleans. checkLook treats the explicit false as a header condition and rejects the shortcut. The same gap lets an explicitly false header accompany a toggle.
- evidence: read
- severity: medium
- size: line
- cause: string-only constraint inside a boolean-or-string condition
- confidence: sure

## A search field can pass editor validation with a badge expression
- where: internal/schema/schema.go:250 (JSON)
- scenario: A row with `field: Search`, `run: [search, "{{query}}"]`, and `badges: feed.data.badges` passes the editor check. The field exclusion checks minItems, which ignores strings. ParseBadges retains the expression and checkField rejects it because a field has no label for badges.
- evidence: read
- severity: medium
- size: line
- cause: array-only condition in the field's badge exclusion
- confidence: sure

## Shortcuts inside a repeated submenu pass editor validation
- where: internal/schema/schema.go:251 (JSON)
- scenario: A repeated job row with a submenu containing `{text: Logs, key: cmd+l, run: [logs, "{{it.id}}"]}` passes the schema because the child has no each of its own. The parser propagates repetition into the submenu and rejects the shortcut because it would belong to every job.
- evidence: read
- severity: medium
- size: design
- cause: recursive menu schema loses ancestor repetition
- confidence: sure

## Top-level gutter validation misses directly declared toggles
- where: internal/schema/schema.go:34 (JSON)
- scenario: Set `app.gutter: false`, declare a launchagent watch named worker, and add `{toggle: worker.enabled}` at the root of menu. The schema accepts it despite rejecting the equivalent combination in a submenu. validateItems rejects the root toggle because it has nowhere to draw a checkmark.
- evidence: read
- severity: medium
- size: line
- cause: gutter constraint exists only on submenu owners
- confidence: sure

## Quit rules and buttons accept empty labels in the editor
- where: internal/schema/schema.go:46 (JSON)
- scenario: The schema accepts `app.quit: [{confirm: ""}]` or a rule with a nonempty confirm and `buttons: [{text: ""}]`. validateQuit rejects the former as a rule with no question and the latter as an unlabeled button.
- evidence: read
- severity: medium
- size: line
- cause: required checks only for presence of the string
- confidence: sure

## State and quit fallbacks can pass editor validation in the wrong position
- where: internal/schema/schema.go:39 (JSON)
- scenario: With a valid watch w, `state: [{idle: null}, {busy: w.ok}]` and `app.quit: [{confirm: Quit?}, {when: w.ok, confirm: Stop?}]` each satisfy the corresponding contains constraint. The build rejects each because a fallback makes all later rules unreachable. The same constraints also accept more than one fallback.
- evidence: read
- severity: medium
- size: design
- cause: contains checks fallback presence without order or uniqueness
- confidence: sure

## An unreachable status rule passes editor validation
- where: internal/schema/schema.go:131 (JSON)
- scenario: `status: [{dim: true}, {when: w.ok, badge: w.out}]` with a valid run watch w passes the editor schema. The build refuses it because the first rule has no condition and would hide the second.
- evidence: read
- severity: medium
- size: design
- cause: status item validation has no fallback placement constraint
- confidence: sure

## Use entries accept template names the loader rejects
- where: internal/schema/schema.go:128 (JSON)
- scenario: `use: {health: {health-check: {}}}` passes editor validation even if the author has created health-check.yaml. The use parser calls CheckTemplateName and rejects the hyphen because template filenames must use identifier characters.
- evidence: read
- severity: medium
- size: line
- cause: missing propertyNames constraint on the one-template mapping
- confidence: sure

## Quoted out-of-range sizes and indents pass editor validation
- where: internal/schema/schema.go:262 (JSON)
- scenario: `size: "40"` and `indent: "20"` pass via the CEL string alternatives. node.Number recognizes these as literals and rejects them with the same range checks as unquoted numbers. Blank strings pass the same alternatives and are also rejected.
- evidence: read
- severity: low
- size: design
- cause: unrestricted string alternatives bypass literal checks
- confidence: sure

## Command arguments containing NUL pass editor validation
- where: internal/schema/schema.go:179 (JSON)
- scenario: A watch using YAML `run: [printf, "a\0b"]` passes argv validation because the second argument is a string. CheckArgv rejects the decoded NUL because process arguments cannot carry it. The same schema also admits NULs in a nonblank command name and in action arguments.
- evidence: read
- severity: low
- size: line
- cause: argv patterns omit NUL exclusion
- confidence: sure

## The editor rejects supported escaped quotes in asset-name expressions
- where: internal/schema/schema.go:260 (JSON)
- scenario: A menu item's asset value `{{ w.out.contains('can\'t') ? 'offline' : 'online' }}` in a YAML block scalar passes the build's hole scanner and lowers a string expression choosing between two asset names. The schema's quote-delimited alternatives treat the escaped apostrophe as a closing delimiter and reject the value.
- evidence: read
- severity: medium
- size: function
- cause: asset hole pattern ignores CEL string escapes
- confidence: sure

## The editor accepts malformed static HTTP URLs after a valid prefix
- where: internal/schema/schema.go:180 (JSON)
- scenario: A reader copying the window example but writing `url: http://localhost:dashboard/` gets no schema error because the pattern stops checking after the first host character. CheckHTTPURL rejects the invalid port. HTTP watches share the same permissive check.
- evidence: read
- severity: medium
- size: function
- cause: URL pattern validates only the scheme and first host character
- confidence: sure

## Badge completion incorrectly says empty text hides a symbol badge
- where: internal/schema/schema.go:261 (JSON)
- scenario: A menu item with `badges: [{symbol: network}]` gets completion text saying a badge whose text resolves to nothing is not drawn. The reference permits symbol-only badges and the app draws one when macOS recognizes its symbol.
- evidence: read
- severity: low
- size: line
- cause: badge description predates symbol-only rendering
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 13 findings, files read: 1 -->
