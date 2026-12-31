## A combining mark at the start of an environment value can crash a run watch
- where: internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)
- scenario: A watch uses `run: ["LABEL=́a", printenv, LABEL]`, with U+0301 immediately after the equals sign. The parser and the runtime's byte-based prefix check accept the assignment, but Swift's Character-based split sees the equals and mark as one character, returns one part, and traps at `halves[1]`. The child should receive the value as written.
- evidence: read
- severity: low
- fix:
- size: line
- cause: byte-based detection followed by grapheme-based splitting
- confidence: sure

## A run watch can accept success after its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)
- scenario: A watched command with a short timeout exits just after the deadline while the poller is draining its pipes or waiting to be scheduled. The loop reaps it before checking the clock, sets `exitedAt`, and skips the timeout path. A late exit of 0 therefore yields `.ok == true` instead of `.code == -1` and a timeout note. The millisecond poll timeout also rounds the remaining time upward.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: exit wins over an expired deadline
- confidence: sure

## An unanswered LaunchAgent poll can overwrite a newer successful lookup
- where: internal/backend/swiftappkit/runtime/Runtime.swift:744 (Watcher.launchAgent)
- scenario: Two watches name the same launchd label and run concurrently, as the generated poller allows. With `loaded=true` cached, one lookup fails and reads that cached value. The other lookup confirms that the agent was stopped and stores `loaded=false` before the first task resumes and writes `true` back. If the next lookup also fails, a menu can offer Stop again even though the last answer from launchd was that the agent is gone.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: fallback cache read written back as an observation
- confidence: sure

## An HTTP watch can exhaust memory buffering its response
- where: internal/backend/swiftappkit/runtime/Runtime.swift:699 (Watcher.http)
- scenario: A watch URL returns a large download or log export, for example when a local dashboard endpoint redirects to the export itself. The completion-handler data task buffers the body before the runtime can inspect its status or decode its text. The ten-second deadline bounds time but does not bound bytes, especially for a local response or concurrent watches. A watch can take down the entire app instead of failing with bounded memory.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: whole-body buffering with no byte limit
- confidence: sure

## An HTTP watch can return success after its wait has timed out
- where: internal/backend/swiftappkit/runtime/Runtime.swift:713 (Watcher.http)
- scenario: A response finishes just before the overall deadline, and the callback is still decoding its text under the outcome lock when the semaphore wait expires. Cancellation cannot undo an already delivered completion. Reading `box.current` blocks on the decoder, then returns the success the callback stored even though the watcher took its timeout branch.
- evidence: read
- severity: low
- fix:
- size: function
- cause: timeout path still waits for and returns the completion result
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 5 findings, files read: 1 -->
