## Unquoted carriage returns split shell-style arguments
- where: cmd/perch/argv.go:42 (splitArgv)
- scenario: Pass `--from` a command string with a literal carriage return inside an unquoted argument, such as one constructed by a script forwarding a test value. The parser turns it into two arguments. A carriage return inside a shell word is literal, so the command should receive one argument containing the carriage return.
- evidence: read
- severity: low
- fix:
- size: line
- cause: carriage return included in the shell delimiter set
- confidence: sure

## A concurrently created invalid schema can be accepted by init
- where: cmd/perch/init.go:101 (runInit)
- scenario: While init is staging its schema, create a directory at `menubar.schema.json` in the editor or from another setup command. The exclusive write returns an existence error, which init treats as a usable schema, and it writes a starter pointing at the directory. If the directory had appeared before the first check, init would have rejected it without installing the starter.
- evidence: read
- severity: low
- fix:
- size: line
- cause: existing path assumed to be another init's schema
- confidence: sure

## Distinct starter names can silently acquire the same install identity
- where: cmd/perch/init.go:45 (defaultID)
- scenario: Initialize projects named `Build Status` and `Build-Status` with the defaults, then install both. Both get `dev.build-status.menubar`. The second install replaces the first LaunchAgent and removes the first app as a rename even though the two projects have different names and bundle paths.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: lossy name normalization reused as install identity
- confidence: sure

## A delayed build can overwrite Swift emitted from a newer spec
- where: cmd/perch/main.go:219 (emit)
- scenario: Start a build with a spec that takes time to load or lower. Edit it, then start a second build that finishes lowering sooner. The second build can take the lock, publish Swift from the edit, and return successfully. The first build can then take the lock and replace that Swift with output from the pre-edit spec. The documented turn-taking should cover the input snapshot as well as publication.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: project read and emission happen before locking
- confidence: sure

## Reinstall can lose the only record of the previous bundle path
- where: cmd/perch/main.go:362 (runInstall)
- scenario: Rename an installed app in the YAML while its existing LaunchAgent plist is temporarily unreadable, for example after changing its file mode to 000. Directory permissions can still let perch replace that plist. Install discards the read error and publishes a new plist pointing at the renamed app. The old app is left behind without a diagnostic, and a later uninstall can no longer find it via the plist.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: recorded bundle lookup error discarded before replacing the record
- confidence: sure

## Uninstall can delete a regular file at a stale bundle path
- where: cmd/perch/main.go:471 (runUninstall)
- scenario: Move the installed app aside, leaving its LaunchAgent plist, and put a regular file at the old bundle path, such as a text marker with the app's name. `CheckOwner` reaches `ENOTDIR`, which it reports as unidentified. Uninstall then treats the file as a partial app and deletes it. The documented exception for a bundle missing its Info.plist does not apply to a regular file.
- evidence: read
- severity: high
- fix:
- size: line
- cause: stale plist path overrides an unidentified ownership result
- confidence: sure

## Refreshing an editor schema can destroy the previous copy on write failure
- where: cmd/perch/main.go:625 (runSchema)
- scenario: Refresh an existing `menubar.schema.json` using `perch schema -o menubar.schema.json` on a volume that runs out of room during the write. The direct write truncates the existing file first. The command fails and leaves an empty or partial schema, where the editor could have kept using the previous valid copy.
- evidence: read
- severity: low
- fix:
- size: function
- cause: schema output truncates the destination before the write succeeds
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go

<!-- done: 7 findings, files read: 4 -->
