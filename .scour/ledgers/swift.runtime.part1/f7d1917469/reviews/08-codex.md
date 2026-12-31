## Search-field previews can report an input-dependent POST refusal as unconditional
- where: internal/backend/swiftappkit/runtime/Preview.swift:132 (encoded(_: MenuNode))
- scenario: A field posts to a fixed valid URL with body keys `query`, `http://localhost`, and `{{query}}`. Both hard-coded probe inputs collide with a different literal key, so the preview says the POST sends nothing because of a duplicate key. A real input such as `alice` yields three distinct keys and the app sends it.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: two probe inputs stand in for query dependence
- confidence: sure

## An unknown dynamic menu symbol can block the documentation build
- where: internal/backend/swiftappkit/runtime/Preview.swift:138 (encoded(_: MenuNode))
- scenario: A row uses `icon: "{{it.icon}}"` and a state fence resolves it to `unknown.example.symbol`. The app draws the row without an icon, as the schema specifies. The preview publishes the unknown name, so `figure.MissingSymbols` blocks the site build for lack of a stand-in. The frame should omit the icon and the site should draw the row.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: menu icon serialization skips symbol lookup
- confidence: sure

## Quitting during Restart can leave the LaunchAgent stopped
- where: internal/backend/swiftappkit/runtime/Actions.swift:221 (Act.restart)
- scenario: Select `agent: worker.restart` on a running job, then quit the app once bootout has taken effect while launchd is still releasing the label. The wait and eventual bootstrap exist only in the app's dispatch queue, so they disappear with the process and the job stays stopped. The restart already underway should finish after the app quits, as the disabled-job Start sequence does.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: restart continuation lives in the app process
- confidence: sure

## A preview describes running a command even when its command name resolves to empty
- where: internal/backend/swiftappkit/runtime/Actions.swift:39 (Act.refusal)
- scenario: A menu item uses `run: ["{{command.out}}", "--reload"]` and a state fence gives `command` a failed exit with no stdout. The site says the item runs `'' --reload`. `Watcher.run` cannot spawn anything for that argv, so the live app only shows a failure alert. The preview should reflect the refusal, as it does for an empty `open` target.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/site/figure/figure.go
- size: function
- cause: shared action refusal omits deterministic argv errors
- confidence: sure

## A terminal 300 response can be mislabeled as a redirect that would drop the POST
- where: internal/backend/swiftappkit/runtime/Actions.swift:158 (Act.post)
- scenario: A POST endpoint responds with `300 Multiple Choices` and a `Location` naming its preferred representation. The failure alert says the redirect would drop the POST even though the response was simply a terminal non-2xx and the redirect delegate never refused a method change. The alert should report the HTTP failure and reserve that explanation for a redirect the delegate refused.
- evidence: read
- severity: low
- fix:
- size: function
- cause: redirect refusal inferred from any 3xx with a Location
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 5 findings, files read: 2 -->
