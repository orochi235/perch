## Quitting can kill a run action that is still writing output
- where: internal/backend/swiftappkit/runtime/Runtime.swift:501 (Watcher.run)
- scenario: Start a run action that prints progress between steps, then quit before its next print. The app is the sole reader of the child's output pipes. Once it exits, the next print can terminate the command with SIGPIPE because the spawn attributes restore the default signal disposition. The remaining steps never run even though the schema says an action's command is left to finish.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: action output depends on an app-owned pipe reader
- confidence: sure

## The run timeout starts after the command has already been launched
- where: internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)
- scenario: A watch sets a short timeout and the app thread is descheduled after posix_spawn starts the command, for instance while several watches launch together on a busy Mac. The child keeps running during that interval, but the clock starts only after registration and pipe setup. A child that ran longer than its timeout and finished before the delayed deadline can be reported as successful. The schema requires a command still running at its timeout to fail.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: start timestamp taken after spawning and pipe setup
- confidence: sure

## Timeout cleanup can lose a reparented worker that changes process group
- where: internal/backend/swiftappkit/runtime/Runtime.swift:781 (Family.look)
- scenario: A watched launcher remains running while an intermediate helper starts a worker in the launcher's process group and exits. At timeout, the reparented worker receives the group SIGTERM and moves into a new process group as it enters a long cleanup. The ancestry walk never recorded it, so the SIGKILL pass misses it after the group change. It remains in the original session, so the documented exception for a detached daemon does not apply.
- evidence: read
- severity: low
- fix:
- size: design
- cause: family tracking records descendants but misses reparented group members
- confidence: likely

## An oversized HTTP response can lose its status at the polling deadline
- where: internal/backend/swiftappkit/runtime/Runtime.swift:838 (Watcher.Receiver.urlSession)
- scenario: A server sends a 200 response whose body crosses 4 MiB just before the polling deadline. The data callback sees the response and cancels the task, but if the completion callback runs after the semaphore wait expires and the outcome is read, the caller gets status 0. The schema promises status 200 with an empty body and ok false for this case. The oversize decision has already been made before the wait ends.
- evidence: read
- severity: low
- fix:
- size: function
- cause: oversize outcome published only by the task completion callback
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 4 findings, files read: 1 -->
