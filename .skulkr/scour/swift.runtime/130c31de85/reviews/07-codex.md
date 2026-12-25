## An asynchronous quit action can strand termination on the main dispatch queue
- where: internal/backend/swiftappkit/runtime/Actions.swift:257 (Quit.should)
- scenario: A Swift menu hook schedules NSApp.terminate(nil) on DispatchQueue.main, and the user chooses the documented Quit Both button with agent: svc.stop. AppKit waits in its termination run loop while the main-queue block that called terminate is still active. Act.agent queues its completion on that same serial queue, so Quit.should never reaches the run-loop callback intended to reply to AppKit. The run and post completions use the same dispatch path.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: asynchronous action results reach the termination run loop through the blocked queue
- confidence: likely

## Restart treats an inconclusive launchctl lookup as proof the label is free
- where: internal/backend/swiftappkit/runtime/Actions.swift:140 (Act.restart)
- scenario: After bootout, launchctl print exits nonzero because the GUI domain cannot be queried, rather than reporting that the service is absent. Restart immediately tries to bootstrap, even when the label has not been released, and can replace the actual bootout error with the bootstrap error. Only a confirmed missing label should advance the restart.
- evidence: read
- severity: low
- fix:
- size: function
- cause: all non-timeout lookup errors are treated as absence
- confidence: sure

## POST validates the template but accepts a resolved URL outside HTTP and HTTPS
- where: internal/backend/swiftappkit/runtime/Actions.swift:74 (Act.post)
- scenario: A list of services supplies the full URL through post: {url: "{{it.endpoint}}", body: {action: restart}}. The parser explicitly defers validation for this template. If a service supplies a relative URL or a file URL, URL(string:) can accept it, and Act.post starts a task that fails later instead of reporting that the resolved target violates the required HTTP(S) URL format.
- evidence: read
- severity: low
- fix:
- size: line
- cause: URL construction is used as the scheme and host check
- confidence: sure

## The command wrapper interprets executable paths containing an equals sign
- where: internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)
- scenario: A run watch points at an executable installed as /Users/me/tools/build=local/check. The parser accepts that path as argv[0], but env reads it as a name=value operand and never runs the executable. With no more arguments it can exit successfully and print the environment, so the watch reports .ok even though the specified check never ran.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: env operand grammar changes the supplied argv
- confidence: sure

## An HTTP watch can consume unbounded memory buffering a response
- where: internal/backend/swiftappkit/runtime/Runtime.swift:489 (Watcher.http)
- scenario: A watch URL points at an export endpoint which returns a large report or continuously streams events. The completion-handler data task accumulates the full body before calling the handler, and a fast local endpoint can exhaust app memory before the ten-second deadline. The status item disappears instead of the watch failing within a bounded memory budget.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: full-body response buffering with only a time limit
- confidence: likely

## A poll can show and remember the temporary login setting used during Start
- where: internal/backend/swiftappkit/runtime/Runtime.swift:319 (Launchd.lookUpDisabled)
- scenario: A disabled agent is started while the poll timer runs. Act.bootstrap temporarily enables the job, and a poll during a slow bootstrap can read and cache that temporary value. The menu then shows Start at Login checked even though Start is supposed to preserve the original setting. If the lookup on the completion poll fails, Launchd.disabled keeps using the temporary answer even after Act.bootstrap has successfully restored the disabled setting.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: independent polling observes and caches an intermediate launchd state
- confidence: sure

## Dynamically decoded spellings compare equal while literal string predicates distinguish them
- where: internal/backend/swiftappkit/runtime/Runtime.swift:152 (JSONValue.==)
- scenario: An unshaped JSON watch returns two spellings of café, one with a precomposed é and one with e followed by a combining accent. A condition comparing the two untyped fields with == returns true through Swift canonical equivalence. A condition testing whether one contains the other returns false through the literal predicate. CEL equality distinguishes the sequences of code points, as the runtime already does for contains and startsWith.
- evidence: read
- severity: low
- fix: internal/celswift/coerce.go
- size: design
- cause: Swift canonical string equality is mixed with CEL literal string predicates
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 7 findings, files read: 3 -->
