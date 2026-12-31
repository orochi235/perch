package main

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/orochi235/perch/v2/internal/spec"
)

// networkNote tells the author to grant Local Network access, and what each kind
// of watch in the spec reads as until they do. It is "" when no watch can reach
// another device. A host name can lead to one whatever it is, so the note says
// which connections it is about instead of guessing.
func networkNote(s *spec.Spec) string {
	var run, http bool
	for _, w := range s.AllWatches() {
		run = run || w.Kind == spec.WatchRun
		http = http || w.Kind == spec.WatchHTTP && !loopback(w.HTTP)
	}
	if !run && !http {
		return ""
	}
	note := fmt.Sprintf("\nIf a watch reaches another device on your local network, such as a .local\n"+
		"host or a LAN address, grant %s access under System Settings ->\n"+
		"Privacy & Security -> Local Network. Until you do, those connections fail\n"+
		"silently. The internet and this Mac itself need no grant.\n", s.App.Name)
	if run {
		note += "A run: command that needs one can still exit 0, so .ok stays true and the\n" +
			"widget looks idle rather than broken.\n"
	}
	if http {
		note += "An http: watch of such a device gets no answer, so its .ok is false.\n"
	}
	return note
}

// loopback is whether a URL's host is written as this Mac itself.
func loopback(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := u.Hostname()
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}
