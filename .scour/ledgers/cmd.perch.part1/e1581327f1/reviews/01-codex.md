## Init assigns the same LaunchAgent label to distinct ASCII project names
- where: cmd/perch/init.go:45 (defaultID)
- scenario: Run `perch init` in two repositories named `build_tools` and `build-tools` and install both starters. Both get `dev.build-tools.menubar`, so installing the second replaces the first app's LaunchAgent and removes its earlier bundle. The schema already permits underscores in app IDs, so these ordinary names can have distinct identities.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: lossy normalization of ASCII names
- confidence: sure

## Shape splits an unquoted carriage return that shell-style quoting preserves
- where: cmd/perch/argv.go:41 (splitArgv)
- scenario: A script passes a command string to `--from` with a literal carriage return inside an unquoted data argument. The shell-style tokenizer treats it as a delimiter, so the sampled command receives two arguments and can return a different shape from a run watch receiving the original argument.
- evidence: read
- severity: low
- fix: cmd/perch/argv.go
- size: line
- cause: carriage return included in shell word delimiters
- confidence: sure

## An interrupted reinstall can leave launchd pointing at a deleted bundle
- where: cmd/perch/main.go:377 (runInstall)
- scenario: Install a widget, change its app.name, and press Ctrl-C after publication starts and before loading starts. Publication runs to completion, and the rename cleanup removes the old bundle. The signal check then skips Reload, leaving launchd's loaded definition pointing to the removed executable even though the new bundle and on-disk plist agree.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: cancellation boundary splits publication from launchd reload
- confidence: sure

## Reinstall discards the previous bundle location if its plist cannot be read
- where: cmd/perch/main.go:362 (runInstall)
- scenario: Install a widget, make its LaunchAgent plist unreadable while leaving its directory writable, then change app.name and reinstall. CheckAgent tolerates unreadable label data and publication can replace the file through the writable directory. The ignored AgentBundle error means the command succeeds without removing the old bundle or reporting its location. A later uninstall only knows the new location.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: ignored read error before replacing the only location record
- confidence: sure

## Schema refresh can destroy the previous schema on a failed write
- where: cmd/perch/main.go:625 (runSchema)
- scenario: Run the suggested `perch schema -o menubar.schema.json` refresh on a volume that runs out of space while writing. WriteFile truncates the existing editor schema before the write succeeds, so an error leaves an empty or partial schema in place of the working one.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: in-place truncation before successful write
- confidence: sure

## Init keeps an editor schema the current user cannot read
- where: cmd/perch/init.go:143 (hasSchema)
- scenario: A checkout contains a regular menubar.schema.json with mode 000 or a shared schema link to a regular file whose read permissions have been revoked. Stat succeeds, so init writes the starter and reports that it kept the schema. The editor running as the same user cannot load the completion schema referenced by the starter.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: function
- cause: file type check used as a readability check
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go

<!-- done: 6 findings, files read: 4 -->
