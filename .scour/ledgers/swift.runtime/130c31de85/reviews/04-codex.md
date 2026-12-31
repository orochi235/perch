## A timed-out launchd state change can be followed by a conflicting change
- where: internal/backend/swiftappkit/runtime/Actions.swift:157 (Act.bootstrap)
- scenario: Start a disabled agent while launchd is slow to answer. If enable or bootstrap reaches its client timeout, the code immediately sends disable. Killing the launchctl client does not cancel work already submitted to launchd, so the earlier request can still land after the attempted restoration or the app can report failure even though the agent starts.
- evidence: read
- severity: low
- fix:
- size: design
- cause: client timeout treated as completion of the server operation
- confidence: likely

## Restart treats a failed lookup as proof the job is gone
- where: internal/backend/swiftappkit/runtime/Actions.swift:140 (Act.restart)
- scenario: Restart an installed job while bootout is still releasing the label and the subsequent launchctl print exits nonzero for a diagnostic failure. Every nonzero exit except -1 causes an immediate bootstrap. The original job can still hold the label, so Restart hits the same bootstrap race its retry loop is meant to avoid.
- evidence: read
- severity: low
- fix:
- size: function
- cause: absence conflated with command failure
- confidence: sure

## Action failure dialogs can open behind the frontmost app
- where: internal/backend/swiftappkit/runtime/Actions.swift:185 (Act.modal)
- scenario: Click a command that fails from the status item while another app is active. The runtime enters runModal without activating the accessory app, so the alert can sit behind the active app and the action completion and repoll wait for it. Quit.ask explicitly activates for the same situation.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: missing activation before modal
- confidence: likely

## An HTTP preview cannot show a failed response with a 2xx status
- where: internal/backend/swiftappkit/runtime/Preview.swift:54 (HTTPOutcome.init(sample:))
- scenario: A health endpoint sends HTTP 200 headers and disconnects before finishing its body. Watcher.http can publish status 200 with ok false because URLSession delivered an error. A docs state meant to illustrate that failure can set the status to 200, but the preview always marks it healthy. Omitting the watch changes the status to zero, so it also cannot reproduce a menu that branches on both fields.
- evidence: read
- severity: low
- fix: internal/preview/preview.go
- size: design
- cause: preview derives transport success solely from status
- confidence: sure

## An argv command containing an equals sign is consumed by env
- where: internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)
- scenario: Set a run watch to the single argv element /Users/me/tools/build=local, an executable file. CheckArgv accepts the path and the emitter passes it intact, but env reads it as an environment assignment. With no command left it prints the environment and exits successfully, so the watch reports success with unrelated output. The same dispatch also treats a bare executable name starting with a dash as an env option.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: wrapper parses command name before PATH lookup
- confidence: sure

## Untyped JSON field lookup confuses distinct Unicode keys
- where: internal/backend/swiftappkit/runtime/Runtime.swift:93 (JSONValue.subscript(key:))
- scenario: A JSON watch returns an object with the key written as e followed by U+0301. A CEL index or has() using precomposed U+00E9 finds that field even though its key is absent as a sequence of code points. Swift String dictionary equality treats the spellings as equivalent. This also prevents an object containing both spellings from exposing both values separately.
- evidence: read
- severity: low
- fix:
- size: design
- cause: canonical-equivalence dictionary keys
- confidence: sure

## A timed-out watch can leave a subprocess running in a new session
- where: internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.run)
- scenario: A Python watch starts a long-running subprocess with subprocess.Popen(..., start_new_session=True) and waits for it. At timeout the runtime signals only the watched command's process group. The subprocess has its own group, survives both signals, and keeps running after the watch reports it was stopped. Subsequent polls can start more copies.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: process group does not contain descendants that start a new session
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 7 findings, files read: 3 -->
