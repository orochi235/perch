## A relative file path with a colon is opened as a URL scheme
- where: internal/backend/swiftappkit/runtime/Actions.swift:28 (Act.open)
- scenario: An item uses `open: "notes:2026.txt"` for a local file with that name. The string has a syntactically valid URL scheme, so the runtime asks Launch Services for a handler for `notes:` instead of opening the file.
- evidence: read
- severity: low
- fix: internal/spec/validate.go, docs/schema.md
- size: design
- cause: ambiguous path and URL representation
- confidence: sure

## Restart treats a failed launchctl invocation as proof the job is gone
- where: internal/backend/swiftappkit/runtime/Actions.swift:134 (Act.restart)
- scenario: Bootout fails and `launchctl print` also exits with a permission or domain error. Any nonzero print exit other than the timeout sentinel triggers bootstrap, even though release of the label has not been established. The resulting alert can report bootstrap failure and discard the original bootout error.
- evidence: read
- severity: low
- fix:
- size: function
- cause: absence inferred from every non-timeout failure
- confidence: sure

## A PID supplied by a preview state produces a job without a process
- where: internal/backend/swiftappkit/runtime/Preview.swift:39 (LaunchAgentOutcome.init(sample:label:plist:))
- scenario: A documentation state supplies `worker: {pid: 4821}`. The state parser accepts the PID, but the preview marks the job unloaded and nonrunning. A menu can therefore display that PID alongside Start or a stopped status, even though the schema says a nonrunning job has PID zero.
- evidence: read
- severity: low
- fix: internal/preview/preview.go
- size: function
- cause: independent defaults for dependent sample fields
- confidence: sure

## An untyped infinity string makes a tint preview fail to emit any frames
- where: internal/backend/swiftappkit/runtime/Preview.swift:84 (encoded(_: Face))
- scenario: A JSON watch returns a string `"inf"` for a field used directly as a tint opacity. Number lowering reads it through `JSONValue.asDouble`, and Swift parses the string as infinity. The live tint's color accessor clamps positive infinity to full opacity, while the preview puts the raw value in its frame. JSONSerialization rejects it and the preview exits.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: preview serializes opacity before normalization
- confidence: sure

## An equals sign in the executable path changes what the watch runs
- where: internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)
- scenario: A valid watch `run: [/Users/me/tools=local/check]` names an executable under a directory containing an equals sign. The spec accepts it and the runtime passes it to env, which treats the first token as an environment assignment. The watch can report success without executing the requested check. Run actions share the same path.
- evidence: read
- severity: low
- fix:
- size: function
- cause: env interprets the command token before executing it
- confidence: sure

## A command can finish after its timeout and still report success
- where: internal/backend/swiftappkit/runtime/Runtime.swift:401 (Watcher.run)
- scenario: A run watch sets `timeout: 5ms` and runs a command that remains silent for 30ms before exiting successfully. The pipe poll can wait 50ms regardless of the remaining deadline. If it wakes on the child's exit and waitpid reaps the child, the subsequent timeout check skips it and the watch returns success instead of timing out.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: fixed blocking interval and exit check before deadline handling
- confidence: sure

## Polling during Start can cache a temporary login setting as permanent
- where: internal/backend/swiftappkit/runtime/Runtime.swift:308 (Launchd.lookUpDisabled)
- scenario: A timer poll reads print-disabled during the temporary enable in Start for a disabled job. It caches the job as enabled. Start restores the disabled bit, but if the completion-triggered poll's lookup fails, the fallback still says the job starts at login. The toggle then presents the wrong checkmark and offers to disable an already disabled job.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: polling caches intermediate state during a multi-command action
- confidence: sure

## Files read
internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 7 findings, files read: 3 -->
