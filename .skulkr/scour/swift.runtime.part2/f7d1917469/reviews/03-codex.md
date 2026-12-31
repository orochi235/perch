## An environment value starting with a combining mark can crash the app
- where: internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)
- scenario: A valid watch uses `run: ["PREFIX=\u0301", /usr/bin/printenv, PREFIX]`. CheckArgv and setsVariable both see the ASCII equals, but the Swift Character split sees the equals and following combining accent as one character. The result has one element and reading halves[1] traps. The command should receive the value intact.
- evidence: read
- severity: low
- fix:
- size: line
- cause: byte-level classification followed by grapheme-level splitting
- confidence: sure

## The run loop can accept a command that finishes after its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)
- scenario: A watch with a short timeout runs a command whose final write and exit happen just after the deadline. poll rounds its wait up to milliseconds, and the poll worker can also resume late under load. The loop drains and reaps first, sets exitedAt, then skips the timeout branch and reports the command's normal exit code. A command still running at its deadline should yield code -1 and the timeout note.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: exit observed before checking the deadline
- confidence: sure

## A large HTTP response can exhaust memory during a watch
- where: internal/backend/swiftappkit/runtime/Runtime.swift:699 (Watcher.http)
- scenario: An HTTP watch points at a local API that returns an unexpectedly large export. URLSession's completion-handler data task collects the full body before the runtime can inspect or decode it, and concurrent watches can do the same. A fast response can exhaust the app's memory before the time limit. Bound response buffering so a failed or oversized watch leaves the menu usable.
- evidence: read
- severity: medium
- fix: docs/schema.md
- size: function
- cause: whole response buffered without a size limit
- confidence: sure

## A failed LaunchAgent lookup can overwrite a concurrent successful lookup
- where: internal/backend/swiftappkit/runtime/Runtime.swift:744 (Watcher.launchAgent)
- scenario: Two watches use the same launchd label. During the first poll, one print fails and reads the empty cache, then pauses. The other successfully reads and stores the running job. The failed watch resumes and overwrites it with its empty fallback. If the next print fails, the menu reports the job stopped and may offer Start. A failed lookup should leave the last successful answer in the cache.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: failed lookup writes its fallback back to the shared cache
- confidence: sure

## A timed-out command can leave a worker running if it detaches during shutdown
- where: internal/backend/swiftappkit/runtime/Runtime.swift:559 (Watcher.run)
- scenario: A watched supervisor handles SIGTERM by starting a cleanup worker in a new process group and waiting for it. The worker did not exist when the timeout took its one descendant snapshot. At the end of the grace period, SIGKILL reaches the supervisor's group, but the worker survives even though it was still traceable through its parent until then. Repeated timeouts can leave several workers running.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: descendant snapshot taken only before SIGTERM
- confidence: sure

## Quitting the app leaves its in-flight run watches alive
- where: internal/backend/swiftappkit/runtime/Runtime.swift:497 (Watcher.run)
- scenario: While a watch command is still running, choose Quit. Watcher.run owns the child's PID in a local variable and the app exits before the timeout loop can signal its process group. A command such as a local script stuck waiting for a service can outlive the widget indefinitely. App teardown should terminate active watch groups while allowing action commands to finish.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go, docs/schema.md
- size: design
- cause: watch process groups have no app-level lifetime tracking
- confidence: sure

## An HTTP request can publish success after the watch deadline expires
- where: internal/backend/swiftappkit/runtime/Runtime.swift:712 (Watcher.http)
- scenario: A slow endpoint finishes as the outer semaphore wait expires. If the completion handler stores a successful response before box.current is read, the watch reports ok and the response body even though the wait timed out. If the polling thread wins the race, the same timeout reports failure. A timed-out wait should consistently return failure.
- evidence: read
- severity: low
- fix:
- size: line
- cause: timeout cancels the task but still returns the completion handler's mutable result
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 7 findings, files read: 1 -->
