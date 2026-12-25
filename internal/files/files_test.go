package files

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// What is listed goes to swiftc or into a bundle, which take files. A link that
// leads nowhere is listed, for whoever opens it to report.
func TestWithExtListsFilesAndNotDirectories(t *testing.T) {
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	for _, err := range []error{
		os.WriteFile(at("File.swift"), nil, 0o644),
		os.WriteFile(at("notes.txt"), nil, 0o644),
		os.Mkdir(at("Helpers.swift"), 0o755),
		os.Symlink("Helpers.swift", at("LinkedDir.swift")),
		os.Symlink("notes.txt", at("LinkedFile.swift")),
		os.Symlink("moved", at("Broken.swift")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := WithExt(dir, ".swift")
	want := []string{at("Broken.swift"), at("File.swift"), at("LinkedFile.swift")}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("WithExt = %v, %v, want %v", got, err, want)
	}
}
