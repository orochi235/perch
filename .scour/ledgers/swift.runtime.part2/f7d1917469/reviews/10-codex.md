## A command hole can turn the intended executable into an environment assignment
- where: internal/backend/swiftappkit/runtime/Runtime.swift:474 (Watcher.run)
- scenario: An each row uses run: ["{{it.tool}}", "echo", "hello"] and receives tool "./bin/report=weekly", the name of a relative executable. The parser treats the first slot as the command, but the runtime treats the rendered slot as an environment assignment and runs echo instead. The command slot must stay the command after interpolation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: recomputing the command slot from interpolated argv
- confidence: sure

## Quitting closes the pipes of actions that are supposed to finish
- where: internal/backend/swiftappkit/runtime/Runtime.swift:488 (Watcher.run)
- scenario: Start a long run action that prints progress, such as a script that sleeps, echoes progress and then completes its work. Quit before its next write. The app exits and closes the only read ends of the child's stdout and stderr pipes. The next write can terminate the command with SIGPIPE before it completes, even though the schema says an action's command is left to finish. The spawn attributes also restore SIGPIPE to its default in the child.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: action output depends on pipe readers owned by the app
- confidence: sure

## Shutdown forgets a watch family as soon as its leader exits
- where: internal/backend/swiftappkit/runtime/Runtime.swift:605 (Watcher.run)
- scenario: A watch script backgrounds a helper that inherits stdout in the same process group, then exits. Quit during the one-second pipe-drain grace period. The helper is still part of the active watch and would take SIGTERM, but the leader has already been reaped and its group removed from ending. The helper gets no shutdown signal. The same early removal occurs during timeout cleanup when the leader exits before its descendants.
- evidence: read
- severity: low
- fix:
- size: function
- cause: shutdown registration follows leader lifetime instead of active watch lifetime
- confidence: sure

## A watch's timeout clock starts after the child can already run
- where: internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)
- scenario: A short-timeout watch starts while the Mac is busy. The child runs and exits while the poll thread is descheduled after posix_spawn and before it records started. Even if the child's lifetime exceeded the configured timeout, its recorded exit precedes started, so its exit status is reported normally instead of returning code -1 with the timeout note. The budget needs to include time since the child was launched.
- evidence: read
- severity: low
- fix:
- size: function
- cause: deadline measured from pipe setup instead of spawn
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 4 findings, files read: 1 -->
