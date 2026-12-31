## Distinct starter apps can get the same LaunchAgent label
- where: cmd/perch/init.go:44 (defaultID)
- scenario: Run `perch init` in directories named `My Widget` and `my-widget`, then install both starters. Both get `dev.my-widget.menubar`. The second install takes over the first project's LaunchAgent and removes its differently named app as a rename. Independently initialized apps with these distinct names should coexist.
- evidence: read
- severity: medium
- fix: cmd/perch/init_test.go
- size: function
- cause: lossy ASCII normalization without disambiguation
- confidence: sure

## Init can leave a staging file after a successful fallback write
- where: cmd/perch/init.go:163 (writeNew)
- scenario: On a volume that returns `errors.ErrUnsupported` from the no-replace rename, if removing the staged file fails but the exclusive destination write succeeds, init reports success and leaves the stage behind. The failure from removing the temporary copy should be reported or the stage cleaned up.
- evidence: read
- severity: low
- fix: cmd/perch/init_test.go
- size: line
- cause: dropped staging cleanup error on the fallback path
- confidence: likely

## Concurrent init can leave a starter pointing to a missing schema
- where: cmd/perch/init.go:167 (writeNew)
- scenario: On a volume that requires the exclusive-create fallback, one init opens `menubar.schema.json` and a second init sees the newly created regular file and keeps it. If the first writer then hits a quota or disk-space error, it removes that schema. The second can successfully write `menubar.yaml` pointing at the now-missing schema. Init should either publish both usable starter files or leave a retry possible.
- evidence: read
- severity: low
- fix: cmd/perch/init_test.go
- size: design
- cause: the fallback exposes a file before its write is committed
- confidence: sure

## A carriage return splits an unquoted argument that shell-style tokenization would keep
- where: cmd/perch/argv.go:42 (splitArgv)
- scenario: Pass a `--from` command line containing a literal carriage return inside an unquoted value, for example an argument containing the bytes `a CR b` for a JSON-reporting script. Shell tokenization and a YAML argv element preserve the carriage return inside the argument. Shape instead runs the script with two arguments, potentially sampling different output.
- evidence: read
- severity: low
- fix: cmd/perch/argv_test.go
- size: line
- cause: carriage return included in the unquoted delimiter set
- confidence: sure

## Renamed install can erase the only record of the old app while silently leaving it installed
- where: cmd/perch/main.go:362 (runInstall)
- scenario: Install `Widget`, make its existing LaunchAgent plist unreadable to the installer while keeping the directory writable, change `app.name` to `Dashboard`, and reinstall. AgentBundle returns a read error, but install proceeds and replaces the plist. It never attempts to remove `Widget.app`, reports success without warning, and a later uninstall finds only `Dashboard.app`. Preserve the record on a read failure or report that cleanup could not be done before losing it.
- evidence: read
- severity: medium
- fix: cmd/perch/main_test.go
- size: function
- cause: discarded error while reading the previous installation
- confidence: sure

## An interrupt after publication can leave launchd pointing at a deleted app
- where: cmd/perch/main.go:377 (runInstall)
- scenario: Reinstall a running app under a new `app.name` and press Ctrl-C after the replacement plist and bundle are published but before Reload starts. The install removes the old bundle and then exits with status 130. Launchd still holds its old job definition, including the executable path just removed. After publication, the install should finish updating launchd before reporting interruption.
- evidence: read
- severity: medium
- fix: cmd/perch/stop_test.go
- size: line
- cause: cancellation boundary between disk publication and launchd reload
- confidence: sure

## Uninstall can delete a regular file that has replaced the installed bundle
- where: cmd/perch/main.go:471 (runUninstall)
- scenario: Move an installed bundle aside, then leave an ordinary file at its old `~/Applications/Widget.app` path. With the original agent plist still present, `CheckOwner` classifies the file as foreign with `ErrUnidentified` because it has no `Contents/Info.plist`. Uninstall overrides that classification and deletes the file. The documented exception permits removing a partial app named by the plist. An ordinary replacement file should stay in place.
- evidence: read
- severity: medium
- fix: internal/install/owner.go,cmd/perch/main_test.go
- size: function
- cause: partial-bundle exception also accepts non-bundles
- confidence: sure

## Refreshing the editor schema can destroy the existing schema on a write failure
- where: cmd/perch/main.go:625 (runSchema)
- scenario: Follow init's refresh instruction, `perch schema -o menubar.schema.json`, on a volume that runs out of space or quota during the write. The old schema is truncated before the write, so the command reports failure after losing the working schema referenced by `menubar.yaml`. The previous schema should stay usable when its replacement cannot be written.
- evidence: read
- severity: low
- fix: cmd/perch/main_test.go
- size: function
- cause: direct truncation before the replacement is ready
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go

<!-- done: 8 findings, files read: 4 -->
