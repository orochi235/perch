## A cleanup failure aborts the command after the new Swift has been published
- where: internal/project/project.go:193 (WriteGenerated)
- scenario: Build in a project whose previous nonempty Generated directory was made read-only, for example by restoring a read-only build artifact. On APFS the exchange can move that directory using the writable parent directories, but RemoveAll cannot unlink its old Swift files. WriteGenerated returns a failure even though Generated now contains the new Swift, and run or install stops before compiling it. The command should continue with the published tree and report where the old files were left.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: post-publication cleanup error treated as a failed publication
- confidence: sure

## An icon path pointing to a named pipe can hang the build before validation
- where: internal/project/project.go:128 (checkReadable)
- scenario: A project has an unreferenced logo.png link to a named pipe left by a local asset-generation workflow, with no writer running. WithExt lists it because the target is not a directory. The readability check blocks opening it, so even a spec using only SF Symbols hangs. A literal reference reaches the same blocking open via checkPNG. Build should return an error naming the path that cannot be bundled as a regular file.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: blocking open before checking the target file type
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 2 findings, files read: 1 -->
