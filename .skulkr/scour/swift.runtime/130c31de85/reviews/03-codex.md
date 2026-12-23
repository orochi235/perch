## Synchronous quit actions reply before AppKit receives terminateLater
- where: internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)
- scenario: Choose a quit button with a documented swift action or open action. Act.swift and Act.open call Done inline, so the generated applicationShouldTerminate delegate calls reply(toApplicationShouldTerminate:) before returning .terminateLater, even though AppKit expects the reply after that return. This can leave the quit pending after the action finishes.
- evidence: read
- severity: medium
- size: line
- cause: synchronous completion inside the termination delegate
- confidence: likely

## Starting a disabled agent can report success while leaving it enabled at login
- where: internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)
- scenario: Start an installed job that is off at login. If enable and bootstrap succeed but the final disable command times out or fails, the action returns bootstrap's success and raises no alert, even though the job's login preference may have changed. A quit button using the same action can then terminate the app.
- evidence: read
- severity: medium
- size: function
- cause: discarded restoration result
- confidence: sure

## Restart can spend longer than two seconds waiting for launchd to release the label
- where: internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)
- scenario: Restart a loaded service while launchctl print is slow and keeps returning a loaded result. The code waits for up to 40 command invocations plus 40 sleeps and only the sleeps total two seconds. Even one print may take ten seconds before timeout handling, exceeding the documented release wait.
- evidence: read
- severity: medium
- size: function
- cause: iteration count used as a deadline
- confidence: sure

## Preview shortcuts collapse arrows and function keys to the same bullet
- where: internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)
- scenario: Preview a menu with the documented cmd+left and f1 shortcuts. KeyCombo emits AppKit function-key scalars for these, but the preview shows ⌘• and • instead of ⌘← and F1, so different keys with the same modifiers are indistinguishable.
- evidence: read
- severity: low
- size: function
- cause: generic substitution for function-key scalars
- confidence: sure

## A continuously readable pipe can keep a run watch from enforcing its timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:394 (Capture.drain)
- scenario: Poll a noisy command with multiple workers continually writing logs to stdout and one worker writing to stderr. If stdout stays readable across reads, drain keeps reading even after it has hit the capture cap. The outer loop cannot service stderr, reap the child, or enforce the configured timeout until stdout produces EAGAIN or EOF. The same loop can defeat the one-second cutoff when an exited command leaves a noisy descendant holding its pipe.
- evidence: read
- severity: medium
- size: function
- cause: unbounded work per ready descriptor
- confidence: sure

## Run watch deadlines move when the wall clock changes
- where: internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)
- scenario: Correct the Mac's clock backward while a run watch is waiting on a hung command with a one-minute timeout. Every elapsed-time check uses Date, so the poll can stay occupied beyond one minute by the amount of the correction. A forward correction can terminate a healthy watch before its configured time has elapsed. The same clock controls the TERM grace period and the time allowed for inherited pipes to close.
- evidence: read
- severity: low
- size: function
- cause: wall clock used for elapsed deadlines
- confidence: sure

## Timed-out HTTP polls leave their requests accumulating in the background
- where: internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)
- scenario: Poll a streaming endpoint that keeps sending bytes often enough to satisfy the request's idle timeout but takes much longer than ten seconds to finish. The semaphore wait expires, the generated poll completes, and the next interval can start another request while the old URLSession task still holds its connection, completion state and buffered response. Repeated polls stack requests until the session's limits or resource timeout intervene.
- evidence: read
- severity: medium
- size: function
- cause: deadline expires without canceling the data task
- confidence: sure

## HTTP watch success ignores errors during response transfer
- where: internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)
- scenario: A watched endpoint sends 200 headers, then drops the connection before finishing the declared response body. When URLSession completes with those headers and a transfer error, the watch uses the headers alone and sets ok true. A health rule based on the watched result can show healthy even though the request failed.
- evidence: read
- severity: medium
- size: line
- cause: URLSession completion error discarded
- confidence: likely

## A NUL in a run argument silently changes the argument passed to the command
- where: internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)
- scenario: A run watch uses a YAML double-quoted argument such as "alpha\0beta", or a menu run action interpolates a watch's JSON string containing an escaped NUL. The Swift string reaches strdup, which passes only alpha to the spawned process. A literal unsupported argument should be rejected at build time and a runtime argument should fail visibly, because POSIX argv cannot represent embedded NUL.
- evidence: read
- severity: low
- fix: internal/spec/validate.go
- size: function
- cause: embedded NUL silently truncated at the C boundary
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 9 findings, files read: 3 -->
