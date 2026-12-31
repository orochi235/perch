## Editor rejects commands supplied by a template parameter before a literal equals sign
- where: internal/schema/schema.go:230 (JSON)
- scenario: A template uses `run: ["${bin}=debug"]` and supplies `bin: /usr/local/bin/tool`. Substitution produces an absolute command path that the build accepts. The argv schema sees the unexpanded argument as an environment assignment and reports that the list has no command.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: argv's contains rule sees CEL holes but ignores template parameters
- confidence: sure

## Editor rejects a template parameter that expands to a bare separator
- where: internal/schema/schema.go:390 (TemplateJSON)
- scenario: A template declares `divider: separator` under params and writes `- ${divider}` in its default menu between two rows. Substitution runs before menu parsing and the generated menu gets a separator. The editor rejects the parameterized item because neither branch of the template item union admits it.
- evidence: read
- severity: low
- fix:
- size: function
- cause: parameter widening skips scalar branches inside oneOf
- confidence: sure

## Editor accepts an empty command slot after environment assignments
- where: internal/schema/schema.go:230 (JSON)
- scenario: `run: ["LANG=C", "", "echo", "hello"]` passes the editor's argv check because the first slot is nonblank and a later one contains a command candidate. The build stops at the empty second slot, which is the command position after LANG has been consumed.
- evidence: read
- severity: low
- fix:
- size: design
- cause: argv checks existence of a candidate without checking its position
- confidence: sure

## Editor accepts malformed URL escapes after the authority
- where: internal/schema/schema.go:232 (JSON)
- scenario: A window URL or HTTP watch URL of `https://example.com/report%2` passes the editor. The build rejects the truncated percent escape in the path. A literal post URL has the same mismatch through its shared HTTP URL branch.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: HTTP URL pattern ends at the first path delimiter
- confidence: sure

## Editor accepts templated ports that are already out of range
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: `post: {url: "http://localhost:70000{{port.data.suffix}}/reload"}` passes editor validation. CheckHTTPURLHoles removes the hole when comparing its two probe URLs and rejects the literal 70000 even if the suffix would be empty.
- evidence: read
- severity: low
- fix:
- size: function
- cause: port branch with a hole skips the bounds on literal digits
- confidence: sure

## Editor accepts a global shortcut that the configured window needs
- where: internal/schema/schema.go:85 (JSON)
- scenario: An app with `hotkey: cmd+q` and a window URL passes editor validation, but the build rejects it because the global hotkey would steal Close Window. The same gap applies to the documented zoom shortcut conflicts when the window has zoom controls.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: shortcut grammar is checked without the window's conditional reservations
- confidence: sure

## Editor accepts zoom controls with no zoom range
- where: internal/schema/schema.go:220 (JSON)
- scenario: `zoom: {min: 1, max: 1, step: 0.1}` passes editor validation because both inclusive bounds allow 1. The build rejects it because there must be some range to zoom through. With the existing bounds, this is the only equal pair and can be excluded directly.
- evidence: read
- severity: low
- fix:
- size: line
- cause: inclusive endpoints lack an exclusion for the shared boundary
- confidence: sure

## A CEL comment hides an always-on header from editor validation
- where: internal/schema/schema.go:346 (JSON)
- scenario: `{text: Reload, header: "true // always a heading", run: [tool, reload]}` passes editor validation. The build parses the condition as literal true, then rejects the action because the row is always a header.
- evidence: read
- severity: low
- fix:
- size: function
- cause: literal-true pattern ignores CEL comments
- confidence: sure

## Editor mistakes braces in a badge expression comment for interpolation
- where: internal/schema/schema.go:313 (JSON)
- scenario: Using the docs' shaped badge list, write `badges: "it.badges // use the list directly, without {{ }}"` on the repeated row. CEL parses and lowers the list selection normally, but the editor flags the braces in the comment as a forbidden interpolation hole.
- evidence: read
- severity: low
- fix:
- size: function
- cause: badge expression pattern scans through CEL comments
- confidence: sure

## Editor permits a shortcut inside a repeated submenu
- where: internal/schema/schema.go:325 (JSON)
- scenario: Add `key: cmd+l` to the Logs child of the documented Jobs submenu repeated with `each:`. The child has a valid run action and no each of its own, so editor validation passes. The build rejects the shortcut because the parent repeats the child and its binding.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: recursive submenu validation discards the parent's each context
- confidence: sure

## Editor permits a template outlet inside a repeated submenu
- where: internal/schema/schema.go:341 (JSON)
- scenario: Put `- outlet: controls` inside the submenu of an each row and use the built-in service template, which supplies controls. The editor accepts the outlet, but the build rejects it because expanding it there would repeat the shared service controls for every row.
- evidence: read
- severity: low
- fix:
- size: design
- cause: recursive outlet validation discards the parent's each context
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 11 findings, files read: 1 -->
