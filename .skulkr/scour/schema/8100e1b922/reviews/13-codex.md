## The editor accepts hotkeys reserved by the window
- where: internal/schema/schema.go:66 (JSON)
- scenario: Set app.hotkey to cmd+r alongside window: {url: "http://localhost:4747"}. The editor accepts it, but spec.Window.checkHotkey rejects it because the window's Reload command needs that chord. The same gap covers window shortcuts with modifiers in either order, including the zoom shortcuts when zoom is configured.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: Missing relationship between app.hotkey and window
- confidence: sure

## URL patterns accept malformed literal paths and fragments
- where: internal/schema/schema.go:232 (JSON)
- scenario: Set window.url, watch.http or a menu post.url to "https://example.com/reports/100%". The schema checks only through the slash after the authority and accepts the URL. The build's net/url parser rejects the incomplete percent escape in the path. A malformed escape in a fragment has the same problem.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: Patterns stop at the authority delimiter
- confidence: sure

## The POST schema accepts a fixed out-of-range port just before a hole
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: A post URL of "http://localhost:70000{{w.out}}/refresh", with w a run watch, matches the unrestricted digit prefix before the port hole. The build checks the fixed digits and rejects port 70000. No value of the hole can make that fixed prefix a legal port.
- evidence: read
- severity: low
- fix:
- size: line
- cause: Unbounded fixed digits in the dynamic-port alternative
- confidence: sure

## The editor rejects badge list expressions with a brace pair in a CEL comment
- where: internal/schema/schema.go:313 (JSON)
- scenario: Set badges to the YAML string "w.data.badges // {{ filled by the server", where w's declared shape gives badges type [{text: string}]. The build parses the comment and lowers the list selection. The schema treats the brace pair in the comment as the start of a forbidden template hole.
- evidence: read
- severity: low
- fix:
- size: function
- cause: Bare expression matcher skips strings but not comments
- confidence: sure

## The editor accepts a literal section header with an action when the condition has a comment
- where: internal/schema/schema.go:346 (JSON)
- scenario: Use a row with text: Refresh, header: "true // section heading", and run: [refresh]. The schema misses the literal true and accepts the action. The parser's LiteralBool recognizes the CEL literal, and checkLook rejects the unreachable action.
- evidence: read
- severity: low
- fix:
- size: function
- cause: Literal-true pattern does not recognize CEL comments
- confidence: sure

## A template command cannot get its absolute path prefix from a parameter when its name contains an equals sign
- where: internal/schema/schema.go:230 (TemplateJSON, argv definition)
- scenario: Give cmd the template default /opt/tools/report and write run: ["${cmd}=daily"] on a menu item. Substitution gives a single absolute executable path /opt/tools/report=daily, which CheckArgv accepts. The template schema applies the unchanged contains regex to the unsubstituted scalar, classifies it as a variable assignment, and reports that argv has no command.
- evidence: read
- severity: low
- fix:
- size: function
- cause: Parameter widening does not reach the argv contains constraint
- confidence: sure

## The window schema accepts interpolation that is emitted as literal text
- where: internal/schema/schema.go:210 (JSON, window properties)
- scenario: With a watch named w, write window.title as "Dashboard {{w.out}}" and window.url as "http://localhost:4747/{{w.out}}". The editor accepts both and the build emits their literal Swift strings, so the title shows braces and the request targets a path with the placeholder in it. The expression contract says holes outside watches are CEL. The fixed window configuration needs a build error for the unsupported holes.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, docs/schema.md
- size: function
- cause: Fixed window strings have no hole guard
- confidence: sure

## The POST URL pattern cannot let a hole end the authority after a port
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: Give a run watch w a JSON shape {prefix: string}, and write post.url as "http://localhost:8080{{w.data.prefix}}refresh". A value of "/api/" produces http://localhost:8080/api/refresh. The editor's port branch allows only digits and further holes before the authority delimiter and rejects this URL. The build likewise rejects the template because its validation substitutes a digit for the hole, leaving "refresh" inside the port.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: A port hole is assumed to stay inside the port
- confidence: sure

## The editor rejects an empty weight even though it builds as the default weight
- where: internal/schema/schema.go:315 (JSON)
- scenario: Write {text: Refresh, weight: "", run: [refresh]}. parseLook explicitly permits the empty weight and the app draws the regular label. The editor flags it because the enum requires a named weight and the alternative requires a hole. The same mismatch affects field items that share an empty style value with regular items.
- evidence: read
- severity: low
- fix:
- size: line
- cause: Weight enum omits the accepted empty string
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 9 findings, files read: 1 -->
