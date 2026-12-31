package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/orochi235/perch/v2/internal/proc"
)

// ErrUnidentified is a directory at an app's path that does not say which app it
// is, as a bundle partly copied or partly deleted does not.
var ErrUnidentified = errors.New("it has no Contents/Info.plist to say which app it is")

// errNoBundle is something at an app's path that is no part of any bundle: a
// file, or a link that leads to no app.
var errNoBundle = errors.New("it is a file or a link, with no app there")

// Claim is what an app has to a path in ~/Applications.
type Claim int

const (
	Unknown Claim = iota // something is there, and what could not be read
	Absent               // nothing is there
	Ours                 // the app itself
	Foreign              // another app, or something that is no app
)

// CheckOwner is the claim the app id has to bundle. A bundle is named by
// app.name, which two apps can share and anything else can have, so install
// replaces one and uninstall removes one only when it is Ours. The error says
// why it is Foreign or Unknown, and is nil for the others. Foreign is
// ErrUnidentified where it may be what is left of any app, this one included.
func CheckOwner(bundle, id string) (Claim, error) { return checkOwnerAt(bundle, bundle, id) }

// checkOwnerAt is CheckOwner for a bundle that has been moved to at, and is
// still called bundle in what it reports.
func checkOwnerAt(at, bundle, id string) (Claim, error) {
	there, err := os.Lstat(at)
	if errors.Is(err, fs.ErrNotExist) {
		return Absent, nil
	} else if err != nil {
		return Unknown, err
	}
	info := filepath.Join(at, "Contents", "Info.plist")
	if _, err := os.Stat(info); errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		why := errNoBundle
		if there.IsDir() {
			why = ErrUnidentified
		}
		return Foreign, fmt.Errorf("%s is not an app perch installed: %w", bundle, why)
	} else if err != nil {
		return Unknown, fmt.Errorf("cannot tell which app %s is: %w", bundle, err)
	}
	is, err := plistValue(info, "CFBundleIdentifier")
	if err != nil {
		return Unknown, fmt.Errorf("cannot tell which app %s is: %w", bundle, err)
	}
	if is != id {
		return Foreign, fmt.Errorf("%s belongs to %s, not %s", bundle, is, id)
	}
	return Ours, nil
}

// plistValue reads a string out of a plist. It asks plutil rather than an XML
// parser: another app's plist may be binary.
func plistValue(path, key string) (string, error) {
	out, err := proc.Grouped("plutil", "-extract", key, "raw", path).CombinedOutput()
	value := strings.TrimSuffix(string(out), "\n")
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, value)
	}
	return value, nil
}
