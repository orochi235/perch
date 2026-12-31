## An action that keeps writing after Quit can die on a broken pipe
- where: internal/backend/swiftappkit/runtime/Runtime.swift:489 (Watcher.run)
- scenario: Start a long-running menu action that writes progress to stdout, then quit before it finishes. The action stays alive initially because it is not tracked for shutdown, but app exit closes the only pipe readers. Its next write can terminate it with SIGPIPE or return EPIPE, so it can fail before completing despite the schema's promise that an action's command is left to finish.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: action output readers die with the app
- confidence: sure

## Time spent running before the parent finishes setting up capture does not count toward the timeout
- where: internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)
- scenario: A watch with a 100ms timeout launches a command that takes 150ms. If the parent is descheduled just after the spawn for most of that time, the command can finish before `started` is even recorded. The exit-time check can report success because it compares against the later capture setup time. The timeout is specified as how long the command may run.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: timeout clock starts after the child can run
- confidence: sure

## An orphan still in the watched process group can hide a live descendant from cleanup
- where: internal/backend/swiftappkit/runtime/Runtime.swift:781 (Watcher.Family.look)
- scenario: A watched wrapper waits for work started by a short-lived launcher. The launcher exits, leaving its worker in the watched process group. The worker starts a helper in a separate process group in the same session and is still the helper's parent when the watch times out. The scan starts from the wrapper alone, so it misses the reparented worker and cannot discover the helper. Group signals stop the wrapper and worker, but the helper survives. It never took a session of its own, and its parent was alive when cleanup began. The same gap affects Quit.
- evidence: read
- severity: low
- fix:
- size: design
- cause: descendant discovery starts from the original leader alone
- confidence: sure

## An oversized HTTP response can lose its status while cancellation is still completing
- where: internal/backend/swiftappkit/runtime/Runtime.swift:873 (Watcher.http)
- scenario: A slow HTTP 200 response crosses the 4 MiB cap just before the watch's overall deadline. The data callback has already received the response and canceled the task, but the completion delegate has yet to run when the deadline releases the waiter. The watch returns status 0 from its untouched outcome. The schema explicitly requires an oversized body to return the status the server answered with, alongside false and an empty body.
- evidence: read
- severity: low
- fix:
- size: function
- cause: oversized result published only on asynchronous completion
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 4 findings, files read: 1 -->
