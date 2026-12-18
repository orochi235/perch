## Project paths containing brackets can omit all Swift sources
- where: internal/project/project.go:113 (SwiftSources)
- scenario: Run `perch run -C './Status [Dev]'` against a valid project. Emission writes to the literal directory, but source collection interprets `[Dev]` as a character class. It reports no Swift sources if there are no matching sibling directories, even though it just emitted the sources.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: literal directory passed as part of a glob pattern
- confidence: sure

## Build accepts undecodable artwork for a static icon
- where: internal/project/project.go:84 (checkIcons)
- scenario: Set `app.icon: {asset: logo}` and leave an empty `menubar/Icons/logo.png`, for example after a failed export. Build accepts the file because it exists, bundling copies its bytes, and the runtime image loader returns nil. Build should report the invalid artwork before emitting an app with no icon.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: existence check accepts unusable image files
- confidence: sure

## A symlink at menubar redirects generated-file replacement outside the project
- where: internal/project/project.go:95 (WriteGenerated)
- scenario: Point `menubar` at a second checkout's menubar directory to share its hand-written sources. Building the first checkout deletes and replaces the second checkout's Generated directory through the symlink, violating the documented write boundary.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: destructive write follows a symlink in the output directory's parent
- confidence: sure

## A failed rebuild can leave only part of the generated Swift tree
- where: internal/project/project.go:95 (WriteGenerated)
- scenario: Rebuild a working checkout on a volume that fills while writing the new Swift files. The old output has already been deleted when a write returns an error, so the previous build is lost and the checkout can no longer compile from its generated sources. The last complete output should survive a failed replacement.
- evidence: read
- severity: low
- fix:
- size: function
- cause: previous output removed before new output is staged
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
