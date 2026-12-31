## An environment value starting with a combining mark crashes the app
- where: internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)
- scenario: A `run:` watch sets `LABEL=́test`, with U+0301 immediately after the equals sign, then names `/usr/bin/printenv`. The Go parser and Swift's byte-based `setsVariable` accept the assignment, but Swift's Character-based split treats the equals sign and accent as one character and returns one part. Reading `halves[1]` traps instead of passing the value to the command. A menu action can also reach this with a template hole after the equals sign.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: byte detection paired with grapheme splitting
- confidence: sure

## A command that exits during post-deadline output draining can report success
- where: internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)
- scenario: A run watch with a short timeout calls a CLI that is still streaming a command result when the timeout expires, then exits zero while the app drains its pipes. After poll returns, the app can do two bounded but sizable drains before checking time, and it reaps the child first. Setting `exitedAt` then skips the timeout branch, so the watch can report `.ok == true` instead of a timeout with code -1.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: deadline check follows pipe draining and reaping
- confidence: sure

## HTTP watches buffer an entire response without a byte limit
- where: internal/backend/swiftappkit/runtime/Runtime.swift:700 (Watcher.http)
- scenario: An HTTP watch hits a local service endpoint returning a large export or log. The completion-handler data task accumulates the full response before the runtime sees any bytes, then creates a string from it. A fast server can deliver enough data to exhaust the app's memory within the ten-second deadline, taking down the menu instead of failing the watch.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: whole-body buffering with only a time limit
- confidence: sure

## A failed LaunchAgent lookup can overwrite a newer successful answer
- where: internal/backend/swiftappkit/runtime/Runtime.swift:746 (Watcher.launchAgent)
- scenario: Two watches in one spec refer to the same LaunchAgent label, and the generated controller polls both concurrently. After the service stops, one lookup fails and reads the cached running job. The other gets the definitive not-loaded answer and stores it before the first lookup resumes and writes its cached copy back. Subsequent failed lookups then keep reporting the job loaded and running despite the newer definitive answer.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: failed lookups write cached values back
- confidence: sure

## A descendant that changes process group during timeout cleanup can survive
- where: internal/backend/swiftappkit/runtime/Runtime.swift:559 (Watcher.run)
- scenario: A watched supervisor has a worker in its original process group. As part of handling SIGTERM the worker starts a separate process group for cleanup and gets stuck, while the supervisor waits for it. The runtime filtered the worker out of its individual signal list before sending SIGTERM. Escalation kills the supervisor's group and the initially separate descendants, leaving the worker alive even though its parent was present throughout the grace period.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: process group membership sampled only before SIGTERM
- confidence: sure

## A shebangless command can fail when its relative path starts with a dash
- where: internal/backend/swiftappkit/runtime/Runtime.swift:504 (Watcher.run)
- scenario: A run action names an executable text script without a shebang at `-tools/status` relative to the app's working directory. The parser accepts that command and the runtime tries its path directly. On ENOEXEC the fallback passes `-tools/status` as the first argument to `sh`, which reads it as options instead of running the script as it would for `./-tools/status`.
- evidence: read
- severity: low
- fix:
- size: line
- cause: shell fallback passes a dash-prefixed path in option position
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 6 findings, files read: 1 -->
