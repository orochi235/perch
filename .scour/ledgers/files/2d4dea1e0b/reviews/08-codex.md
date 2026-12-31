## A named pipe in the icon directory can hang a build
- where: internal/files/files.go:32 (WithExt)
- scenario: A project has a `menubar/Icons/logo.png` entry linked to a named pipe with no writer. WithExt includes the pipe because it is not a directory. Project.CheckIcons then blocks opening it before the build can emit Swift, even if no icon references that name because the documented bundling path checks every .png. The build should report that the entry is not a regular file.
- evidence: read
- severity: low
- fix:
- size: function
- cause: extension discovery excludes directories but accepts special files
- confidence: sure

## Files read

internal/files/exchange_darwin.go
internal/files/exchange_other.go
internal/files/files.go
internal/files/lock_darwin.go
internal/files/lock_other.go
internal/files/outside.go

<!-- done: 1 findings, files read: 6 -->
