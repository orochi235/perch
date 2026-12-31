## Interrupted builds leave generated Swift outside Generated
- where: internal/project/project.go:190 (WriteGenerated)
- scenario: Cancel a build with Ctrl-C after its staging directory is made, or kill it just after the swap. The build command has no signal handler at this point, so the deferred removal never runs. The temporary directory holds a partial new build or the entire previous one, and subsequent builds leave it in menubar indefinitely.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: staging cleanup depends entirely on process unwinding
- confidence: sure

## A cleanup failure reports a failed build after replacing Generated
- where: internal/project/project.go:195 (WriteGenerated)
- scenario: Rebuild a checkout whose existing Generated directory was made read-only and still holds Swift files. With a writable menubar directory, the swap can publish the new tree, but removing the previous tree requires write permission inside it. WriteGenerated returns the cleanup error and perch run or install stops before compilation, even though Generated has already changed. The failure should distinguish a published build with leftover files from a failed publication.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: publication and post-publication cleanup share one error outcome
- confidence: sure

## Two valid icon names can collapse to one file in the installed app
- where: internal/project/project.go:92 (CheckIcons)
- scenario: Keep logo.png and Logo.png as different valid images in a checkout on a case-sensitive Mac volume, and reference both names in app and status icons. CheckIcons approves both exact paths. A usual install to a case-insensitive home volume writes both to the same Resources entry, silently losing one image. Installation should preserve both or reject the collision.
- evidence: read
- severity: low
- fix: internal/install/bundle.go
- size: function
- cause: icon validation uses source-volume identity while copying can overwrite destination aliases
- confidence: sure

## Interrupted fallback publication can leave the project with no Generated directory
- where: internal/project/project.go:235 (publishInTwo)
- scenario: Rebuild a project on a volume without directory exchange support and interrupt the command after it renames Generated to next.last but before it moves next into place. The previous generated Swift survives under the private staging directory, but Generated is missing, and no later invocation recovers the saved tree. Until a successful regeneration, the checkout cannot compile from its generated Swift.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: two-step publication has no interruption recovery
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
