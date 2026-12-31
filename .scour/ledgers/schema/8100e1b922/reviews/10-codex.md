## The editor accepts a blank command after environment settings
- where: internal/schema/schema.go:230 (JSON, argv)
- scenario: A watch uses `run: [LANG=C, "", echo]`. The first element satisfies the nonblank item rule and `echo` satisfies `contains`, so the editor accepts it. CheckArgv stops skipping environment settings at the empty second element and rejects it as the command. The command check should account for the first element after the environment settings.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the command search skips empty elements as well as environment settings
- confidence: sure

## The template editor rejects a parameterized absolute command containing an equals sign
- where: internal/schema/schema.go:460 (acceptParamsWithin)
- scenario: A template sets `params: {dir: /usr/local/bin}` and a watch uses `run: ["${dir}/report=live"]`. The inherited argv `contains` rule sees a string containing an equals sign that starts with a dollar sign and rejects the array as all environment settings. Template substitution produces `/usr/local/bin/report=live`, which CheckArgv and the Swift command runner treat as the executable path. The template editor should allow the argument that can provide this command.
- evidence: read
- severity: low
- fix:
- size: function
- cause: parameter widening skips the argv contains constraint
- confidence: sure

## The window editor accepts app shortcuts reserved by the window menu
- where: internal/schema/schema.go:65 (JSON, root exclusions)
- scenario: Set `app.hotkey: cmd+r` and `window: {url: "http://localhost:4747/"}`. Each key passes editor validation, but the build rejects the app hotkey because Reload uses it. The same root object can express that exclusion, including the additional shortcuts reserved when zoom is configured.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: no cross-property rule for the window's reserved shortcuts
- confidence: sure

## The URL schema lets malformed path and fragment escapes through
- where: internal/schema/schema.go:232 (JSON, httpURL)
- scenario: Set `window.url` or a watch's `http` to `http://localhost:4747/reports/100%`. The schema matches through the slash and ignores the rest. CheckHTTPURL rejects the malformed escape when net/url parses the path. The same issue applies to malformed escapes in a fragment and to literal POST URLs.
- evidence: read
- severity: low
- fix:
- size: function
- cause: URL validation stops at the authority delimiter
- confidence: sure

## The POST editor accepts a missing host
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: A menu action uses `post: {url: "http:///refresh"}`. The POST-specific authority can match zero characters even when there is no hole, so the slash satisfies the following delimiter and the editor accepts it. CheckHTTPURLHoles delegates to CheckHTTPURL for this literal URL, which rejects it for lacking a host.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the entire POST authority is optional
- confidence: sure

## The POST editor accepts a dynamic port whose literal digits already exceed 65535
- where: internal/schema/schema.go:43 (holeAuthority)
- scenario: A menu action uses `post: {url: "http://localhost:70000{{worker.pid}}/reload"}` with a launchagent watch named worker. The editor's dynamic-port branch accepts arbitrary written digits beside a hole. CheckHTTPURLHoles substitutes 1 and 2 to isolate the written digits, then rejects the port because those digits alone are 70000.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the dynamic-port branch skips the bound on written digits
- confidence: sure

## The template editor accepts agent and toggle targets outside self
- where: internal/schema/schema.go:382 (TemplateJSON)
- scenario: A template declares a launchagent watch called worker and writes `agent: worker.stop` or `toggle: worker.enabled` in its default menu. TemplateJSON keeps the main file's target patterns, so both pass editor validation. When the template is used, AgentWatch rejects these targets and directs the author to `self.worker`. The template-specific menu definition can enforce the prefix while retaining parameter substitution.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: menu target patterns are reused across different expression scopes
- confidence: sure

## The badges expression schema rejects literal braces in CEL comments
- where: internal/schema/schema.go:313 (JSON, badges)
- scenario: A menu item writes `badges: "w.data.badges // use {{ }} only in list entries"`, where w has a declared badge list. The regex treats the braces in the comment as interpolation and the editor rejects the item. ParseBadges accepts the expression because CEL ignores the comment, and the backend can lower the same list selection as `w.data.badges`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: interpolation detection skips quoted strings but scans CEL comments
- confidence: sure

## The editor rejects an empty weight that the build treats as the default
- where: internal/schema/schema.go:315 (JSON, menu weight)
- scenario: A menu item uses `{text: Reload, weight: "", run: [my-tool, reload]}`. The schema accepts only a named weight or a string with a hole. parseLook explicitly accepts an empty string, and the emitted item uses its default font weight. An explicit empty string should pass the editor too.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the weight alternatives omit the parser's empty value
- confidence: sure

## The editor accepts a commented literal header with an action
- where: internal/schema/schema.go:346 (JSON, always)
- scenario: A menu item uses `{text: Refresh, header: "true // section label", run: [my-tool, refresh]}`. The schema's literal-true rule only allows spaces and parentheses around true, so the editor accepts the action. The parser strips the CEL comment when recognizing the literal and checkLook rejects an action on an unconditional header.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the literal-true pattern omits CEL comments
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 10 findings, files read: 1 -->
