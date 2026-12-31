## A combining mark after an environment assignment's equals sign crashes the app
- where: internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)
- scenario: Use a field with `run: ['LABEL={{query}}', /usr/bin/printenv, LABEL]` and submit text that starts with a combining acute accent, which can be pasted directly. The byte-based assignment check finds the equals sign, but Swift's Character-based split treats the equals sign and accent as one character, so indexing the missing value traps. The command should receive the submitted value.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: byte-based recognition followed by grapheme-based splitting
- confidence: sure

## A command that exits after its timeout can be reported as successful
- where: internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)
- scenario: A run watch reaches its deadline just before its command exits normally. If the polling thread resumes after both events, or crosses the deadline while draining busy pipes, waitpid records the exit before the timeout check and suppresses that check. The result is code 0 and ok true even though the command outlasted the configured timeout.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: checking for a reaped exit before resolving an expired deadline
- confidence: sure

## An HTTP watch can exhaust the app's memory before its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:699 (Watcher.http)
- scenario: Point an HTTP watch at a fast local server URL that serves a large export, or an endpoint that unexpectedly redirects to one. URLSession buffers the entire response for the completion handler, which allocates a string from it while the body is still live. A response large enough to exhaust memory can take the app down within the ten-second timeout. The watch should fail without taking down the app.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: whole-body buffering with a time limit alone
- confidence: sure

## A failed LaunchAgent lookup can overwrite a concurrent successful observation
- where: internal/backend/swiftappkit/runtime/Runtime.swift:746 (Watcher.launchAgent)
- scenario: Declare two watches for the same label, which can also happen when two uses of the shipped service template target the same agent. One watch's launchctl call fails and reads the cached stopped state. Before it writes that state back, the other watch successfully reads and caches the now-running agent. The failed watch then overwrites that answer, so a subsequent failure can show the agent as stopped even though the last successful observation saw it running.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: publishing a cached fallback as a new observation
- confidence: sure

## The no-shebang fallback misreads a relative script path starting with a dash
- where: internal/backend/swiftappkit/runtime/Runtime.swift:504 (Watcher.run)
- scenario: Configure a run command as `-tools/status`, an executable relative script containing shell commands without a shebang. The initial spawn finds it and returns ENOEXEC, then the fallback passes `-tools/status` as the first shell argument where it is parsed as options. It should run the file, as the fallback already does for an absolute path to the same script.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: shell fallback passes a file operand through option parsing
- confidence: sure

## Timeout cleanup misses a subprocess started by a termination handler
- where: internal/backend/swiftappkit/runtime/Runtime.swift:564 (Watcher.run)
- scenario: A watched supervisor handles SIGTERM by starting a cleanup helper in a separate process group and waiting for it. The helper is created after the one descendant scan. At the end of the grace period SIGKILL reaches the supervisor and the original list of strays, but leaves the helper running even though its parent was still alive when the final signal was sent.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: no descendant rescan before timeout escalation
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 6 findings, files read: 1 -->
