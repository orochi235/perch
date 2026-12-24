## The editor accepts a top-level toggle when app.gutter disables its checkmark column
- where: internal/schema/schema.go:34 (JSON)
- scenario: Declare a LaunchAgent watch called worker, set app.gutter to false, and add a top-level menu item with toggle: worker.enabled. The schema accepts the combination, although spec.validateItems refuses it. The submenu schema already applies the equivalent restriction within a submenu.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: line
- cause: missing top-level gutter constraint
- confidence: sure

## The editor accepts shortcuts in submenus repeated by each
- where: internal/schema/schema.go:251 (JSON)
- scenario: Repeat a Jobs item with each: fleet.data.jobs and give its submenu an action {text: Logs, key: cmd+l, run: [echo, "{{it.id}}"]}. The editor accepts the child shortcut because the child has an action and no each of its own. parseItems propagates the parent's repetition flag and checkLook rejects the shortcut, which would be shared by every repeated row.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: recursive menu schema loses repetition context
- confidence: sure

## The editor accepts empty quit questions and button labels
- where: internal/schema/schema.go:48 (JSON)
- scenario: Clear the last quit rule's confirm to "" or clear one of its explicitly listed buttons' text to "". The required keys remain present and the editor accepts the file. validateQuit refuses the first because it has no question and the second because the button has no label.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: required strings lack minimum lengths
- confidence: sure

## The editor accepts a status asset paired with inherited glyph or accent tint
- where: internal/schema/schema.go:138 (JSON)
- scenario: Set app.icon to tray and app.tint to {color: green, style: glyph}, then set a failure status rule's icon to {asset: problem}. The schema checks each object separately and accepts both. Validation uses the rule's asset with the app's glyph tint and rejects it. The reverse also fails when a rule supplies glyph tint while inheriting an app asset.
- evidence: read
- severity: medium
- fix: internal/schema/schema.go
- size: design
- cause: status tint constraint ignores inherited values
- confidence: sure

## The editor offers outlets in repeated submenus that the build cannot place
- where: internal/schema/schema.go:273 (JSON)
- scenario: Put menu: [outlet] on an each item to reuse the service controls for each displayed row. The recursive editor schema accepts the outlet. template.menuMarks rejects it because the outlet would duplicate every use's items on every row.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: design
- cause: recursive menu schema loses repetition context
- confidence: sure

## The editor accepts a zoom range with no room to zoom
- where: internal/schema/schema.go:167 (JSON)
- scenario: Configure a window with zoom: {min: 1, max: 1, step: 0.1}. The editor accepts both endpoints at 1. Window.validate refuses equal endpoints. Given the schema's bounds, this is the only pair that needs to be excluded to enforce min below max.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: inclusive bounds lack the equal-endpoint exclusion
- confidence: sure

## The editor accepts HTTP URLs with an invalid port
- where: internal/schema/schema.go:180 (JSON)
- scenario: Write window.url as http://localhost:dev after copying a development URL with a named port. The pattern matches through the first host character and accepts it. Window.validate calls node.CheckHTTPURL, and Go's URL parser rejects the port. The same rule also affects HTTP watches and literal POST URLs.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: HTTP pattern checks only the start of the authority
- confidence: sure

## The editor accepts filenames that cannot name a template
- where: internal/schema/schema.go:128 (JSON)
- scenario: Write use: {worker: {my-service: {}}} for a local file named my-service.yaml. The schema accepts the single mapping entry, while node.CheckTemplateName rejects the hyphen before the file can be loaded.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: template selector keys lack the template-name pattern
- confidence: sure

## Quoting an out-of-range numeric literal bypasses the editor's range checks
- where: internal/schema/schema.go:262 (JSON)
- scenario: Paste size: "40" or indent: "16" into a menu item, or set tint.opacity to "1.2". Each goes through the schema's string branch and is accepted as an expression. node.Number and look.ParseTint recognize the same values as numeric literals even when quoted and reject them.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: function
- cause: expression branches accept numeric strings without applying literal bounds
- confidence: sure

## The badge condition pattern rejects escaped quotes that CEL accepts
- where: internal/schema/schema.go:261 (JSON)
- scenario: Set a badge's plain value to a single hole containing the CEL expression 'it\'s'.contains('it'). The template scanner skips the escaped apostrophe, CEL lowers the condition to a boolean, and the badge renderer uses that boolean. The editor's plain pattern treats the escaped apostrophe as a closing quote and rejects the hole.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: hole pattern lacks CEL quote escaping
- confidence: sure

## The template editor treats an escaped parameter marker as a substitution
- where: internal/schema/schema.go:306 (paramHole)
- scenario: Write a template watch with launchagent: "$${label}", adding a second dollar to escape the marker as documented. The editor accepts it through the parameter-widening branch although substitution always produces the literal ${label}, which the build rejects as a LaunchAgent label regardless of arguments.
- evidence: read
- severity: low
- fix: internal/schema/schema.go
- size: line
- cause: parameter pattern matches escaped markers
- confidence: sure

## Files read

internal/schema/schema.go
<!-- done: 11 findings, files read: 1 -->
