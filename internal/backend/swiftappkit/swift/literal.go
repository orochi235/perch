package swift

import (
	"strconv"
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

// Double always spells a decimal point, so the emitted literal reads as a
// TimeInterval rather than an Int.
func Double(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
