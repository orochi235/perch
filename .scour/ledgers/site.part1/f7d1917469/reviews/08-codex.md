## Copying a displayed YAML example can change its last block scalar
- where: internal/site/fences.go:48 (shown)
- scenario: End a complete YAML example with an argument written as a literal block scalar, such as a final `run:` list element written `- |` with a line of text. The site parses the example with the terminal newline, then removes it before rendering the code. Copying that code verbatim to menubar.yaml without adding a newline produces an argument without the line break that the checked example contained.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: line
- cause: rendered YAML drops a significant terminal newline
- confidence: sure

## Preview artwork is published from a second, unchecked read
- where: internal/site/build.go:476 (writeAssets)
- scenario: Regenerate a recipe's referenced logo while the build is compiling previews, after CheckIcons has read the valid PNG. If the new file is still being written when writeAssets reads it, the build can publish a truncated PNG and pass link checking because the file exists. The published preview should use the bytes that passed validation.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: design
- cause: validation discards the artwork snapshot
- confidence: sure

## A bare help fence silently renders as a code sample
- where: internal/site/fences.go:100 (takeFences)
- scenario: A docs author leaves a `help` fence without its command. The fence falls through to codeBlock and publishes an empty code box if its body is empty. It should report that the help fence needs a command, as the builder does for an unknown command.
- evidence: read
- severity: low
- fix:
- size: line
- cause: help dispatch skips a missing argument
- confidence: sure

## Canceling publication can strand the served site
- where: internal/site/install.go:103 (swap)
- scenario: Rebuild a served site on a volume that falls back to two renames. Ctrl-C or SIGTERM after the first rename and before the second terminates cmd/site immediately, leaving the output path absent and the last good site under the staging directory. A subsequent successful build does not recover or clean that directory. The two renames and any rollback need to complete before ordinary cancellation takes effect.
- evidence: read
- severity: medium
- fix: cmd/site/main.go
- size: design
- cause: publication moves are interruptible
- confidence: sure

## Publishing images can block indefinitely on a named pipe
- where: internal/site/build.go:455 (writeAssets)
- scenario: A Markdown image points at a local file that is a FIFO, such as a diagram path linked to a pipe left by a local generator. publishImage queues that path, and os.ReadFile waits for a writer that may never arrive. The build should reject the nonregular input, as project.readRegular already does for project artwork.
- evidence: read
- severity: low
- fix: internal/project/project.go
- size: function
- cause: unguarded read of a nonregular input
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go
<!-- done: 5 findings, files read: 3 -->
