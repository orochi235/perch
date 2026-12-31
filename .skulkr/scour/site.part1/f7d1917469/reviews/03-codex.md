## A failed publisher can replace a concurrent successful build with the directory it rejected
- where: internal/site/install.go:50 (install)
- scenario: Build A swaps out a directory containing notes created during rendering and rejects it. Before A rolls back, build B sees A's marked build, publishes its own site, and succeeds. A's rollback then swaps the notes back into the live path and moves B's site into A's staging directory. The marker check accepts B's site and cleanup deletes it, so B's successful build disappears.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: unconditional rollback after another publisher can take ownership of the output
- confidence: sure

## Output preflight and publication can resolve to different directories
- where: internal/site/build.go:50 (publish)
- scenario: With an output argument like `link/../_site` where `link` points into another directory, preflight checks the path through the symlink. Publication lexically cleans it to `_site` and replaces that local directory if it is a previous build, while the requested destination is untouched. The CLI prints the original path and serves that path with `-serve`.
- evidence: read
- severity: medium
- fix: cmd/site/main.go
- size: function
- cause: path normalization after preflight and only on the publishing path
- confidence: sure

## A fallback swap can return failure after the new site has already gone live
- where: internal/site/install.go:87 (swap)
- scenario: On a volume without exchange support, the rename from `out` to `new.old` and the rename from `new` to `out` both succeed. If the volume then becomes read-only, the final rename inside the staging directory fails. The command reports failure and leaves the new site live, even though the extra failed move was only to put the displaced directory at the name the caller expects. The displaced directory can be checked at `new.old` without that move.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: design
- cause: a fallible staging rename after the publication commit point
- confidence: sure

## Fence extraction changes YAML literal values at the end of a block
- where: internal/site/fences.go:112 (fenceText)
- scenario: A state fence ends with a run watch's `out: |` containing one line, `ready`. The fence body represents `ready\n`, but the site strips the final newline before parsing YAML and the Swift preview receives `ready`. A menu row guarded by `w.out.size() == 6` is hidden despite the sample satisfying it. A final literal scalar in a menubar.yaml fence is altered by the same extraction.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: removing a semantic line break before YAML parsing
- confidence: sure

## Help fence failures omit the location of the bad fence
- where: internal/site/build.go:133 (render)
- scenario: A docs author mistypes a command in a help fence on the Commands page. The build reports only the page source and the failed invocation, even though the block already carries its source line and the same rendering loop reports it for YAML errors.
- evidence: read
- severity: low
- fix: none outside internal/site/build.go
- size: line
- cause: error wrapper uses the page instead of the block location
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 5 findings, files read: 3 -->
