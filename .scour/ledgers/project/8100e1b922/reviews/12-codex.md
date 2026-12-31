## Build can hang while checking a named pipe in the artwork directory
- where: internal/project/project.go:86 (CheckIcons)
- scenario: A developer uses a FIFO named menubar/Icons/preview.png to stream output from an image tool. With the producer stopped, even a spec that uses only SF Symbols hangs in perch build. files.WithExt includes the FIFO, and os.Open waits for a writer. Referencing the FIFO directly also hangs in checkPNG's os.ReadFile. The check should reject artwork entries that cannot be copied as ordinary files.
- evidence: read
- severity: low
- fix:
- size: function
- cause: blocking open without a file type check
- confidence: sure

## Concurrent fallback publication can fail and strand an old build
- where: internal/project/project.go:235 (publishInTwo)
- scenario: On a volume without directory exchange or advisory locks, two perch builds publish to an existing Generated directory. The first renames it aside. The second sees the destination missing and publishes its nonempty directory. The first then fails both to publish and to restore the previous directory, leaving it under .perch-build-*/next.last. The two builds should take turns through the whole replacement, as documented.
- evidence: read
- severity: low
- fix:
- size: design
- cause: unsynchronized two-step publication
- confidence: sure

## Interrupting a build during fallback publication strands the previous generated sources
- where: internal/project/project.go:235 (publishInTwo)
- scenario: On a volume where directory exchange is unsupported, interrupt perch build after it renames an existing Generated directory to .perch-build-*/next.last and before the next rename. Generated is missing and a direct Swift build loses its generated inputs. Even a subsequent successful perch build leaves the previous output stranded in the hidden staging directory. The last complete output should remain usable or be recoverable by the next build.
- evidence: read
- severity: low
- fix:
- size: design
- cause: two-step publication has no recovery after process exit
- confidence: sure

## Failure to remove the displaced directory aborts the build after publishing new Swift
- where: internal/project/project.go:195 (WriteGenerated)
- scenario: A developer makes an existing nonempty Generated directory read-only while leaving menubar writable. The exchange can publish the new directory because its parent is writable. Cleanup then fails to unlink files from the displaced read-only directory. WriteGenerated returns that failure to emit, so perch run or install stops before compiling even though Generated already contains the new sources. The cleanup error should be reported as a leftover from successful publication, as bundle installation handles its own cleanup failure.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: post-publication cleanup shares the build failure result
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
