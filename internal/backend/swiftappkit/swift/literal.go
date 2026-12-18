package swift

import (
	"strings"

	"github.com/orochi235/perch/v2/internal/celswift"
)

func Array(argv []string) string {
	parts := make([]string, 0, len(argv))
	for _, a := range argv {
		parts = append(parts, celswift.SwiftString(a))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// Double renders v as a Swift Double literal.
func Double(v float64) string { return celswift.SwiftDouble(v) }
