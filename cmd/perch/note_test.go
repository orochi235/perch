package main

import (
	"strings"
	"testing"
)

// A blocked http: watch reports .ok false, and a blocked command usually does
// not, so the note says only what the spec's own watches will do.
func TestInstallNoteMatchesTheWatches(t *testing.T) {
	const command, request = "exit 0, so .ok stays true", "its .ok is false"
	for _, c := range []struct {
		watch string
		want  []string
	}{
		{"{a: {run: [echo]}}", []string{command}},
		{"{a: {http: 'http://studio.local/'}}", []string{request}},
		{"{a: {run: [echo]}, b: {http: 'http://studio.local/'}}", []string{command, request}},
		{"{a: {http: 'https://www.githubstatus.com/api/v2/status.json'}}", []string{request}},
		{"{a: {http: 'http://127.0.0.1:8080/'}, b: {http: 'http://localhost/'}, c: {http: 'http://[::1]:80/'}}", nil},
		{"{a: {run: [echo]}, b: {http: 'http://127.0.0.1:8080/'}}", []string{command}},
		{"{a: {exists: /tmp}}", nil},
	} {
		h := newHarness(t, "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 5s}\nwatch: "+c.watch+"\nmenu: [{text: Quit, quit: true}]\n")
		if got := h.run("install"); got != 0 {
			t.Fatalf("%s: status = %d\n%s", c.watch, got, h.stderr())
		}
		for _, line := range []string{command, request} {
			if got, want := strings.Contains(h.stdout(), line), contains(c.want, line); got != want {
				t.Errorf("%s: says %q is %v, want %v\n%s", c.watch, line, got, want, h.stdout())
			}
		}
		if got := strings.Contains(h.stdout(), "Local Network"); got != (c.want != nil) {
			t.Errorf("%s: note printed is %v", c.watch, got)
		}
		if got := strings.Contains(h.stdout(), "The internet and this Mac itself need no grant."); got != (c.want != nil) {
			t.Errorf("%s: says what needs no grant is %v", c.watch, got)
		}
	}
}
