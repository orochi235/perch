package main

import (
	"fmt"

	"github.com/orochi235/perch/v2/internal/spec"
)

// networkNote tells the author to grant Local Network access, and what each kind
// of watch in the spec reads as until they do. It is "" when no watch can reach
// the network.
func networkNote(s *spec.Spec) string {
	var run, http bool
	for _, w := range s.AllWatches() {
		run = run || w.Kind == spec.WatchRun
		http = http || w.Kind == spec.WatchHTTP
	}
	if !run && !http {
		return ""
	}
	note := fmt.Sprintf("\nIf a watch reaches the network or a .local host, grant %s access under\n"+
		"System Settings -> Privacy & Security -> Local Network. Until you do, those\n"+
		"connections fail silently.\n", s.App.Name)
	if run {
		note += "A run: command can still exit 0, so .ok stays true and the widget looks idle\n" +
			"rather than broken.\n"
	}
	if http {
		note += "An http: watch gets no answer, so its .ok is false.\n"
	}
	return note
}
