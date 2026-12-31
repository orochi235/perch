## A POST is reported as failed when its confirmation page redirects
- where: internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)
- scenario: A form endpoint accepts a POST and returns 303 to /receipt, which returns 302 to /receipt/ before serving a 200. The delegate follows the 303 as a GET, then blocks the 302 because the proposed method is GET. The app alerts that the redirect would drop the POST even though the POST already arrived and the redirect only affects the receipt.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: redirect policy ignores the method before the redirect
- confidence: sure

## POST actions buffer response bodies they never use
- where: internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)
- scenario: A post: action calls a report endpoint that responds with a large export. The completion-handler data task collects the whole response in memory even though the callback discards it and uses only the status and any transport error. A long streaming response can keep growing that buffer while the action waits for completion.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: whole-body data task for a status-only action
- confidence: sure

## Restart says launchd still holds a label when launchctl never answered
- where: internal/backend/swiftappkit/runtime/Actions.swift:199 (Act.restart)
- scenario: bootout succeeds, then launchctl print stalls for the full two-second release window. Watcher.run reports a timeout with code -1 and Launchd.lookUp returns .noAnswer. Restart discards that outcome and tells the user launchd still holds the label, although it never observed that state and the agent may already be stopped.
- evidence: read
- severity: low
- fix:
- size: function
- cause: timed-out lookup conflated with a loaded result
- confidence: sure

## A quit button labeled Cancel by interpolation can terminate the app
- where: internal/backend/swiftappkit/runtime/Actions.swift:317 (Quit.should)
- scenario: Write a quit button as `{text: "{{label.out}}"}` and have the label watch print `Cancel` without a newline. Build validation checks the unevaluated template, so the alert displays a Cancel button that quits and a second Cancel button that dismisses the alert. The same path permits a blank button when the watch has no output. The schema forbids both labels for quitting choices.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go, internal/backend/swiftappkit/render/quit.go
- size: function
- cause: quit label validation happens before interpolation only
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 4 findings, files read: 2 -->
