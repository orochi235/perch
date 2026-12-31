## The copied YAML can lose a block scalar's trailing newline
- where: internal/site/fences.go:48 (shown)
- scenario: A menubar.yaml example ends with a literal block scalar using the keep indicator, such as a final menu item's `text: |+` with a content line. The site validates and previews the fence with its ending intact, then removes the final newline from the displayed source. Copying that source through the end of the code block produces a different scalar when perch parses it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: displayed YAML is trimmed after validation
- confidence: sure

## A PNG-named pipe can hang a site build
- where: internal/site/build.go:476 (writeAssets)
- scenario: A docs author leaves a named pipe such as `docs/recipes/icons/new.png` in the artwork directory while building a site whose examples have no state previews. `files.WithExt` lists the pipe, and without a preview nothing calls `project.CheckIcons`. Publishing opens the pipe with `os.ReadFile` and waits for a writer instead of reporting that the artwork is not a regular file. A Markdown image pointing to a pipe reaches the separate unchecked read at line 455 even with previews enabled.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: unconditional artwork copying bypasses the preview-only validation
- confidence: sure

## Case-colliding artwork silently overwrites a file when no preview is rendered
- where: internal/site/build.go:480 (writeAssets)
- scenario: A case-sensitive checkout has two PNGs named `Logo.png` and `logo.png` in the artwork directory, and a docs-only build with no state previews publishes to a case-insensitive Mac volume. The second write overwrites the first and any page that shows the first gets the other image. The site should refuse the collision, as it already does when a preview triggers the artwork checks.
- evidence: read
- severity: low
- fix: internal/project/project.go
- size: function
- cause: output filename collision checks run only for state previews
- confidence: sure

## An output path through a regular file can publish somewhere else
- where: internal/site/build.go:77 (resolveOutput)
- scenario: With a regular file named `README.md` in the current directory, run `go run ./cmd/site -o README.md/../_site`. Resolving the parent accepts the file, then collapses its next `..` using `filepath.Join`. Perch can replace the sibling `_site` even though the OS would reject the requested path because `README.md` is not a directory.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: parent traversal assumes each existing component is a directory
- confidence: sure

## Documentation and CLI help can be built from different checkouts
- where: internal/site/build.go:40 (Build)
- scenario: A developer passes `-C releases/current/..` where `releases/current` points at `../previews/today`, with checkouts in both `releases` and `previews`. Documentation and artwork paths composed with `filepath.Join` are read from `releases`, but the help generator passes the original path as the Go subprocess's working directory and builds perch from `previews`. One site can document the first checkout and quote flags from the second.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the project root is used both as a filesystem path and as a lexically cleaned join base
- confidence: sure

## Restoring a displaced file can delete a file created during publication
- where: internal/site/install.go:107 (swap)
- scenario: On a volume without exchange support, the output is absent at preflight and another process creates a regular file there before installation. The fallback moves that file aside. If a second writer recreates the file before the next rename, moving the staged directory into its place fails. Restoring the first file with plain rename then overwrites the second file and returns an error with the second file lost. The rollback should preserve both files and report the one it could not restore.
- evidence: read
- severity: low
- fix:
- size: design
- cause: fallback rollback renames over an occupied destination
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 6 findings, files read: 3 -->
