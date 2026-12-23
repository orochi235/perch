package figure

import (
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

func TestEverySystemColorHasACSSColor(t *testing.T) {
	for _, name := range spec.SystemColors {
		if _, ok := systemCSS[name]; !ok {
			t.Errorf("no CSS color for %q", name)
		}
	}
}

// The app's half of this table is TestInkIsWhateverContrastsMore in swiftappkit.
func TestInkIsWhateverContrastsMore(t *testing.T) {
	for color, want := range map[string]string{
		"#888888": "#000", "#909090": "#000", "#707070": "#fff", "#a50a22": "#fff", "#116C80": "#fff", "#ffe066": "#000",
	} {
		if got := inkOn(color); got != want {
			t.Errorf("ink on %s: got %s, want %s", color, got, want)
		}
	}
}
