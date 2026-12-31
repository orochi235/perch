package swiftappkit

import (
	"bytes"
	"strings"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
)

// Stamp names the perch release that emitted files in main.swift's header, and changes nothing
// when release is "". Only main.swift says it, so upgrading perch changes one committed line in a
// project whose output is otherwise the same. Emit leaves it out, which keeps its output, and the
// golden files, a function of the spec alone.
func Stamp(files []backend.File, release string) {
	if release == "" {
		return
	}
	header := strings.Replace(swift.Header, "by perch ", "by perch "+release+" ", 1)
	for i, f := range files {
		if f.Name == "main.swift" {
			files[i].Body = bytes.Replace(f.Body, []byte(swift.Header), []byte(header), 1)
		}
	}
}
