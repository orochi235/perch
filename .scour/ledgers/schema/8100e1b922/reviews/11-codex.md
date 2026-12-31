## The editor accepts a blank command after environment assignments
- where: internal/schema/schema.go:230 (JSON, argv)
- scenario: Write `run: [LANG=C, "", echo]` in a watch or action. The first item passes the nonblank check and `echo` satisfies `contains`, so the editor accepts it. CheckArgv stops at the empty second entry and rejects it as the command.
- evidence: read
- severity: medium
- fix: —
- size: design
- cause: the schema searches for any command candidate instead of checking the first non-assignment
- confidence: sure

## The template editor rejects a parameterized executable path containing an equals sign
- where: internal/schema/schema.go:460 (acceptParamsWithin)
- scenario: In a template watch, use `run: ["${dir}/tool=debug"]` with `dir` set to `/opt/local/bin`. Substitution gives an absolute executable path and CheckArgv accepts it. TemplateJSON leaves argv's `contains` predicate untouched, so the editor treats the original scalar as an environment assignment and rejects the list.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: argv command detection runs against the unexpanded parameter text
- confidence: sure

## The editor accepts zoom controls with identical minimum and maximum
- where: internal/schema/schema.go:213 (JSON, window.zoom)
- scenario: Set `zoom: {min: 1, max: 1, step: 0.1}` in a valid window. Both bounds pass the JSON Schema, but Window.validate rejects them because there is nothing to zoom between.
- evidence: read
- severity: medium
- fix: docs/schema.md
- size: line
- cause: independent bounds omit the equal-endpoints exclusion
- confidence: sure

## The editor accepts global shortcuts reserved by the window menu
- where: internal/schema/schema.go:66 (JSON, root exclusions)
- scenario: Declare a window and set `app.hotkey: cmd+r`. The editor accepts both, but Window.checkHotkey rejects the shortcut because the window uses it for Reload. The same gap applies to the documented zoom shortcuts when zoom is enabled.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: the root schema omits the window shortcut exclusions
- confidence: sure

## The URL schema accepts malformed percent escapes in HTTP paths
- where: internal/schema/schema.go:232 (JSON, httpURL)
- scenario: Write `http: "https://example.com/files/100%"` for a watch. The schema matches through the first slash after the host and ignores the rest. CheckHTTPURL calls url.Parse, which rejects the incomplete percent escape. Static window and POST URLs share the same editor gap.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: the URL pattern stops at the end of the authority
- confidence: sure

## A POST port hole hides an already out-of-range literal port from the editor
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: Write `post: {url: "http://localhost:70000{{worker.pid}}/refresh"}` with a launchagent watch named worker. The template port branch permits any number of literal digits beside a hole. CheckHTTPURLHoles removes the hole's contribution when checking the written port, sees 70000 and rejects the spec.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: the dynamic port branch omits the bound on the written digits
- confidence: sure

## The editor accepts a commented literal true header beside an action
- where: internal/schema/schema.go:346 (JSON, always)
- scenario: Write `{text: Refresh, header: "true // keep this a heading", run: [echo]}`. The editor treats the value as a conditional header and permits the action. The parser's LiteralBool ignores the CEL comment, so checkLook rejects the action on a header that always holds.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: the literal-true pattern omits CEL comments
- confidence: sure

## The editor rejects an empty weight that the build treats as the default
- where: internal/schema/schema.go:315 (JSON, menu weight)
- scenario: Set `weight: ""` to clear a menu item's font weight. parseLook accepts the empty string and leaves the default weight in effect. The editor requires a named weight or a CEL hole and flags the same item.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: the weight alternatives omit the parser's empty-string case
- confidence: sure

## Window settings accept interpolation that the generated window never evaluates
- where: internal/schema/schema.go:210 (JSON, window URL and title)
- scenario: Write `window: {url: "http://localhost:4747/{{missing}}", title: "{{missing}}"}`. The editor accepts both strings. Window.validate accepts the braces in the URL path, and emitWindowMembers quotes both strings directly for WebWindow. The unknown CEL name should be caught at build time under the reference's rule for holes outside watches. The app instead displays literal braces in the title and attempts to load a URL with the literal hole in its path.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, docs/schema.md
- size: function
- cause: fixed window strings lack the hole exclusion used for fixed icons
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 9 findings, files read: 1 -->
