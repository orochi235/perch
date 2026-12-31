## A run watch can build even though its literal argv contains only assignments
- where: internal/backend/swiftappkit/runtime/Runtime.swift:474 (Watcher.run)
- scenario: Set a watch to `run: ['KEY{{a=b}}']`. Watch strings are literal. The watch validator uses `CheckArgv`, whose `CommandAt` strips the brace segment before checking for an assignment, so the spec builds and `watchCall` emits the original string. The runtime sees the literal equals sign and never starts a command. The build should reject the assignment-only argv using the same classification as the runtime.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go, internal/spec/watch/validate.go
- size: function
- cause: watch argv validated with action interpolation rules
- confidence: sure

## Quitting during the output drain leaves a watch's ordinary child running
- where: internal/backend/swiftappkit/runtime/Runtime.swift:605 (Watcher.run)
- scenario: A run watch uses a shell wrapper that starts a helper in the background and exits, leaving the helper in its process group with stdout open. As soon as the wrapper exits, the watch removes the group from `ending` and spends up to a second draining output. Quit during that second and `stopWithApp` sends the helper no SIGTERM. The still-pending watch should retain shutdown coverage for its same-group child through the drain. The helper has not detached into a session of its own.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: shutdown tracking ends before pipe drain
- confidence: sure

## The run-watch timeout starts after the command can already be running
- where: internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)
- scenario: A watch with a 100 ms timeout starts a probe that takes 150 ms. If the polling thread is descheduled after spawning and resumes 100 ms later, it sets `started` only then. Even an accurate kernel exit timestamp makes the probe look like it ran for 50 ms, so the watch reports success. The deadline should cover the command from launch, as the schema's timeout requires. The same sequencing gives extra time to a command still running when the app resumes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: deadline baseline sampled after spawn and pipe setup
- confidence: sure

## A late launchd poll can replace a newer cached job state
- where: internal/backend/swiftappkit/runtime/Runtime.swift:905 (Watcher.launchAgent)
- scenario: Two valid watch names, for example for two plist locations, can refer to one launchd label. The emitted app polls both concurrently. If the first reads a loaded job just before an external stop and pauses before publishing, the second reads not loaded and clears the cache, then the first writes its older loaded result back. A following lookup with no answer now resurrects the stale loaded state and can offer Stop for an unloaded job. Fallback should retain the newest authoritative observation.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: shared cache published in completion order
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 4 findings, files read: 1 -->
