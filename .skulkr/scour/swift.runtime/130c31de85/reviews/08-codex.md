## A restart can bootstrap before launchd releases its label
- where: internal/backend/swiftappkit/runtime/Actions.swift:140 (restart)
- scenario: Choose Restart on a running agent. If the first `launchctl print` is killed by a signal during a busy restart, Watcher.run returns that signal as a positive code. Restart treats the result as proof the label is gone and bootstraps immediately, which can fail while the job is still stopping. It should retry an inconclusive lookup within the release deadline.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: every non-timeout print failure stands in for an absent label
- confidence: sure

## A POST action can succeed without sending its JSON to the destination
- where: internal/backend/swiftappkit/runtime/Actions.swift:83 (post)
- scenario: A documented `post:` action targets an endpoint that returns a 301 or 302 to its canonical URL, such as an endpoint with a trailing slash. The shared URL session follows the redirect as GET, discards the JSON body, and reports success if the destination returns 200. The action should send the configured JSON by POST or report that the redirect prevented it.
- evidence: read
- severity: medium
- size: function
- cause: default redirect handling rewrites POST to GET
- confidence: sure

## The command name is interpreted as an env operand before it is executed
- where: internal/backend/swiftappkit/runtime/Runtime.swift:373 (run)
- scenario: An author writes `run: [report=local, --summary]` for an executable named `report=local` on PATH. The spec accepts the nonempty command, but the runtime passes it to env, which treats it as an environment assignment rather than an executable and handles the following argument as part of its own invocation. The configured command and its arguments should be executed directly.
- evidence: read
- severity: low
- size: function
- cause: wrapper parses command names as environment assignments and options
- confidence: sure

## Quit can wait forever for an asynchronous confirmation action
- where: internal/backend/swiftappkit/runtime/Actions.swift:257 (should)
- scenario: A documented Swift hook schedules `NSApp.terminate(nil)` on the main dispatch queue and the user chooses a quit button that runs a command. AppKit waits in its nested termination run loop after .terminateLater. The command exits, but Act.run enqueues its completion on the same main queue whose current block is still inside terminate. The run-loop reply is never scheduled. Deliver the asynchronous completion on a source that can run in the termination loop.
- evidence: read
- severity: medium
- size: function
- cause: only the final reply bypasses the blocked main queue
- confidence: likely

## An over-deadline command can be reported as a successful watch
- where: internal/backend/swiftappkit/runtime/Runtime.swift:414 (run)
- scenario: Set a run watch to `run: [sleep, "0.03"]` with `timeout: 10ms`. The first poll can block for 50 ms and wake when sleep exits after about 30 ms. The loop reaps it before checking the deadline, which bypasses timeout handling and reports code 0. The command should be stopped at its deadline and reported as timed out.
- evidence: read
- severity: medium
- size: function
- cause: fixed poll interval and reaping before the timeout check
- confidence: sure

## A scheduled HTTP poll can return a cached snapshot during its freshness window
- where: internal/backend/swiftappkit/runtime/Runtime.swift:486 (http)
- scenario: Poll a health or job endpoint every five seconds when it serves status with `Cache-Control: max-age=60`. After the backing service changes, the shared session can keep returning the cached response, even in the immediate poll after a run action. A watch should refresh its snapshot when perch asks it to poll.
- evidence: read
- severity: medium
- size: line
- cause: HTTP watch uses the shared session's default protocol cache policy
- confidence: sure

## Starting a disabled agent can briefly display it as enabled at login
- where: internal/backend/swiftappkit/runtime/Actions.swift:158 (bootstrap)
- scenario: Start a disabled agent with a short app interval. A poll can read `print-disabled` between the temporary enable and the final disable. The watch publishes enabled=true, which can check the shipped Start at Login row even though the user's setting is still off. If the user clicks the row in that interval, the queued verb is disable, so the click cannot turn their original off setting on. The watch should see the stable policy across the start sequence.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: watches observe the intermediate launchd setting outside the action queue
- confidence: sure

## Previewing a LaunchAgent with a PID alone shows it as stopped
- where: internal/backend/swiftappkit/runtime/Preview.swift:40 (LaunchAgentOutcome.init(sample:label:plist:))
- scenario: A docs state fence gives `worker: {pid: 4821}`. ParseState accepts the PID and the preview keeps it, but defaults both running and loaded to false. The shipped service template therefore previews a stopped service with Start controls. A real watch's documented PID is zero when stopped. A PID-only sample should imply a loaded, running service, or the preview should reject an incomplete sample that would produce contradictory fields.
- evidence: read
- severity: low
- size: function
- cause: default flags ignore an explicitly supplied positive PID
- confidence: sure

## Untyped string equality and substring tests disagree for accented text
- where: internal/backend/swiftappkit/runtime/Runtime.swift:151 (JSONValue.==)
- scenario: A JSON watch reports a label with decomposed `e` plus combining acute from a macOS filename. Compare it to a precomposed `é` label from another untyped field. Swift String equality makes the labels equal, but `string(raw.data.label).contains(string(raw.data.other))` uses the literal code-point matcher and returns false even when the whole strings were declared equal. The CEL operations should use consistent code-point semantics for both expressions.
- evidence: read
- severity: low
- fix: internal/celswift/coerce.go, internal/celswift/calls.go
- size: design
- cause: Swift canonical equivalence is mixed with literal matching
- confidence: sure

## An HTTP watch reports success with empty output for a declared legacy text encoding
- where: internal/backend/swiftappkit/runtime/Runtime.swift:494 (http)
- scenario: Watch a legacy status endpoint returning 200 with `Content-Type: text/plain; charset=iso-8859-1` and the Latin-1 body “café”. An item showing `{{server.out}}` is blank while `server.ok` is true. The body should decode according to its declared charset.
- evidence: read
- severity: low
- size: function
- cause: response charset is ignored and UTF-8 decoding failure becomes an empty string
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 10 findings, files read: 3 -->
