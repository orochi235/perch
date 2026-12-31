## A timed-out watch drops its shutdown registration while its descendants are still running
- where: internal/backend/swiftappkit/runtime/Runtime.swift:605 (Watcher.run)
- scenario: A shell watch hits its timeout, and its SIGTERM trap starts a worker in the same process group before exiting. The worker starts after the initial group signal. The wait loop reaps the shell and unregisters the family immediately, so quitting during the grace period never sends the new worker the documented shutdown SIGTERM.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: shutdown registration follows the leader's lifetime rather than the cleanup lifetime
- confidence: sure

## A watch can exceed its timeout before the runtime starts measuring it
- where: internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)
- scenario: A short-timeout command begins at posix_spawn, but the app is descheduled or suspended immediately afterward. If the command exits during that pause, its recorded exit time can predate started, so the runtime reports success even though the command ran longer than its timeout. Start measuring from the successful spawn attempt.
- evidence: read
- severity: low
- fix:
- size: function
- cause: deadline starts after spawning and pipe setup
- confidence: sure

## Interpolation can turn the command argument into an environment assignment
- where: internal/backend/swiftappkit/runtime/Runtime.swift:474 (Watcher.run)
- scenario: A field with `run: ["{{query}}", date]` passes build validation with its first element in the command position. Typing `TZ=UTC` makes the runtime consume that element as an assignment and run `date` instead. The field contract says the text is passed as typed in one argument, and the command position established by the spec should survive interpolation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: runtime infers the command position again from rendered arguments
- confidence: sure

## Quitting can interrupt a LaunchAgent action by canceling its lookup as if it were a watch
- where: internal/backend/swiftappkit/runtime/Runtime.swift:365 (Launchd.lookUp)
- scenario: Choose Restart, let bootout finish, then quit while the action is waiting on a launchctl print probe. The runtime registers that probe as ending with the app and terminates it, so the action may stop after bootout and leave the service down. The disabled-job Start path has the same shutdown classification at line 428 for its print-disabled probe. Action probes should follow the lifetime of the action they serve.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: shared lookup hard-codes watch shutdown policy
- confidence: sure

## An explicit executable path loses its real launch error
- where: internal/backend/swiftappkit/runtime/Runtime.swift:540 (Watcher.run)
- scenario: Set a run watch to `[/usr/bin/true/status]`, where an intermediate component is a file. The only spawn attempt returns ENOTDIR, but the PATH-search continuation discards it and reports ENOENT and code 127. The explicit path should report the actual not-a-directory error, as perch shape --from already does.
- evidence: read
- severity: low
- fix:
- size: line
- cause: PATH miss handling also discards errors from explicit paths
- confidence: sure

## HTTP completion can overwrite the timed-out watch result
- where: internal/backend/swiftappkit/runtime/Runtime.swift:873 (Watcher.http)
- scenario: A trickling 200 response completes as the watch's ten-second semaphore wait expires. If the task has already completed successfully and its delegate publishes before the polling thread reads the box, cancellation has no effect and the expired call returns ok=true. The timeout branch should commit a failed result independently of later delegate publication.
- evidence: read
- severity: low
- fix:
- size: function
- cause: timeout path returns a result still writable by the completion delegate
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 6 findings, files read: 1 -->
