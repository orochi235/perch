## Synchronous quit choices reply before AppKit has received terminateLater
- where: internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)
- scenario: A quit confirmation offers a button with a swift: hook or an open: action. Both call their completion inline, so the emitted delegate calls reply(toApplicationShouldTerminate:) while applicationShouldTerminate is still deciding what to return. AppKit should receive the reply after the delegate has returned terminateLater.
- evidence: read
- severity: medium
- size: function
- cause: inline completion during termination negotiation
- confidence: sure

## Starting a disabled agent can silently leave it enabled at login
- where: internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)
- scenario: Start or Restart enables a disabled service and bootstraps it. If the final launchctl disable fails or times out, the action reports success from bootstrap and the service remains enabled at login, despite the documented preservation of that setting.
- evidence: read
- severity: medium
- size: function
- cause: discarded restore outcome
- confidence: sure

## Restart can wait far longer than its two-second release deadline
- where: internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)
- scenario: A service takes time to stop and launchctl print itself takes time to answer. Restart runs up to 40 probes with independent ten-second timeouts plus sleeps, so two seconds of probe time do not end the release wait and the final error can claim two seconds after a much longer wait.
- evidence: read
- severity: medium
- size: function
- cause: iteration count instead of elapsed deadline
- confidence: sure

## Overlapping agent actions can overwrite a newer login preference
- where: internal/backend/swiftappkit/runtime/Actions.swift:97 (Act.agent)
- scenario: Start a disabled installed agent and, while bootstrap is running, reopen the menu and turn on Start at Login. Actions run on a concurrent queue, so the toggle can enable the label before Start restores the old disabled state. The user's later choice is lost when the two actions finish.
- evidence: read
- severity: medium
- size: design
- cause: concurrent changes during temporary enable
- confidence: sure

## A busy stdout pipe can keep a watch from enforcing its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:394 (Watcher.Capture.drain)
- scenario: A command that streams logs has several workers continually replenishing stdout, with an error queued on stderr. The drain loop reads stdout until EOF or EAGAIN, so as long as the pipe stays ready the outer loop cannot drain stderr, reap the child or send the timeout signal. Reaching the output cap does not yield control.
- evidence: read
- severity: medium
- size: function
- cause: unbounded drain per ready descriptor
- confidence: sure

## A timed-out HTTP poll leaves its request running into later polls
- where: internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)
- scenario: A server sends a response slowly but keeps sending data frequently enough to avoid the request's inactivity timeout. After ten seconds perch returns and can start another poll, while the first data task continues receiving and buffering its body. Repeated polls accumulate outstanding work against the same endpoint instead of ending each timed-out request.
- evidence: read
- severity: medium
- size: function
- cause: semaphore deadline without task cancellation
- confidence: sure

## A failed launchd query is reported as enabled at login
- where: internal/backend/swiftappkit/runtime/Runtime.swift:249 (Launchd.disabled)
- scenario: A disabled service is installed and launchctl print-disabled times out while launchd is busy. The poll treats the missing output as a successful lookup with no entry and draws Start at Login checked. If clicked, that stale answer makes the toggle request disable again instead of enabling the service.
- evidence: read
- severity: medium
- size: design
- cause: lookup failure and absent label share the same result
- confidence: sure

## Command timeouts move when the system clock changes
- where: internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)
- scenario: A watch is running with a one-minute timeout when the system clock is corrected backward by several minutes. The Date differences delay the timeout by the correction, and a clock correction during the termination grace period likewise changes when SIGKILL is sent. Both deadlines should use elapsed time.
- evidence: read
- severity: low
- size: function
- cause: wall clock used for elapsed deadlines
- confidence: sure

## Malformed HTTP watch URLs build into permanently failing widgets
- where: internal/backend/swiftappkit/runtime/Runtime.swift:410 (Watcher.http)
- scenario: A watch contains `http: localhost:4747/health`, omitting the HTTP scheme. Watch.Validate accepts the string and watchCall emits it unchanged. URLSession cannot GET that address and the widget keeps reporting failure. The malformed static HTTP URL should be rejected at build time.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: missing build-time validation of watch URLs
- confidence: sure

## Preview shortcuts replace arrow and function keys with the same bullet
- where: internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)
- scenario: A docs menu uses the supported cmd+left and f1 shortcuts. The emitter encodes both as AppKit function-key scalars, and the preview prints them as ⌘• and •. The figure displays those strings verbatim, so readers cannot recover the configured keys.
- evidence: read
- severity: low
- size: function
- cause: generic placeholder for recognized function-key scalars
- confidence: sure

## A search field with an empty placeholder becomes an ordinary row in previews
- where: internal/backend/swiftappkit/runtime/Preview.swift:123 (encoded)
- scenario: A docs recipe previews a field whose placeholder template renders an empty string when the watch leaves out the label. The Swift menu still draws a search field, but the frame carries only an empty field string as the node's kind indicator. The Go renderer checks for a nonempty string and draws an ordinary blank action row.
- evidence: read
- severity: low
- fix: internal/preview/preview.go, internal/site/figure/figure.go
- size: design
- cause: field kind inferred from presence of placeholder text
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 11 findings, files read: 3 -->
