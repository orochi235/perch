package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// owner is the CFBundleIdentifier of the app at at, which an error calls bundle.
// It is not found where no Info.plist is under at.
func owner(at, bundle string) (id string, found bool, err error) {
	info := filepath.Join(at, "Contents", "Info.plist")
	if _, err := os.Stat(info); errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	} else if err != nil {
		return "", false, err
	}
	id, err = plistValue(info, "CFBundleIdentifier")
	if err != nil {
		return "", false, fmt.Errorf("cannot tell which app %s is: %w", bundle, err)
	}
	return id, true, nil
}

// plistValue reads a string out of a plist. It asks plutil rather than an XML
// parser: another app's plist may be binary.
func plistValue(path, key string) (string, error) {
	out, err := grouped("plutil", "-extract", key, "raw", path).CombinedOutput()
	value := strings.TrimSuffix(string(out), "\n")
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, value)
	}
	return value, nil
}

// Owns reports whether the app at bundle says it is id's.
func Owns(bundle, id string) bool {
	is, found, err := owner(bundle, bundle)
	return err == nil && found && is == id
}

// CheckOwner refuses a bundle that is some app other than id. A bundle is named
// by app.name, which two apps can share, so before install replaces one or
// uninstall removes one it has to be known for this app's. A path with no
// Info.plist under it is nobody's.
func CheckOwner(bundle, id string) error { return checkOwnerAt(bundle, bundle, id) }

// checkOwnerAt is CheckOwner for a bundle that has been moved to at, and is
// still called bundle in what it reports.
func checkOwnerAt(at, bundle, id string) error {
	is, found, err := owner(at, bundle)
	if err != nil {
		return err
	}
	if found && is != id {
		return fmt.Errorf("%s belongs to %s, not %s", bundle, is, id)
	}
	return nil
}
