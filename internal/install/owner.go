package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CheckOwner refuses a bundle that is some app other than id. A bundle is named
// by app.name, which two apps can share, so before install replaces one or
// uninstall removes one it has to be known for this app's. A path with no
// Info.plist under it is nobody's.
func CheckOwner(bundle, id string) error { return checkOwnerAt(bundle, bundle, id) }

// checkOwnerAt is CheckOwner for a bundle that has been moved to at, and is
// still called bundle in what it reports.
func checkOwnerAt(at, bundle, id string) error {
	info := filepath.Join(at, "Contents", "Info.plist")
	if _, err := os.Stat(info); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	// plutil rather than an XML parser: another app's plist may be binary.
	out, err := exec.Command("plutil", "-extract", "CFBundleIdentifier", "raw", info).CombinedOutput()
	owner := strings.TrimSpace(string(out))
	if err != nil {
		return fmt.Errorf("cannot tell which app %s is: %w: %s", bundle, err, owner)
	}
	if owner != id {
		return fmt.Errorf("%s belongs to %s, not %s", bundle, owner, id)
	}
	return nil
}
