## A malformed executable path in an edited agent can claim an unrelated directory
- where: internal/install/agent.go:139 (AgentBundle)
- scenario: An edited LaunchAgent for the widget points to `~/Applications/Archive.app/Contents/MacOS/helper`, where Archive.app is a folder without an Info.plist. AgentBundle accepts it even though perch would have put an executable named Archive there. Uninstall treats a plist-named bundle with ErrUnidentified as its own and recursively removes Archive.app. This path should fail the check for a perch bundle layout.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: the executable name is compared with its own basename
- confidence: sure

## A LaunchAgent plist symlink to a FIFO can hang install and uninstall
- where: internal/install/agent.go:51 (CheckAgent)
- scenario: A widget's plist is a symlink whose target has been replaced with a named pipe. CheckAgent permits the link and asks plutil to read it synchronously, with no timeout. Even if plutil refuses the pipe, AgentBundle opens it for reading at line 119 and waits for a writer. The operation should reject the non-regular target without blocking.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: the file type check examines the link while both readers follow its target
- confidence: sure

## Publish can discard an app other than the one that passed the ownership check
- where: internal/install/bundle.go:223 (publish)
- scenario: While perch publishes, a Finder move or another installer puts a foreign app at the destination just before the first Lstat, then moves it away before CheckOwner, which sees the destination absent. If the foreign app is put back before the exchange, its inode matches the first Lstat and publish skips checking its identity, then deletes it. The inode used to skip revalidation should come from the ownership check that actually succeeded.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: the cached inode and ownership result describe separate observations
- confidence: sure

## Plist rendering changes the executable path when an app name contains a carriage return
- where: internal/install/plist.go:135 (escape)
- scenario: A YAML double-quoted name of "Team\rOps" passes the app-name validator and the binary is written with a carriage return in its name. InfoPlist and AgentPlist emit that character literally. XML end-of-line normalization makes both parsed paths contain a line feed, so they no longer identify the binary that perch compiled. A valid name must survive XML round-tripping unchanged.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: literal carriage returns in XML character data are normalized
- confidence: sure

## XML-forbidden characters in an app name survive the build
- where: internal/install/plist.go:135 (escape)
- scenario: A YAML double-quoted name of "Team\x1bOps" passes CheckAppName and the Swift-only build. The name survives escape unchanged, so the bundle and LaunchAgent plists contain a literal ESC, which XML 1.0 cannot represent. A name that the wrapper cannot write into a valid plist should fail at build time.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go, docs/schema.md
- size: function
- cause: name validation omits the XML character restrictions of the output format
- confidence: sure

## Files read
internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 5 findings, files read: 7 -->
