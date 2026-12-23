## Starting a disabled LaunchAgent can silently leave it enabled at login
- where: internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)
- scenario: Start an installed agent with Start at Login unchecked. If temporary enable and bootstrap succeed but the final launchctl disable times out or fails, the action reports success and leaves the login preference enabled. The action should restore the old preference or report that restoration failed.
- evidence: read
- severity: medium
- size: function
- cause: discarded restoration result
- confidence: sure

## Previews replace supported arrow and function shortcuts with a bullet
- where: internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)
- scenario: Preview a Run item with key cmd+left, or one with key f1. KeyCombo emits AppKit function-key scalars for both, so the frame shows ⌘• or • instead of the arrow or F1 label the menu uses. Distinct shortcuts can look identical in the preview.
- evidence: read
- severity: low
- size: function
- cause: function-key scalars collapsed to a placeholder
- confidence: sure

## Continuous output can keep a run watch from enforcing its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:394 (Capture.drain)
- scenario: A watch with a short timeout runs a continuous producer such as yes. While the producer keeps its pipe readable, drain keeps reading even after the capture cap, so Watcher.run cannot reach the timeout check or service the other stream. Returning to the outer loop after a bounded amount of work would let the watch enforce its deadline.
- evidence: read
- severity: medium
- size: function
- cause: unbounded work per pipe drain
- confidence: sure

## A wall-clock adjustment changes how long run watches can block polling
- where: internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)
- scenario: A run watch is waiting on a stalled command when the user sets the system clock back an hour. The timeout comparison uses wall-clock Date values and can delay stopping it by an hour, blocking subsequent polls. The configured elapsed timeout, TERM grace period and post-exit drain period should use a monotonic clock.
- evidence: read
- severity: medium
- size: function
- cause: elapsed deadlines measured against wall time
- confidence: sure

## Run silently truncates YAML arguments containing an embedded NUL
- where: internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)
- scenario: A JSON watch returns a string containing an embedded NUL, such as the contents of a file exposed as a JSON field. A menu Run action uses that field as an argument. JSONDecoder preserves the NUL, but strdup passes only the prefix to the command, which can succeed with the wrong argument. An argument that POSIX cannot represent should fail explicitly.
- evidence: read
- severity: low
- size: function
- cause: unchecked conversion to NUL-terminated argv
- confidence: sure

## Timed-out HTTP watches leave their requests running
- where: internal/backend/swiftappkit/runtime/Runtime.swift:426 (Watcher.http)
- scenario: A local endpoint trickles a response often enough to avoid the five-second request inactivity timeout but takes longer than ten seconds overall. The semaphore deadline returns the default outcome without canceling the task. Later polls issue new requests while previous tasks are still streaming, consuming connections and buffering discarded bodies.
- evidence: read
- severity: medium
- size: function
- cause: semaphore deadline does not cancel URLSession task
- confidence: sure

## HTTP watches can report success for a broken response body
- where: internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)
- scenario: An endpoint returns HTTP 200 with a Content-Length and disconnects partway through the body. When URLSession supplies the response metadata with a transfer error, the watch sets ok from the status alone, so a health item can say the service is up while its JSON is empty. The error should make ok false.
- evidence: read
- severity: medium
- size: line
- cause: ignored URLSession completion error
- confidence: likely

## Restart can wait far longer than its documented two-second release deadline
- where: internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)
- scenario: Under load, launchctl print takes a few hundred milliseconds and keeps reporting a label during teardown. Restart waits up to forty print calls, each with its own ten-second timeout, in addition to the sleeps. It can keep the user waiting well past two seconds and still describe the wait as two seconds.
- evidence: read
- severity: medium
- size: function
- cause: retry count substitutes for elapsed deadline
- confidence: sure

## Quit actions can answer before the app enters deferred termination
- where: internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)
- scenario: Select a quit prompt button that calls a synchronous Swift hook or opens a path. Act invokes completion inline, so the generated delegate calls reply(toApplicationShouldTerminate:) while it is still deciding whether to return terminateLater. The reply should be delivered after AppKit has received terminateLater, including for synchronous failures.
- evidence: read
- severity: medium
- size: line
- cause: inline completion on a deferred delegate reply
- confidence: likely

## Preview frames drop the submenu gutter setting
- where: internal/backend/swiftappkit/runtime/Preview.swift:118 (encoded MenuNode)
- scenario: Preview a submenu with gutter: false, as in the backend look test. The emitter puts gutter: false into Look and the live menu uses it, but the encoded submenu frame is identical to one with the default gutter, leaving the preview consumer unable to reproduce the checkmark-column layout.
- evidence: read
- severity: low
- size: line
- cause: gutter omitted during serialization
- confidence: sure

## A Start operation can overwrite a concurrent Start at Login choice
- where: internal/backend/swiftappkit/runtime/Actions.swift:138 (Act.bootstrap)
- scenario: A disabled, stopped agent exposes both Start and the Start at Login toggle. Click Start, reopen the menu while bootstrap is pending, and check Start at Login. Both actions dispatch independently, so the explicit enable can complete before Start's final disable and be overwritten by it. The preference should reflect the explicit toggle after Start finishes.
- evidence: read
- severity: medium
- size: design
- cause: temporary preference mutation races against user actions
- confidence: sure

## A failed bootout is misreported as a two-second release delay
- where: internal/backend/swiftappkit/runtime/Actions.swift:122 (Act.restart)
- scenario: Restart an installed, loaded agent whose bootout command fails while launchctl print still succeeds. The action discards the actual launchctl error, polls the unchanged agent, then says launchd still holds the label after two seconds. It should surface the stop failure while preserving the supported case where an already-stopped agent can be started by Restart.
- evidence: read
- severity: medium
- size: function
- cause: discarded bootout result
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 12 findings, files read: 3 -->
