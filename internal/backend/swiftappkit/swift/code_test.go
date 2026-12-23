package swift

import "testing"

// An app name is any path component, so its first letter may not be ASCII.
func TestExportedKeepsEveryLetter(t *testing.T) {
	for name, want := range map[string]string{
		"État": "État", "état": "État", "a-état": "AÉtat", "my-app": "MyApp", "a_b.c": "ABC", "my app": "My app",
	} {
		if got := Exported(name); got != want {
			t.Errorf("Exported(%q) = %q, want %q", name, got, want)
		}
	}
}
