## A POST action stops following ordinary redirects after a 303
- where: internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)
- scenario: An accepted POST returns 303 to a receipt URL. The receipt URL redirects the resulting GET with a 302 to its canonical location, where it would return 200. The delegate rejects that GET-to-GET redirect and raises a failure alert claiming the redirect would drop the POST. The 303 already authorized the switch to GET, so the receipt redirect drops nothing.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: Redirect policy checks the proposed method without checking the current method.
- confidence: sure

## Quitting during Start can leave a disabled LaunchAgent enabled at login
- where: internal/backend/swiftappkit/runtime/Actions.swift:222 (Act.bootstrap)
- scenario: Start a disabled agent and immediately choose the default Quit while bootstrap is still running. The enable command has already changed launchd's persistent setting, and the restoring disable runs on the app's dispatch queue only after bootstrap returns. Termination can kill that queue before the disable runs, leaving a job the user had turned off set to load at login.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go
- size: design
- cause: Termination does not coordinate with an in-flight temporary enable.
- confidence: sure

## POST actions buffer the entire response even though they discard its body
- where: internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)
- scenario: A POST triggers an export and returns a large archive, directly or through a documented 303. The completion-handler data task accumulates the full archive in memory before reporting the status. A response large enough can exhaust the menu bar app's memory and prevent the action from completing.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: A buffering data task is used for a status-only response.
- confidence: sure

## An empty evaluated open target can open the app's working directory
- where: internal/backend/swiftappkit/runtime/Actions.swift:37 (Act.open)
- scenario: Use `open: "{{server.out}}"` as in the preview test fixture, and click it after the HTTP watch fails without a response body. The emitted action passes an empty string. File URL construction resolves that empty relative path against the working directory, so Finder can open an unrelated directory and the action reports success instead of alerting that there is no target.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: An empty target falls through to relative file URL construction.
- confidence: likely

## Restart can report that launchd still holds a label after getting no answer
- where: internal/backend/swiftappkit/runtime/Actions.swift:190 (Act.restart)
- scenario: Bootout succeeds and frees the label, but the first subsequent launchctl print stalls until the two-second lookup budget expires. The timeout is discarded, so the alert claims launchd still holds the label even though no successful lookup has said that. Giving up on the restart is appropriate, but the alert should report that release could not be confirmed.
- evidence: read
- severity: low
- fix:
- size: function
- cause: Timeout results are discarded and the fallback assumes the label was observed loaded.
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 5 findings, files read: 2 -->
