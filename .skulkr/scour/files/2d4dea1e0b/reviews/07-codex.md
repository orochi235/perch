## Rebuilds fail on macOS volumes without atomic exchange
- where: internal/files/exchange_darwin.go:13 (Exchange)
- scenario: Build a project on a macOS-mounted volume that supports ordinary renames but returns ENOTSUP for RENAME_SWAP. With Generated already present, project.publish receives a LinkError wrapping the raw errno and returns it. The same error stops site.swap when replacing an existing built site. Both callers expect errors.ErrUnsupported to trigger their rename fallback.
- evidence: read
- severity: medium
- fix: internal/files/exchange_darwin.go
- size: function
- cause: unsupported swap errno is left unclassified
- confidence: sure

## Builds fail when a volume refuses flock with an unsupported-operation error
- where: internal/files/lock_darwin.go:18 (Lock)
- scenario: Build on a mounted macOS volume that returns EOPNOTSUPP for flock on the menubar directory. Lock returns that raw errno because it only translates ENOLCK. Project.Lock therefore aborts a build that is supposed to proceed without a lock on a volume that lacks locking support.
- evidence: read
- severity: medium
- fix: internal/files/lock_darwin.go
- size: line
- cause: incomplete classification of unsupported locking errors
- confidence: sure

## A named pipe in the icon directory hangs a build
- where: internal/files/files.go:32 (WithExt)
- scenario: A project has a named pipe called preview.png in menubar/Icons, with no writer attached. WithExt includes the pipe because it is not a directory. Even when the spec never references preview, CheckIcons calls checkReadable on it, and the blocking os.Open waits for a writer. The build should report that the entry cannot be used as an icon file.
- evidence: read
- severity: low
- fix: internal/files/files.go
- size: function
- cause: file selection accepts special files
- confidence: sure

## Files read

internal/files/exchange_darwin.go
internal/files/exchange_other.go
internal/files/files.go
internal/files/lock_darwin.go
internal/files/lock_other.go
internal/files/outside.go

<!-- done: 3 findings, files read: 6 -->
