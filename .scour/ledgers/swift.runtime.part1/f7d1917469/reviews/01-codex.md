## An empty interpolated open target opens a directory
- where: internal/backend/swiftappkit/runtime/Actions.swift:37 (Act.open)
- scenario: A menu item uses `open: "{{config.data.path}}"` with a declared string path. A failed watch or a response that omits the path supplies the empty string. The action passes it to the filesystem URL initializer and asks Workspace to open the resulting directory instead of reporting that there is no target. On a quit button, success also lets the app quit.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: line
- cause: empty target falls through to file URL construction
- confidence: sure

## POST actions buffer response bodies they never use
- where: internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)
- scenario: A POST action calls an endpoint that generates a large report or streams its output. The completion-handler data task accumulates the response body in memory until the transfer ends. The action uses only the final status and transfer error, so a sufficiently large response can exhaust the menu bar app's memory before it can report completion.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: completion-handler data task accumulates unused response data
- confidence: sure

## Preview samples cannot reproduce an HTTP 200 with a failed transfer
- where: internal/backend/swiftappkit/runtime/Preview.swift:52 (HTTPOutcome.init(sample:))
- scenario: A server sends HTTP 200 headers and then cuts the connection before the response body finishes, as in the runtime HTTP test's broken-response case. The app can bind status 200 and ok false. In a docs state, status 200 forces ok true, so the preview cannot show the state selected by `server.status == 200 && !server.ok` for that same response.
- evidence: read
- severity: low
- fix: internal/preview/preview.go
- size: design
- cause: preview infers transport success entirely from the HTTP status
- confidence: sure

## Preview keeps a status badge the app removes
- where: internal/backend/swiftappkit/runtime/Preview.swift:83 (encoded(_:), Face overload)
- scenario: A status badge reads a command's stdout and the command emits just a newline when there is nothing to report. The app normalizes it to an empty badge via StatusButton.oneLine. The preview frame retains the newline as a nonempty badge, so the site emits a badge span and includes it in the status item's layout.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: face serialization skips status badge normalization
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 4 findings, files read: 2 -->
