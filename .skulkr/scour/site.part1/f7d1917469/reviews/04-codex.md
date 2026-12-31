## Preview fences drop a newline that can change YAML string values
- where: internal/site/fences.go:112 (fenceText)
- scenario: End a run-watch state fence with the literal block scalar `out: |` containing one line `ready`, and guard a menu item with `watchname.out.size() == 6`. The YAML inside the fence has a line break after `ready`, but fenceText removes it before ParseState decodes the sample. The guard sees a five-character value and the item disappears. The preview should use the six-character value encoded by the fenced YAML. The same truncation applies to a spec ending with a block scalar.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: display trimming applied to parser input
- confidence: sure

## A refused publish can put a hand-written directory over another build's successful output
- where: internal/site/install.go:50 (install)
- scenario: Two site builds start while the output is absent. A developer creates the output directory and adds notes during compilation. Build A swaps its site into place and detects the unmarked notes in its work directory. Before A rolls back, build B swaps its site over A's site, sees A's marker on the displaced directory, and returns success. A then swaps the notes back over B's successful output. The final check accepts B's marker and publish deletes B's site with A's staging directory. A refused publish should leave the other build's successful output available and preserve the notes.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: rollback does not verify ownership of the live output
- confidence: sure

## A help fence can run the command and write a file
- where: internal/site/build.go:241 (Site.help)
- scenario: A docs author writes a help fence with the info string `help schema -o`, expecting usage or an error for the incomplete flag. Site.help invokes `perch schema -o -h`. Go's flag parser consumes `-h` as the value of `-o`, so runSchema writes or overwrites a file named `-h` in the site command's working directory. The child exits successfully and the page gets an empty help block. A usage fence should reject the extra argument or return usage without running the command.
- evidence: read
- severity: medium
- fix: internal/site/fences.go
- size: function
- cause: help fence accepts arguments before the help flag
- confidence: sure

## Publishing interprets an output path differently from the initial check
- where: internal/site/build.go:50 (Site.publish)
- scenario: Run the site command with `-o shortcut/../_site` from a checkout where `shortcut` links to `../release/current` and both possible output directories are absent. The initial ReadDir checks `../release/_site` through the symlink, while publish cleans the path to `_site` and creates it in the checkout. The command reports success using the supplied path, which still does not name the result. The check and publish should refer to the same destination under filesystem path resolution.
- evidence: read
- severity: low
- fix: cmd/site/main.go
- size: function
- cause: lexical cleaning discards symlink traversal
- confidence: sure

## A directory named like the build marker authorizes deleting a hand-written site
- where: internal/site/build.go:92 (checkHolds)
- scenario: A hand-written output directory contains `index.html` and a subdirectory named `.perch-site`, for example from restoring a generated site into a folder named after its marker. Pass its parent as `-o`. The early check and displaced-directory check both accept any entry with the marker name, so a successful publish deletes the hand-written site. An entry that cannot be the marker file written by Site.write should fail the replacement check.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: marker check ignores entry type
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 5 findings, files read: 3 -->
