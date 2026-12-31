## A dangling parent symlink is silently treated as an absent source or icon directory
- where: internal/files/files.go:18 (WithExt)
- scenario: With `menubar` symlinked to a shared checkout that has been moved, a spec naming an icon asset reports that the individual PNG is missing. Both ReadDir and Lstat of `menubar/Icons` return ENOENT, so CheckIcons receives an empty directory listing instead of the broken-link error.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: checking only the leaf for a dangling symlink
- confidence: sure

## Directories with a source or image suffix are passed to file consumers
- where: internal/files/files.go:27 (WithExt)
- scenario: A user keeps older icon exports in an `archive.png` folder under `menubar/Icons`. Install tries to read the folder as a PNG and fails even when the spec uses only SF Symbols. A folder ending in `.swift` under Sources likewise gets passed to the Swift compiler as a source file.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: suffix matching without checking the entry type
- confidence: sure

## Missing paths bypass the ancestor link check
- where: internal/files/outside.go:14 (Outside)
- scenario: A repo shares its `menubar` directory through a symlink to a sibling checkout. If that checkout has no `templates` directory, a spec using the shipped service template builds. Once the sibling checkout gains a `templates` directory, the same spec is refused for crossing the repo boundary. If the sibling checkout is moved away, the dangling parent is also accepted as ordinary absence. The template directory check should account for the linked parent even when the leaf is missing.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: returning inside before resolving ancestors on ENOENT
- confidence: sure

## Files read
internal/files/files.go
internal/files/outside.go
<!-- done: 3 findings, files read: 2 -->
