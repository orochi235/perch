## An asynchronous quit action can leave termination waiting on the main queue
- where: internal/backend/swiftappkit/runtime/Actions.swift:257 (Quit.should)
- scenario: A documented Swift menu action calls DispatchQueue.main.async to schedule NSApp.terminate, and the user selects a quit-confirmation button that runs a command or stops a LaunchAgent. AppKit waits in its termination run loop while the original main-queue block is still on the stack. Act.run and Act.agent deliver completion on that same queue, so the completion never reaches the run-loop handoff that replies to AppKit. The app should receive the result and finish or cancel termination.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: only the final reply bypasses the blocked main queue
- confidence: likely

## An action failure alert can open behind the active app
- where: internal/backend/swiftappkit/runtime/Actions.swift:185 (Act.modal)
- scenario: A user opens the status menu from another app and chooses a missing command. After the menu closes, the command fails and the background accessory app calls runModal without activating itself. The error can sit behind the foreground app and the post-action refresh waits for dismissal. The quit prompt explicitly activates for this same status-item modal case.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: failure modal omits activation
- confidence: likely

## Restart treats a launchd query failure as proof the job was released
- where: internal/backend/swiftappkit/runtime/Actions.swift:140 (restart)
- scenario: launchd refuses bootout while the job remains loaded, then launchctl print fails because it cannot query the domain. Any nonzero print status other than -1 triggers bootstrap. The user gets a bootstrap error in place of the stop failure and perch may attempt to temporarily enable a disabled job during a restart that never stopped it. The restart should advance only on an answer that establishes absence.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: nonzero exit conflates absence with failed lookup
- confidence: sure

## A poll can publish a LaunchAgent's temporary login setting during Start
- where: internal/backend/swiftappkit/runtime/Actions.swift:155 (bootstrap)
- scenario: With a one-second interval, Start on a disabled job temporarily enables it while launchctl bootstraps it. A scheduled poll can read enabled during that window and publish a checked Start at Login item although the operation is preserving the off setting. If the user clicks the apparently checked item before the follow-up refresh, the queued action disables the job again instead of turning login on. The watcher should expose the preserved setting throughout the operation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: polling observes the intermediate state of a multi-command operation
- confidence: sure

## POST can report success after a redirect turns it into a GET
- where: internal/backend/swiftappkit/runtime/Actions.swift:73 (post)
- scenario: A post action points to an endpoint that redirects to its canonical URL with 301 or 302, and the destination returns a normal 200 page to GET. URLSession follows the redirect with GET and drops the JSON body, then perch treats the final 200 as success. The action should deliver the JSON by POST or report that it could not.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: automatic redirect method rewriting
- confidence: sure

## A valid command beginning with a dash is parsed as an env option
- where: internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)
- scenario: A watch or action uses the documented PATH lookup to run a local helper named -status. The YAML accepts it as the first argv element, but /usr/bin/env parses it as its own flags and never runs the helper. A command containing an equals sign likewise enters env's assignment parsing. argv[0] should be resolved and invoked as a command name.
- evidence: read
- severity: low
- fix:
- size: function
- cause: env interprets argv before executing it
- confidence: sure

## An oversized timed-out watch puts the timeout notice before truncation notices
- where: internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.run)
- scenario: A log-producing command crosses the documented 4 MiB stream cap and is then stopped at its timeout. The schema promises that .err ends with the timeout notice, but the output-cap notices are appended after it, so a menu that displays the last error line reports only truncation.
- evidence: read
- severity: low
- fix:
- size: line
- cause: diagnostic lines appended in reverse priority
- confidence: sure

## A successful HTTP watch can discard an entire declared non-UTF-8 response
- where: internal/backend/swiftappkit/runtime/Runtime.swift:494 (Watcher.http)
- scenario: A text status endpoint returns HTTP 200 with Content-Type text/plain; charset=iso-8859-1 and a body such as Café encoded accordingly. The watch reports .ok true and .out empty because it attempts UTF-8 exclusively. A menu that displays the endpoint response should receive the decoded text.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: response character encoding ignored
- confidence: sure

## Untyped JSON indexing can return the value of a different key spelling
- where: internal/backend/swiftappkit/runtime/Runtime.swift:93 (JSONValue.subscript)
- scenario: A JSON watch prints an object keyed by a decomposed accented name, such as cafe followed by a combining acute accent. The widget reads the key using `raw.data['café']` with a precomposed é. Swift String dictionary equality treats the two key spellings as identical, so the lookup returns the decomposed key's value when the supplied key is absent. The representation also merges entries if a JSON object contains both spellings.
- evidence: read
- severity: low
- fix:
- size: design
- cause: native dictionary key equality normalizes Unicode
- confidence: sure

## A PID-only preview depicts a stopped job with a live PID
- where: internal/backend/swiftappkit/runtime/Preview.swift:38 (LaunchAgentOutcome.init)
- scenario: A docs state supplies worker: {pid: 4821}, a sample accepted by the Go preview parser. The initializer retains the positive PID but defaults running and loaded to false. The schema defines PID as zero while a job is stopped, so a preview can show 4821 beside a stopped status or offer Start for that same process. A positive PID should infer the missing flags, or the state should be rejected.
- evidence: read
- severity: low
- fix: internal/preview/preview.go
- size: function
- cause: derived flags default independently of supplied pid
- confidence: sure

## Files read
internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 10 findings, files read: 3 -->
