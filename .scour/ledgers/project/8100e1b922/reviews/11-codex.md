## A named pipe in Icons can hang every build
- where: internal/project/project.go:128 (checkReadable), internal/project/project.go:137 (checkPNG)
- scenario: A developer links menubar/Icons/preview.png to a FIFO used by an asset-preview pipeline, then runs perch build with the producer stopped. The directory scan keeps the link because its target is not a directory. The build blocks opening the pipe even if the spec never references preview. If the spec does reference it, checkPNG also opens it and may wait indefinitely for EOF. Reject non-regular targets before opening them.
- evidence: read
- severity: low
- fix: internal/files/files.go, internal/install/bundle.go
- size: function
- cause: validates by opening paths without checking their file type
- confidence: sure

## Icon validation passes artwork that overwrites another icon during install
- where: internal/project/project.go:86 (CheckIcons)
- scenario: A checkout on a case-sensitive external volume contains distinct healthy.png and Healthy.png images, both referenced by status rules. CheckIcons finds both exact paths and decodes both successfully. Installing to ~/Applications on a case-insensitive volume copies both into one destination entry, overwriting the first. At least one status rule loses its artwork. Validate the collision before publication so install reports the conflicting source names.
- evidence: read
- severity: low
- fix: internal/install/bundle.go
- size: function
- cause: source name checks do not account for destination filename equivalence
- confidence: sure

## A build reports failure after replacing a read-only Generated directory
- where: internal/project/project.go:192 (WriteGenerated)
- scenario: A developer makes the previous Generated directory read-only to prevent hand edits, with menubar still writable. Publication can swap the old directory out and put the new one in place. Removing the old directory's contents then fails because deleting its files requires write permission on that directory. The deferred cleanup turns the successful publication into a build error, so run and install stop before compiling the new output. Report the leftover separately from publication failure.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: post-publication cleanup failure is returned as publication failure
- confidence: sure

## Interrupting the two-rename fallback can strand the last build
- where: internal/project/project.go:233 (publishInTwo)
- scenario: On a project volume without atomic directory exchange, the build is terminated after the old Generated directory is moved to next.last and before its replacement is renamed into place. Generated is missing and the only previous output is in a randomly named staging directory. A later build neither restores nor cleans up that backup. Preserve a recoverable publication state across interruption.
- evidence: read
- severity: low
- fix:
- size: design
- cause: rollback exists only in the process that moved the old directory
- confidence: sure

## An install can bundle a different PNG from the one the build validated
- where: internal/project/project.go:41 (Load), internal/project/project.go:153 (Lock)
- scenario: Start an install while an earlier build holds the project lock. The waiting install already checked its reference to logo.png. Replace that PNG with an empty or truncated export before the earlier build finishes. Once the waiter acquires the lock, copyIcons reads and bundles the replacement without decoding it, and Icon.asset can draw no status image. Validate the bytes that go into the staged bundle so the install fails with the asset path.
- evidence: read
- severity: low
- fix: cmd/perch/main.go, cmd/perch/bundle.go, internal/install/bundle.go
- size: design
- cause: validation and bundling read mutable artwork separately
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 5 findings, files read: 1 -->
