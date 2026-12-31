## An environment value starting with a combining mark crashes the app
- where: internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)
- scenario: Use a watch with `run: ["LABEL=\u0301", /usr/bin/env]`, or a menu action whose environment-value hole produces a leading combining mark. The parser and the runtime's assignment detector find the ASCII equals sign, but Swift's Character-based split sees the equals sign and mark as one grapheme. The split returns one part and reading `halves[1]` traps. The command should receive the literal value.
- evidence: read
- severity: high
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: assignment detection and splitting use different text boundaries
- confidence: sure

## An environment PATH entry starting with a combining mark is lost
- where: internal/backend/swiftappkit/runtime/Runtime.swift:603 (Watcher.files)
- scenario: Set `PATH=/usr/bin:\u0301tools` in a run watch and put the command only in the relative directory named by the second entry. The colon combines with the mark into one Swift Character, so the runtime searches one nonexistent directory and returns 127. PATH's ASCII colon should separate the two entries.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: PATH splitting uses grapheme boundaries
- confidence: sure

## A command reaped after its deadline can be reported as successful
- where: internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)
- scenario: Configure a run watch with a short timeout and a command that exits successfully just after it. When the rounded-up poll wait or normal scheduling delay takes the watcher past the deadline and the child exits before `waitpid`, the loop sets `exitedAt` first and bypasses timeout handling. The watch can decode and publish that command's output as a success instead of reporting code -1 and the timeout.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: completion takes priority after the deadline
- confidence: sure

## Timeout cleanup misses children of descendants that left the process group
- where: internal/backend/swiftappkit/runtime/Runtime.swift:559 (Watcher.run)
- scenario: A watch runs a supervisor that waits on a helper in another process group. The helper catches TERM and starts a cleanup subprocess in its own group while waiting for that subprocess. A timeout records the helper before sending TERM. The later SIGKILL reaches the recorded helper and the original group, leaving the cleanup subprocess running, although its parent was still discoverable when the runtime escalated.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: descendant list is captured only before TERM
- confidence: sure

## A no-shebang script under a dash-prefixed relative directory is passed as shell options
- where: internal/backend/swiftappkit/runtime/Runtime.swift:504 (Watcher.run)
- scenario: An executable text script `-tools/status` has no shebang and the watch runs `["PATH=-tools:/usr/bin", status]`. The runtime finds the file, gets ENOEXEC, and passes `-tools/status` as the first argument to /bin/sh. The shell interprets the leading dash as options and fails to run the script. The same script works with an absolute PATH entry, and the runtime tests explicitly support the no-shebang fallback.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: line
- cause: script operand is passed without an option terminator or safe path prefix
- confidence: sure

## Concurrent watches can replace a fresh LaunchAgent result with an old cached result
- where: internal/backend/swiftappkit/runtime/Runtime.swift:744 (Watcher.launchAgent)
- scenario: Declare two launchagent watches for one label, which the emitter polls concurrently. The last poll saw the job loaded. One lookup now fails and reads the cached loaded state just before the other confirms the job has stopped and writes the new state. The failed lookup then writes the loaded state back. If the next poll gets no answer, the app again offers Stop for the stopped job despite having already confirmed that the label was released.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: fallback reads are written back as fresh answers
- confidence: sure

## A large HTTP response can exhaust the menu bar app's memory
- where: internal/backend/swiftappkit/runtime/Runtime.swift:699 (Watcher.http)
- scenario: Point an HTTP watch at an endpoint serving an export, download, or other large response. The completion-handler data task buffers the entire response in memory and then the watch decodes the whole body to a String. A fast local or network response can consume the app's available memory within the ten-second timeout. The watch should fail safely or bound what it retains so the menu stays available.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: HTTP watch buffers responses without a byte limit
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Runtime.swift

<!-- done: 7 findings, files read: 1 -->
