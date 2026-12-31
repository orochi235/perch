## An artwork pipe can hang a site build with no previews
- where: internal/site/build.go:476 (writeAssets)
- scenario: A contributor leaves a named pipe called `logo.png` in `docs/recipes/icons` while developing a docs checkout whose state previews are absent. `files.WithExt` lists the pipe, `render` skips `project.CheckIcons` because it has no preview jobs, and `os.ReadFile` waits for a writer. The site build should reject the nonregular file as it does when a preview is present.
- evidence: read
- severity: low
- fix: internal/project/project.go
- size: function
- cause: artwork copying bypasses regular-file validation
- confidence: sure

## A copied YAML example can lose a newline from a literal value
- where: internal/site/fences.go:48 (shown)
- scenario: A recipe ends its `yaml` fence with a `post.body` string written as a `|` block scalar whose last line is `ready`. The YAML parsed for the preview ends with the newline and produces `ready\n`. The published code strips that newline, so copying the displayed source verbatim and saving it yields `ready` and sends a different JSON value.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: line
- cause: display trimming changes YAML block scalar content
- confidence: sure

## Output resolution walks through a regular file followed by `..`
- where: internal/site/build.go:77 (resolveOutput)
- scenario: A contributor supplies `-o README.md/../_site`. The system rejects the path because `README.md` is a file, but `files.Resolve` resolves the file and joins `..` lexically on the next iteration. The build proceeds to replace the existing `_site` even though the supplied path cannot name it.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: parent traversal skips the directory check
- confidence: sure

## Interrupting a two-rename install can leave the published site missing
- where: internal/site/install.go:103 (swap)
- scenario: A maintainer rebuilds a previously published site on a volume without atomic exchange and presses Ctrl-C after `rename(out, aside)` succeeds but before `rename(built, out)` runs. `cmd/site` uses the default interrupt behavior, so the server's output path stays missing and the previous site is left in the staging directory. The final install should handle the interrupt without leaving the live path missing.
- evidence: read
- severity: low
- fix: cmd/site/main.go, internal/site/build.go
- size: design
- cause: catchable signals can interrupt the two-rename transaction
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 4 findings, files read: 3 -->
