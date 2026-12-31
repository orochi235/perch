## Install and uninstall can discard a folder that perch never installed
- where: internal/install/owner.go:53 (checkOwnerAt)
- scenario: A user has a backup folder named `~/Applications/Worker.app` containing files but no `Contents/Info.plist`, then installs or uninstalls a spec named Worker → the owner check treats the missing plist like an absent destination. Install moves the folder aside and recursively deletes it, and uninstall passes it directly to RemoveAll. An existing directory whose ownership cannot be established should be preserved.
- evidence: read
- severity: high
- fix: internal/install/bundle.go, cmd/perch/main.go
- size: function
- cause: absent bundle and absent bundle metadata share the same result
- confidence: sure

## Concurrent installs can displace a different app even after recognizing its owner
- where: internal/install/bundle.go:174 (publish)
- scenario: Three builds from different directories share an app name. A starts compiling while the destination is absent, B publishes a bundle with a different ID, then A renames B aside for the owner check. C reaches publish while the name is vacant and installs there. A detects B's different ID, but restoring B over C's nonempty bundle fails → B's existing LaunchAgent loses its original bundle path. The ownership refusal should leave B at its installed path.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: owner verification and replacement expose an unlocked vacancy
- confidence: sure

## Plist staging can reject a replaceable file because it cannot change its mode
- where: internal/install/agent.go:51 (StageAgent)
- scenario: A user restores a LaunchAgent plist as root into their own writable, non-sticky LaunchAgents directory, then reinstalls as themselves → chmod on the root-owned file fails even though rename can replace its directory entry. The install should be able to replace the file.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: chmod permission is used as a proxy for rename permission
- confidence: sure

## Plist staging misses a no-delete ACL and can replace the app before the plist fails
- where: internal/install/agent.go:51 (StageAgent)
- scenario: The owner sets a macOS ACL denying deletion on the existing LaunchAgent plist while leaving mode changes and new file creation permitted, then reinstalls → the chmod and temporary write succeed, the app is published, and the plist rename fails. A plist that cannot be replaced should leave the old app in place.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: successful chmod and staging do not establish replacement permission
- confidence: sure

## Two launchd labels can share and overwrite one plist on case-insensitive volumes
- where: internal/install/agent.go:15 (CheckAgent)
- scenario: On a default case-insensitive macOS volume, install two specs with distinct app names and IDs `dev.example.Worker` and `dev.example.worker`. The two labels resolve to the same plist filename. The second install accepts the first plist and replaces it, so only the second job has its login file. Uninstalling the first can then remove the second job's plist. An existing plist with another label should be preserved.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: agent path checks inspect file type without checking the stored Label
- confidence: sure

## Uninstall can lose the recorded app when the home directory is reached through another alias
- where: internal/install/agent.go:82 (AgentBundle)
- scenario: Install Worker with HOME set to a symlink to the actual home directory. Rename the app in the spec and uninstall with HOME set to the actual directory. The same plist is found, but its recorded executable's bundle parent uses the symlink spelling, so AgentBundle rejects it. Uninstall falls back to the new name and removes the agent plist, leaving Worker.app behind. The direct-child check should recognize aliases of the same Applications directory.
- evidence: read
- severity: low
- fix:
- size: function
- cause: directory identity is tested by path string equality
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 6 findings, files read: 7 -->
