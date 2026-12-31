## A failed spec check prevents recovery of the previous generated tree
- where: internal/project/project.go:218 (Project.Lock)
- scenario: On a volume that supports locking but uses the two-rename fallback, kill a build after it moves Generated to next.last. Then introduce a YAML or CEL error and run perch build. The command returns during Load or Emit, before Lock can call recoverKilled, so Generated stays missing even though its previous contents are recoverable. The next build should restore the previous tree even when the edited spec cannot build.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/project/project.go
- size: design
- cause: recovery runs after spec validation and emission
- confidence: sure

## SwiftSources passes named pipes to the compiler
- where: internal/project/project.go:388 (Project.SwiftSources)
- scenario: Create a named pipe at menubar/Sources/Helpers.swift or link that filename to one, then use perch run or perch install. WithExt skips directories but includes the pipe, and SwiftSources passes its path to swiftc, which can wait for a writer when opening the source. The command should report that Helpers.swift is not a regular file before invoking the compiler.
- evidence: read
- severity: low
- fix: internal/files/files.go
- size: function
- cause: source enumeration accepts non-regular files
- confidence: likely

## Ctrl-C can still let a waiting build replace Generated
- where: internal/project/project.go:211 (Project.Lock)
- scenario: A second perch build waits for the first to finish compiling. If Ctrl-C cancels the second build just as the first releases the lock and the retry tick is ready, files.Lock can select the tick and acquire the lock even with cancellation pending. Project.Lock treats acquisition as permission to proceed, and emit replaces Generated before checking the stop. The canceled waiter should leave the first build's output in place.
- evidence: read
- severity: low
- fix: internal/files/lock_darwin.go, cmd/perch/main.go
- size: line
- cause: cancellation is unchecked on the successful lock path
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 3 findings, files read: 1 -->
