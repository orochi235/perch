package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnidentified is something at an app's path that does not say which app it
// is: a bundle partly copied or partly deleted, or no bundle at all.
var ErrUnidentified = errors.New("it has no Contents/Info.plist to say which app it is")

// owner is the CFBundleIdentifier of the app at at, which an error calls bundle.
// It is "" where nothing is, or an empty directory.
func owner(at, bundle string) (id string, err error) {
	info := filepath.Join(at, "Contents", "Info.plist")
	if _, err := os.Stat(info); errors.Is(err, fs.ErrNotExist) {
		if vacant(at) {
			return "", nil
		}
		return "", fmt.Errorf("cannot tell whose %s is: %w", bundle, ErrUnidentified)
	} else if err != nil {
		return "", err
	}
	id, err = plistValue(info, "CFBundleIdentifier")
	if err != nil {
		return "", fmt.Errorf("cannot tell which app %s is: %w", bundle, err)
	}
	return id, nil
}

// vacant reports whether nothing is at path that replacing it would lose.
func vacant(path string) bool {
	if _, err := os.Lstat(path); err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	entries, err := os.ReadDir(path)
	return err == nil && len(entries) == 0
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
	is, err := owner(bundle, bundle)
	return err == nil && is == id
}

// CheckOwner refuses a bundle that is not known to be id's. A bundle is named by
// app.name, which two apps can share, so before install replaces one or
// uninstall removes one it has to be known for this app's. One that does not say
// is ErrUnidentified; nothing there, or an empty directory, is no one's.
func CheckOwner(bundle, id string) error { return checkOwnerAt(bundle, bundle, id) }

// checkOwnerAt is CheckOwner for a bundle that has been moved to at, and is
// still called bundle in what it reports.
func checkOwnerAt(at, bundle, id string) error {
	is, err := owner(at, bundle)
	if err != nil {
		return err
	}
	if is != "" && is != id {
		return fmt.Errorf("%s belongs to %s, not %s", bundle, is, id)
	}
	return nil
}
