package main

import (
	"regexp"
	"runtime/debug"
)

// version is the release this perch is, such as v2.7.0. A packager who builds from a source
// archive, which records none, sets it: go build -ldflags "-X main.version=v2.7.0" ./cmd/perch
var version string

var releaseVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// release is this perch's version, or "" when it is not a release. A build from a checkout gives
// "", rather than the version Go makes up from the commit, so that rebuilding a project with one
// does not change its committed output every time perch does.
func release() string {
	v := version
	if info, ok := debug.ReadBuildInfo(); ok && v == "" {
		v = info.Main.Version // what go install perch@v2.7.0 records
	}
	if !releaseVersion.MatchString(v) {
		return ""
	}
	return v
}
