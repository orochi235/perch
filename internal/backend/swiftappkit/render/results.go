package render

import (
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

func emitResultTypes(b *swift.Buf, s *spec.Spec, n swift.Names) {
	for _, w := range s.AllWatches() {
		b.Line("struct %s {", n.ResultType(w))
		b.In()
		switch w.Kind {
		case spec.WatchRun:
			b.Line("var ok = false")
			b.Line("var code = -1")
			b.Line(`var out = ""`)
			b.Line(`var err = ""`)
		case spec.WatchHTTP:
			b.Line("var ok = false")
			b.Line("var status = 0")
			b.Line(`var out = ""`)
		case spec.WatchLaunchAgent:
			// No ok: loaded and running are both answers to it and they differ.
			b.Line("var installed = false")
			b.Line("var loaded = false")
			b.Line("var running = false")
			b.Line("var enabled = true")
			b.Line("var pid = 0")
			// Which agent it is needs no poll, so a menu opened before the
			// first one can say.
			label := celswift.SwiftString(w.Label)
			b.Line("var label = %s", label)
			b.Line("var plist = Launchd.expand(%s)", celswift.SwiftString(w.Plist))
			b.Line("var domain = Launchd.domain")
			b.Line("var target = Launchd.target(%s)", label)
		default:
			b.Line("var ok = false")
		}
		if t, zero, ok := n.DataTypeAndZero(w); ok {
			b.Line("var data: %s = %s", t, zero)
		}
		b.Out()
		b.Line("}")
		b.Line("")
	}

	for _, u := range s.Uses {
		b.Line("struct %s {", n.UseType(u))
		b.In()
		for _, w := range u.Watches {
			b.Line("var %s = %s()", swift.Decl(w.Name), n.ResultType(w))
		}
		b.Out()
		b.Line("}")
		b.Line("")
	}

	b.Line("struct Results {")
	b.In()
	for _, w := range s.Watches {
		b.Line("var %s = %s()", swift.Decl(w.Name), n.ResultType(w))
	}
	for _, u := range s.Uses {
		b.Line("var %s = %s()", swift.Decl(u.Name), n.UseType(u))
	}
	if len(s.Watches) == 0 && len(s.Uses) == 0 {
		b.Line("// no watches declared")
	}
	b.Out()
	b.Line("}")
	b.Line("")
}

// emitResultInits writes the step from what a watcher returned to the watch's
// result. The app reaches it from poll(), and a docs page's preview reaches it
// with the sample outcomes that page states, which is what keeps the two
// showing the same menu.
func emitResultInits(b *swift.Buf, s *spec.Spec, n swift.Names) {
	for _, w := range s.AllWatches() {
		b.Line("extension %s {", n.ResultType(w))
		b.In()
		switch w.Kind {
		case spec.WatchHTTP:
			b.Line("init(_ o: HTTPOutcome) {")
			b.In()
			b.Line("self.init()")
			b.Line("ok = o.ok")
			b.Line("status = o.status")
			b.Line("out = o.out")
			emitDecode(b, w, n)
		case spec.WatchExists:
			b.Line("init(exists: Bool) {")
			b.In()
			b.Line("self.init()")
			b.Line("ok = exists")
		case spec.WatchLaunchAgent:
			b.Line("init(_ o: LaunchAgentOutcome) {")
			b.In()
			b.Line("self.init()")
			b.Line("installed = o.installed")
			b.Line("loaded = o.loaded")
			b.Line("running = o.running")
			b.Line("enabled = o.enabled")
			b.Line("pid = o.pid")
		default:
			b.Line("init(_ o: RunOutcome) {")
			b.In()
			b.Line("self.init()")
			b.Line("ok = o.ok")
			b.Line("code = o.code")
			b.Line("out = o.out")
			b.Line("err = o.err")
			emitDecode(b, w, n)
		}
		b.Out()
		b.Line("}")
		b.Out()
		b.Line("}")
		b.Line("")
	}
}

// emitDecode reads data only from a watch that succeeded: a failed one leaves it
// at its zero value, whatever the failure printed.
func emitDecode(b *swift.Buf, w spec.Watch, n swift.Names) {
	if !w.JSON {
		return
	}
	b.Line("if o.ok {")
	b.In()
	if w.Shape == nil {
		b.Line("data = JSONValue.parse(o.out)")
	} else {
		t, zero, _ := n.DataTypeAndZero(w)
		b.Line("data = (try? JSONDecoder().decode(%s.self, from: Data(o.out.utf8))) ?? %s", t, zero)
	}
	b.Out()
	b.Line("}")
}
