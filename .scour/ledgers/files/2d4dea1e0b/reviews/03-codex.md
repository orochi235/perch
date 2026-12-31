## A dangling ancestor link is treated as an absent source or icon directory
- where: internal/files/files.go:19 (WithExt)
- scenario: After moving the shared directory a project's menubar symlink points to, listing menubar/Sources or menubar/Icons gives ENOENT from both ReadDir and Lstat of the child. WithExt reports an empty list instead of the promised broken-link error.
- evidence: read
- severity: low
- size: function
- cause: Lstat checks only the final path component without following it
- confidence: sure

## Directories with matching suffixes are passed to file consumers
- where: internal/files/files.go:29 (WithExt)
- scenario: A project keeps an unreferenced menubar/Icons/Archive.png directory after unpacking artwork. Build succeeds, but install passes this directory to ReadFile and fails while staging icons. A directory named Demo.swift similarly gets passed to swiftc as a source. Only files should enter these lists.
- evidence: read
- severity: low
- size: function
- cause: suffix-only filtering admits directories
- confidence: sure

## A dangling ancestor link makes repo templates silently disappear
- where: internal/files/outside.go:14 (Outside)
- scenario: A project's menubar symlink becomes dangling after its shared directory moves. When resolving a use, Lstat of menubar/templates returns ENOENT before reaching templates. Outside calls it inside, and repoTemplates.files treats ReadDir's ENOENT as an absent directory, so a shipped template can load silently or a repo template is reported missing. The broken link should be reported.
- evidence: read
- severity: low
- size: function
- cause: missing leaf and unresolved ancestor are conflated
- confidence: sure

## A different spelling of the same directory is rejected as outside the project
- where: internal/files/outside.go:23 (Outside)
- scenario: On a case-insensitive macOS volume, a checkout at /Users/mike/Projects/Dashboard contains a template symlink with an absolute target under /Users/mike/projects/Dashboard. The target is inside the checkout and resolves successfully. EvalSymlinks preserves the spelling of ordinary components, so filepath.Rel inserts parent traversals and the template is refused.
- evidence: read
- severity: low
- size: function
- cause: lexical containment compares path spellings instead of filesystem identity
- confidence: sure

## Files read

internal/files/files.go
internal/files/outside.go

<!-- done: 4 findings, files read: 2 -->
