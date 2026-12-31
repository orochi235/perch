## Rolling back a refused publish can undo another successful publish
- where: internal/site/install.go:50 (install)
- scenario: Start two builds while the output is empty, then save notes there while both render. Build A exchanges its new site for the notes. Before A can undo that exchange, B exchanges its own site for A's site, recognizes A's marker, and succeeds. A then exchanges the notes back over B's site and treats B's site as disposable because it has a marker. B reports success but the output contains the notes and B's site has been removed.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: exchange and rollback have no shared publication lock
- confidence: sure

## A symlink to a hand-written site passes the final replacement check
- where: internal/site/install.go:62 (checkDisplaced)
- scenario: Begin building to an empty output and replace it with a symlink to a nonempty hand-written site while previews compile. The final check accepts the symlink unconditionally, whereas the initial check would reject that target. Publication succeeds and removes the symlink, so the hand-written site is no longer served at the requested output.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: preflight follows the symlink and the final check ignores it
- confidence: sure

## Publication can use a different output directory from preflight
- where: internal/site/build.go:50 (publish)
- scenario: With `releases/current` symlinked to `/srv/previews/today`, build with `-o releases/current/../_site` where `/srv/previews/_site` is empty and `releases/_site` is an earlier perch build. The preflight reads the empty directory, then lexical cleaning sends publication to `releases/_site` and replaces that earlier build. The requested directory stays empty.
- evidence: read
- severity: medium
- fix: cmd/site/main.go
- size: function
- cause: the output path is cleaned only for publication
- confidence: sure

## Fence extraction drops data from a final YAML block scalar
- where: internal/site/fences.go:112 (fenceText)
- scenario: End a state fence with `out: |` and an indented line `ready`, then put the closing fence on the next line. The YAML in the fence represents `ready\n`, but stripping the final line break before ParseState makes it `ready`. A preview using `watch.out == "ready\n"` with a CEL string escape selects the wrong menu state.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: display trimming also changes parser input
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 4 findings, files read: 3 -->
