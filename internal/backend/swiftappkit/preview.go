package swiftappkit

import (
	_ "embed"
	"fmt"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/render"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

//go:embed runtime/Preview.swift
var previewSwift []byte

// EmitPreview renders the same app with a driver where its main would be: it
// reads sample outcomes on stdin and prints what the status item and menu would
// show. The docs site draws its previews by running this, so a page cannot
// disagree with the app about what a menubar.yaml builds.
func (*Backend) EmitPreview(s *spec.Spec) ([]backend.File, error) {
	fixed := append(runtimeFiles(), backend.File{Name: "Preview.swift", Body: previewSwift})
	return emitFiles(s, fixed, render.EmitPreview, emitDriver)
}

func emitDriver(s *spec.Spec, n swift.Names) string {
	b := &swift.Buf{}

	b.Line("%s", swift.Header)
	b.Line("import Foundation")
	b.Line("")
	b.Line("var frames: [Any] = []")
	b.Line("for state in readStates() {")
	b.In()
	if len(s.AllWatches()) == 0 {
		b.Line("let results = Results()")
	} else {
		b.Line("var results = Results()")
		for _, w := range s.AllWatches() {
			// A watch a state leaves out is one that never answered, which is
			// the zero result and not a poll that succeeded with nothing.
			b.Line("if let o = state.watches[%s] {", celswift.SwiftString(w.Key()))
			b.In()
			b.Line("results.%s = %s", swift.ResultPath(w), sampleCall(w, n))
			b.Out()
			b.Line("}")
		}
	}
	b.Line("frames.append(frame(state.name, renderFace(results), renderMenu(results)%s))", gutterArg(s))
	b.Out()
	b.Line("}")
	b.Line("emit(frames)")
	return b.String()
}

func sampleCall(w spec.Watch, n swift.Names) string {
	switch w.Kind {
	case spec.WatchHTTP:
		return fmt.Sprintf("%s(HTTPOutcome(sample: o))", n.ResultType(w))
	case spec.WatchExists:
		return fmt.Sprintf("%s(exists: o.exists ?? false)", n.ResultType(w))
	case spec.WatchLaunchAgent:
		return fmt.Sprintf("%s(LaunchAgentOutcome(sample: o, label: %s, plist: %s))",
			n.ResultType(w), celswift.SwiftString(w.Label), celswift.SwiftString(w.Plist))
	default:
		return fmt.Sprintf("%s(RunOutcome(sample: o))", n.ResultType(w))
	}
}
