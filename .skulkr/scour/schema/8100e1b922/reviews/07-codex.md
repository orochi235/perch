## Editor accepts direct toggles after app.gutter disables their checkmark column
- where: internal/schema/schema.go:34 (JSON)
- scenario: Set app.gutter to false and add a top-level item with toggle: worker.enabled from a launchagent watch. The editor accepts it, but validateItems rejects it because the item has nowhere to draw a checkmark. The same schema already enforces the equivalent rule for submenu gutters.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: line
- cause: missing root-level gutter constraint
- confidence: sure

## Editor accepts shortcuts inherited by every row of an each submenu
- where: internal/schema/schema.go:251 (JSON)
- scenario: Under an each: jobs.data item with a submenu, add a child with run: [jobs, reload] and key: cmd+r. The child passes schema validation because it has an action and no local each, but parseItem propagates the repeated flag through parseItems and checkLook refuses the shared shortcut.
- evidence: read
- severity: medium
- fix: internal/schema/schema_test.go
- size: design
- cause: repeat validation checks only the current object
- confidence: sure

## Editor accepts literal font sizes and indents rejected by the build when quoted
- where: internal/schema/schema.go:262 (JSON)
- scenario: Set size: "40" or indent: "16". The unrestricted expression string branch accepts either, while parseLook calls node.Number, which checks literal ranges regardless of quoting. The same numbers as YAML numbers are correctly rejected by the editor.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: function
- cause: expression branch also accepts out-of-range numeric literals
- confidence: sure

## Editor accepts whitespace-only conditions on menus, states, and quit prompts
- where: internal/schema/schema.go:43 (JSON)
- scenario: Use when: " " on a menu or quit rule, or put a named state with condition " " before the fallback. minLength accepts the condition, but CEL lowering rejects it because it contains no expression. Status rules already require a non-whitespace character.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: length check instead of nonblank check
- confidence: sure

## Editor accepts malformed HTTP authorities and ports
- where: internal/schema/schema.go:180 (JSON)
- scenario: Edit a watch or window URL to http://localhost:abc/ or truncate a URL to http://user@. The schema accepts both by matching only the first character of the authority, but CheckHTTPURL rejects the first for its nonnumeric port and the second for its empty host. The same check is reused for literal POST targets.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: function
- cause: URL validation stops at the host prefix
- confidence: sure

## Editor rejects POST URLs with a multiline expression supplying the scheme
- where: internal/schema/schema.go:181 (JSON)
- scenario: Use a YAML literal block for post.url whose first line is {{ and whose next lines contain a string expression such as 'https://example.com' followed by }}/refresh. The build recognizes the whole hole and lowers the expression, but the editor fallback uses a dot that stops at the newline.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: URL hole pattern excludes line breaks
- confidence: sure

## Editor rejects escaped CEL quotes in menu asset and plain badge holes
- where: internal/schema/schema.go:260 (JSON)
- scenario: Give a menu asset the template "{{w.out == 'can\\'t' ? 'offline' : 'online'}}" with both assets present and a run watch w. The hole scanner skips the escaped quote and CEL lowers the expression, but the schema's string token ends at that quote and rejects the asset. The same token pattern rejects a plain badge condition comparing against that string.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: hole patterns treat escaped quotes as delimiters
- confidence: sure

## Editor accepts empty quit questions and button labels
- where: internal/schema/schema.go:44 (JSON)
- scenario: Clear a quit rule's confirm value to "", or clear a button's text value to "" while editing the prompt. The required key remains present and the editor accepts the empty string, but validateQuit refuses both because the rule has no question or the button has no label.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: required fields lack minimum length
- confidence: sure

## Editor accepts invalid template names under use
- where: internal/schema/schema.go:126 (JSON)
- scenario: Write use: {daemon: {my-service: {}}} when trying to load a repo template. The instance name is checked but the selected template name is unrestricted. The build refuses my-service in CheckTemplateName because a template filename stem must be an identifier.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: line
- cause: missing template-key pattern
- confidence: sure

## Editor treats escaped template placeholders as substitutions
- where: internal/schema/schema.go:306 (paramHole)
- scenario: Set a template watch's launchagent to "$${label}". The schema accepts it as a parameterized label, but expand turns the escape into the literal text ${label} and CheckLabel rejects it. The escape also suppresses incompatible-value checks wherever spareParams exempts apparent holes.
- evidence: read
- severity: low
- fix: internal/schema/schema_test.go
- size: function
- cause: placeholder pattern matches inside the escape syntax
- confidence: sure

## Badge editor help says symbol-only badges disappear
- where: internal/schema/schema.go:261 (JSON)
- scenario: Make a badge with symbol: network and no text, or with text that is empty during some polls. The schema tooltip says a badge whose text resolves to nothing is skipped. The schema accepts symbol-only badges and the runtime draws them when the symbol resolves, as docs/schema.md specifies.
- evidence: read
- severity: low
- size: line
- cause: badge description omits the symbol fallback
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 11 findings, files read: 1 -->
