## A rollback can undo a concurrent build that already reported success
- where: internal/site/install.go:50 (install)
- scenario: A build starts with an absent output, then someone creates that directory and adds notes while previews compile. A exchanges its site with the new directory and refuses the displaced notes. Before A rolls back, B sees A's marked site, exchanges its own site into place, and reports success. A then exchanges the notes back into place, recognizes B's displaced site as disposable, and publish deletes it with the work directory. B's successful build disappears and a server on the output serves the notes directory.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: rollback exchanges the current output without establishing ownership
- confidence: sure

## Any entry named .perch-site authorizes deleting the directory
- where: internal/site/build.go:92 (checkHolds)
- scenario: A hand-maintained output directory contains unrelated files and a subdirectory named .perch-site. Lstat succeeds on that subdirectory, so the builder treats the directory as its own old output, swaps it away, and deletes it. Only a real build marker should authorize replacing a nonempty directory.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: marker existence substitutes for marker validation
- confidence: sure

## A help fence error omits the fence's source line
- where: internal/site/build.go:133 (render)
- scenario: Mistype one of the seven help fences in docs/guide/commands.md. The build reports the source filename and failed command without the fence's line, even though takeFences recorded the position and spec and state errors use their own positions.
- evidence: read
- severity: low
- fix:
- size: line
- cause: help error wraps the page path instead of the block location
- confidence: sure

## Output paths containing a symlink followed by .. can replace a different site
- where: internal/site/build.go:50 (publish)
- scenario: From a checkout, run the site command with -o staging/current/../_site, where staging/current links to releases/v1 and both releases/_site and staging/_site are existing builds. The directory open in the initial check follows the link, but publish lexically removes current/.. and replaces staging/_site. The site at the requested filesystem path remains stale even though the command reports success.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: filesystem traversal and lexical cleaning disagree on the destination
- confidence: sure

## A state fence missing its name produces an unlabeled preview tab
- where: internal/site/fences.go:89 (takeFences)
- scenario: Put a bare state fence with valid sample YAML after one named state under the same example, omitting the second state name by mistake. splitInfo supplies an empty name, ParseState accepts it, and figure.HTML renders a button with no text or accessible name. The documented state fence takes a name, so the build should flag the missing name at the fence.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: function
- cause: attached state fence names are never validated
- confidence: sure

## Preview artwork can overwrite a different image used in a page
- where: internal/site/build.go:432 (writeAssets)
- scenario: A guide embeds an existing repo image at icons/logo.png, and a recipe ships its own preview artwork at docs/recipes/icons/logo.png. publishImage queues the former at its repository-relative path, then writeAssets copies the latter to the same output path. Both image URLs pass the link check, but the guide shows the recipe artwork in place of its own image.
- evidence: read
- severity: low
- fix: internal/site/render.go, internal/site/figure/figure.go
- size: design
- cause: page images and preview artwork share an output namespace
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 6 findings, files read: 3 -->
