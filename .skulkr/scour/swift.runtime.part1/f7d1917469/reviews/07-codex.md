## Two quick clicks on Start at Login apply the same change twice
- where: internal/backend/swiftappkit/runtime/Actions.swift:194 (Act.agent)
- scenario: With an installed, enabled agent, click its Start at Login toggle twice before the first action's completion poll lands. render/menu.go emits a concrete disable verb from the old poll for both clicks. The serial queue runs disable twice and leaves the agent disabled. The schema says each click flips the field, so two clicks should leave it enabled.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: toggle direction is captured before the queued action runs
- confidence: sure

## A POST failure can claim a redirect would drop a POST the server already received
- where: internal/backend/swiftappkit/runtime/Actions.swift:156 (Act.post)
- scenario: A server accepts a POST and returns 303 to a receipt URL. The GET of the receipt returns HTTP 300 Multiple Choices with a preferred Location and no further redirect. The app reports that following the Location would drop the POST, even though the POST already went through and the failed response belongs to a GET. Only the redirect delegate knows when a redirect was actually refused for changing the method.
- evidence: read
- severity: low
- fix:
- size: function
- cause: a Location header on any 3xx is treated as a blocked POST redirect
- confidence: sure

## A preview can say a working POST field sends nothing
- where: internal/backend/swiftappkit/runtime/Preview.swift:129 (encoded(_:))
- scenario: A field uses post.url "{{query == 'local' ? 'http://localhost:8080/reload' : ''}}". The URL validator accepts a hole supplying the whole target and the emitter lowers the conditional. Typing local sends the request. The preview evaluates only query and http://localhost as user input, both produce the empty string, and the docs tooltip claims the field sends nothing.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: two arbitrary query values stand in for all user input
- confidence: sure

## A preview describes running a command even when its command name resolved to empty
- where: internal/backend/swiftappkit/runtime/Preview.swift:92 (encoded(_:))
- scenario: A run watch supplies the executable path for a menu item with run: ["{{tool.out}}", "--version"]. In a preview state where the watch fails and leaves out empty, the tooltip says it runs an empty command with --version. The actual Watcher.run finds no executable candidates and alerts without spawning anything. The action encoder shares runtime refusal checking for open and post, leaving this equally deterministic run refusal unreported.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/backend/swiftappkit/runtime/Runtime.swift, internal/site/figure/figure.go
- size: function
- cause: preview refusal checking omits run arguments
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 4 findings, files read: 2 -->
