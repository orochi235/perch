## A linked LaunchAgent FIFO can hang install and uninstall
- where: internal/install/agent.go:51 (CheckAgent)
- scenario: A user has a symlink at the widget's LaunchAgent path and its target has become a named pipe. CheckAgent accepts the link and plutil follows it without a timeout. If the check returns an error, AgentBundle also follows the link with a blocking os.Open. With no writer, install or uninstall can hang. Uninstall holds the lock shared by the user's other installs and uninstalls during the check. The commands should reject the non-regular target promptly.
- evidence: read
- severity: medium
- fix: internal/install/owner.go
- size: function
- cause: file type check inspects the link while reads follow its target
- confidence: sure

## Plist serialization corrupts valid paths containing carriage returns
- where: internal/install/plist.go:135 (escape)
- scenario: Install a widget from a working directory whose name contains a carriage return. The XML plist contains that character literally, which XML parsing normalizes to a line feed. Launchd receives a different WorkingDirectory and cannot start the widget. The same escaping is used for the bundle name and executable. The serialization should preserve the original characters or reject the input before publishing.
- evidence: read
- severity: low
- fix:
- size: function
- cause: escaping handles XML delimiters but omits XML line-ending normalization
- confidence: sure

## A stale LaunchAgent record can make uninstall delete a plain file
- where: internal/install/owner.go:45 (checkOwnerAt)
- scenario: After installing, the user moves the bundle elsewhere and leaves a regular file at its former .app path. The old agent plist still names that path. CheckOwner classifies ENOTDIR from looking up Contents/Info.plist as ErrUnidentified, the same result as for a partly deleted bundle. runUninstall promotes that result to Ours when the path came from the plist and deletes the file. The stale record should only allow recovery of a partly deleted bundle.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: missing bundle metadata and a non-directory bundle path share the same recovery classification
- confidence: sure

## Replacing an agent can silently displace a different agent's plist
- where: internal/install/agent.go:93 (StagedAgent.Publish)
- scenario: Another tool replaces a previously checked agent plist with a different label at the same path after Publish's last CheckAgent. For example, a launch-agent manager writes a case-variant label to the same filename on a case-insensitive volume. Replace returns the displaced item, but Publish never checks it and Discard removes it. The directory lock only coordinates perch processes. Publish should revalidate the displaced item and restore it if it belongs to the other agent, as bundle publishing does.
- evidence: read
- severity: low
- fix:
- size: function
- cause: label validation and replacement operate on potentially different files
- confidence: sure

## Saving Dock artwork during packaging can produce a mixed icon
- where: internal/install/icns.go:48 (BuildICNS)
- scenario: A designer exports a replacement square PNG to menubar/AppIcon.png while perch is rendering the ten sizes. Each sips invocation reopens that path, so early sizes can come from the old artwork and late sizes from the new artwork. iconutil can pack both into one valid icon that shows different artwork at different sizes. All renditions and the dimension check should use the same source snapshot.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the dimension check and rendition commands reopen a mutable input
- confidence: sure

## Interrupted installs accumulate hidden copies of staged bundles
- where: internal/install/bundle.go:146 (StageBundle)
- scenario: Force-kill perch after compilation while it is signing a staging bundle. The deferred cleanup cannot run. Retrying install creates a new sibling directory and never revisits the old one. Repeated failures can leave complete copies of the app in ~/Applications and staged plists in ~/Library/LaunchAgents. A retry should reclaim abandoned staging without removing live staging or the only copy of a recovered app.
- evidence: read
- severity: low
- fix: internal/install/agent.go, cmd/perch/main.go
- size: design
- cause: installation staging has only in-process cleanup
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
