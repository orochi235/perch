## A named pipe in Icons makes builds wait for a writer
- where: internal/files/files.go:32 (WithExt)
- scenario: A project has an abandoned named pipe at menubar/Icons/preview.png, or a preview.png symlink to a pipe left by a local preview script. WithExt includes it because its target is not a directory. Project.Load then checks every listed icon, even unused ones, and blocks opening the pipe instead of failing the build with a file-type error. Naming it as an asset likewise blocks in the PNG reader.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: directory-only file type check
- confidence: sure

## Files read

internal/files/exchange_darwin.go
internal/files/exchange_other.go
internal/files/files.go
internal/files/lock_darwin.go
internal/files/lock_other.go
internal/files/outside.go

<!-- done: 1 findings, files read: 6 -->
