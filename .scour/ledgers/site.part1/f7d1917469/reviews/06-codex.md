## A YAML fence loses the final newline required by a block scalar
- where: internal/site/fences.go:112 (fenceText)
- scenario: End a complete example with a menu item's `text: |` and its indented label on the last line before the closing fence. The Markdown source supplies a terminating line break, so the YAML clip chomping mode keeps it in the label. Site validation and previews parse the body after that break has been removed, changing the value and potentially suppressing the second line the real menu would display.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: line
- cause: strips a newline from YAML before parsing
- confidence: sure

## A refused publish can roll back another successful publish
- where: internal/site/install.go:50 (install)
- scenario: Start two builds while the output is absent and put notes in it during rendering. A exchanges its site with the notes and decides to refuse. Before A rolls back, B exchanges its site with A's marked site and passes validation. A then exchanges the notes back, takes B's site into A's work directory, and passes the second check because B's site also has the marker. A's cleanup deletes B's output even though B returned success.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: rollback does not serialize or identify the publication it is undoing
- confidence: sure

## Rebuilding through a symlink silently replaces the link
- where: internal/site/install.go:62 (checkDisplaced)
- scenario: Point `_site` at an existing built site in a shared serving directory and rebuild with `-o _site`. The initial check follows the link and accepts the marked directory. Install moves the link itself into the work directory, accepts it unconditionally, and cleanup removes it. The shared serving directory keeps its old content while the command reports success. The build should refuse a symlink or consistently publish to its target.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: preflight follows a symlink that install replaces as an entry
- confidence: sure

## A malformed help fence can run a command and publish empty help
- where: internal/site/build.go:241 (Site.help)
- scenario: While editing the Commands page, leave a fence labeled `help schema -o`. The builder appends `-h` after the incomplete option, and perch's flag parser takes `-h` as the filename for `-o`. The schema command writes a file named `-h` in the site builder's working directory and exits successfully without usage text. The site build publishes an empty help block. The fence should reject extra words before invoking perch.
- evidence: read
- severity: medium
- fix: internal/site/fences.go
- size: line
- cause: unvalidated help arguments precede the help flag
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 4 findings, files read: 3 -->
