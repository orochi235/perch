## Different starter names can get the same LaunchAgent label
- where: cmd/perch/init.go:45 (defaultID)
- scenario: Initialize projects named `My Widget` and `my-widget` with the default IDs. Their bundle paths are distinct, but both labels become `dev.my-widget.menubar`. Installing the second replaces the first project's LaunchAgent and removes its bundle as an earlier name for the same app. The two projects should get independent identities.
- evidence: read
- severity: medium
- fix: cmd/perch/init_test.go
- size: design
- cause: lossy normalization without disambiguation for ASCII names
- confidence: sure

## Shape loses undecodable bytes in command arguments
- where: cmd/perch/argv.go:21 (splitArgv)
- scenario: Pass `sh -c 'printf %s "$1" | wc -c' sh '<byte E9>'` to `--from`, with the last quoted argument containing one actual ISO-8859-1 byte. The command should print the JSON number 1. Iterating over Go runes and writing them back substitutes the three-byte UTF-8 encoding of U+FFFD, and the command prints 3.
- evidence: read
- severity: low
- fix: cmd/perch/argv_test.go
- size: function
- cause: UTF-8 decoding of byte-oriented argv
- confidence: sure

## A reinstall discards the only record of its old bundle when the LaunchAgent plist is unreadable
- where: cmd/perch/main.go:362 (runInstall)
- scenario: Install an app, rename it in the spec, and make its installed LaunchAgent plist unreadable to your user while leaving the directory writable. `StageAgent` allows a plist whose label cannot be read. `AgentBundle` then returns a read error, but install discards it and publishes the replacement plist. The app under the earlier name is left behind silently, and a later uninstall cannot find it. Install should preserve the record for retry or report that the earlier bundle could not be identified.
- evidence: read
- severity: medium
- fix: cmd/perch/main_test.go
- size: function
- cause: discarded AgentBundle error before replacement
- confidence: sure

## An interrupted renamed install can remove the bundle of the agent still loaded in launchd
- where: cmd/perch/main.go:372 (runInstall)
- scenario: Rename a running widget and press Ctrl-C while the new bundle and plist are being published. Publication finishes, and install removes the earlier bundle before it checks the pending signal. It then exits before `Reload`. The launchd job still points at its old executable, which has been removed, so a later relaunch by that job cannot start. The rename needs to preserve the loaded job's bundle until launchd has released it or complete the reload once publication has committed.
- evidence: read
- severity: medium
- fix: cmd/perch/main_test.go
- size: function
- cause: old bundle removed before the launchd handoff
- confidence: sure

## Shape advertises an output-limit error it does not return for stderr
- where: cmd/perch/main.go:552 (runShape)
- scenario: Sample a command that exits successfully, prints valid JSON to stdout, and emits over 4 MiB of diagnostics to stderr. Help says a command printing over 4 MiB fails, but `sample` only checks the stdout capture's truncation flag and shape exits successfully. The help should identify stdout as the stream whose limit fails sampling if stderr truncation is intended.
- evidence: read
- severity: low
- fix:
- size: line
- cause: help omits the stdout qualifier
- confidence: sure

## Refreshing an editor schema can leave the project with a partial schema
- where: cmd/perch/main.go:625 (runSchema)
- scenario: Run the schema refresh command printed by init on a nearly full volume. `os.WriteFile` truncates the existing schema before writing. A short write returns an error and leaves the YAML header pointing at incomplete JSON, losing the previously usable schema. Publishing a complete replacement would preserve the original on write failure.
- evidence: read
- severity: medium
- fix: cmd/perch/main_test.go
- size: function
- cause: in-place truncation before replacement data is durable
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go

<!-- done: 6 findings, files read: 4 -->
