## A rejected publish can undo a concurrent successful publish
- where: internal/site/install.go:50 (install)
- scenario: Two site builds target the same output. The directory is empty at their initial checks, then the user adds notes while previews compile. A exchanges its site with the notes directory and decides to restore it. B exchanges its site with A's site and returns success. A then exchanges the notes back over B's site, accepts B's marker at the staging path, and returns its original refusal. Cleanup deletes B's site even though B reported a successful publish. Publication and rollback for the same output need to be coordinated.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: rollback exchanges the current output without owning it
- confidence: sure

## Publishing can target a different directory from the output the build checked
- where: internal/site/build.go:50 (publish)
- scenario: With /tmp/work/current linked to /tmp/releases/v2 and /tmp/releases/site empty, pass /tmp/work/current/../site as -o. The initial directory read follows the link and accepts the empty directory. Publishing strips current/.. lexically and writes /tmp/work/site, potentially replacing an unrelated built site there. The CLI still reports the requested path, where the new site cannot be found.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: lexical normalization after filesystem validation
- confidence: sure

## Fence extraction changes YAML block scalars on the last line
- where: internal/site/fences.go:112 (fenceText)
- scenario: A run watch named w has a preview state whose last entry is w.out written as a literal block scalar using | and a single indented line containing ready. The fence body represents the six-character string "ready\n", but extraction drops the newline before parsing it. The preview receives "ready", so a menu item guarded by w.out.size() == 6 stays hidden for the very state the author wrote to show it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: stripping a semantic line break before YAML parsing
- confidence: sure

## Rebuilding into the current directory stages the site inside its own destination
- where: internal/site/build.go:54 (publish)
- scenario: From inside an existing generated site, invoke the site builder with -C pointing at the checkout and -o .. when working from a page subdirectory, or -o . from the output root. The destination passes the marker check, but filepath.Dir returns . for either argument. The staged tree is a descendant of the directory it must replace, so the install cannot move or exchange the directories. The staging directory should be a sibling of the destination.
- evidence: read
- severity: low
- fix:
- size: function
- cause: taking a lexical parent of a dot path
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 4 findings, files read: 3 -->
