## Published YAML can change the value of its last block scalar
- where: internal/site/fences.go:48 (shown)
- scenario: End a menubar example with a menu `text: |` scalar containing one line. The source passed to the spec parser includes the final newline, so YAML clips the scalar to one trailing newline. The displayed example strips that newline. Copy the code as displayed into a file without adding a newline and the same scalar loses its trailing newline. The example should preserve the value it validated and previewed.
- evidence: read
- severity: low
- fix:
- size: line
- cause: display trims a significant YAML line break
- confidence: sure

## Artwork copying can hang on a named pipe when there are no previews
- where: internal/site/build.go:476 (writeAssets)
- scenario: A docs section has just been edited to remove its final preview, and the artwork folder contains a named pipe ending in `.png`. WithExt lists the pipe, but render only calls CheckIcons for a spec with states. Publication then blocks in ReadFile waiting for a writer. The build should return the non-file error it would have returned while the preview was present.
- evidence: read
- severity: low
- fix:
- size: function
- cause: artwork validation is conditional while copying is unconditional
- confidence: sure

## A help fence with its command omitted silently publishes an empty listing
- where: internal/site/fences.go:98 (takeFences)
- scenario: In docs/guide/commands.md, remove `build` from the opening `help build` fence while editing the command reference. The fence is now classified as ordinary code, so the build succeeds and the Build section shows an empty listing. The help syntax should report the missing command at the fence, just as it reports an invalid command.
- evidence: read
- severity: low
- fix:
- size: line
- cause: empty help argument bypasses validation
- confidence: sure

## Output resolution accepts a regular file as a directory before dot-dot
- where: internal/site/build.go:77 (resolveOutput)
- scenario: Run the docs build from the checkout with `-o README.md/../_site`. The OS cannot walk through README.md as a directory. Resolve first accepts README.md as an existing file, then filepath.Join removes it at the next component. The build can replace the separate root-level _site even though the supplied output path is invalid.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: path walk drops dot-dot without checking the preceding component's type
- confidence: sure

## A symlink before dot-dot in the source path can mix two checkouts
- where: internal/site/build.go:40 (Build)
- scenario: Pass `-C /work/current/..` where current points to `/releases/v2`, with perch checkouts at both /work and /releases. Load and the asset and template lookups join paths lexically and read /work. The help binary's go build uses the original root as cmd.Dir, which the OS resolves to /releases. The site can publish prose and previews from one checkout with CLI usage from the other. All inputs should come from the checkout the supplied path names.
- evidence: read
- severity: low
- fix:
- size: function
- cause: source directory is passed through both lexical and filesystem path resolution
- confidence: sure

## Interrupting the help build leaves its temporary directory behind
- where: internal/site/build.go:296 (perch)
- scenario: Run the documented site's build command and press Ctrl-C while it is running go build to collect CLI help, for example on a cold Go cache. The site CLI has no signal handler. Default SIGINT termination bypasses Build's deferred clean, so the perch-site-* directory remains in the system temporary directory. Repeated interruptions accumulate directories, sometimes with the completed binary.
- evidence: read
- severity: low
- fix: cmd/site/main.go
- size: design
- cause: help build cleanup depends on normal return from the process
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 6 findings, files read: 3 -->
