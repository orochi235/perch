## An icon path that names a FIFO can hang the build
- where: internal/files/files.go:32 (WithExt)
- scenario: A project has a named pipe called `menubar/Icons/logo.png`, or `logo.png` links to a named pipe. WithExt lists it as artwork. If the spec uses `{asset: logo}`, CheckIcons calls checkPNG, whose os.ReadFile waits for a writer. An unreferenced pipe also reaches a blocking os.Open in checkReadable. A build should report that the icon path is incompatible with a PNG file.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the extension scan admits nonregular files
- confidence: sure

## A missing templates directory masks a link outside the project
- where: internal/files/outside.go:14 (Outside)
- scenario: A site's project has `menubar` linked to a shared directory outside the project. A recipe using the shipped `service` template passes the site's buildable check while the shared directory has no `templates/` child. Lstat returns ENOENT, and checkAbsent accepts the existing parent without checking where it leads. Creating an empty `templates/` directory in that same shared directory makes the recipe fail with an outside-project error. The template source should refuse the external link in both states so an unrelated change in the shared directory cannot flip the result.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the missing-path shortcut skips containment of the existing ancestor
- confidence: sure

## Files read

internal/files/exchange_darwin.go
internal/files/exchange_other.go
internal/files/files.go
internal/files/lock_darwin.go
internal/files/lock_other.go
internal/files/outside.go

<!-- done: 2 findings, files read: 6 -->
