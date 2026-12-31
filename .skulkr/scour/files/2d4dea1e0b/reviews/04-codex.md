## A named pipe in Icons can hang perch build
- where: internal/files/files.go:32 (WithExt)
- scenario: A project has an unused named pipe called `menubar/Icons/preview.png`, for example a local image pipeline endpoint. WithExt includes it because it is neither a directory nor a suffix mismatch. Project.Load then calls CheckIcons, whose readability check opens the pipe and waits indefinitely if no writer is connected. The build should reject the entry as unsuitable for bundling.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: extension filtering admits special files into the bundle input list
- confidence: sure

## Files read

internal/files/exchange_darwin.go
internal/files/exchange_other.go
internal/files/files.go
internal/files/lock_darwin.go
internal/files/lock_other.go
internal/files/outside.go

<!-- done: 1 findings, files read: 6 -->
