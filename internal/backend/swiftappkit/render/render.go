// Package render emits PerchRender.swift, which decides from one poll what the
// status item and its menu show.
package render

import (
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// Emit writes PerchRender.swift: what one poll returned, and the two functions
// deciding from it what the status item and its menu show. Nothing here draws
// anything, which is what lets the docs site run it without a menu bar.
func Emit(s *spec.Spec, n swift.Names) (string, error) { return emit(s, n, false) }

// EmitPreview is Emit for a program that shows the menu and never acts on it: a
// swift: action does nothing, so it compiles without the author's Sources/.
func EmitPreview(s *spec.Spec, n swift.Names) (string, error) { return emit(s, n, true) }

func emit(s *spec.Spec, n swift.Names, preview bool) (string, error) {
	b := &swift.Buf{}
	e := renderEnv(s)
	scopes := scopeEnvs(s)

	b.Line("%s", swift.Header)
	b.Line("import Foundation")
	b.Line("")

	emitResultTypes(b, s, n)
	emitResultInits(b, s, n)
	if err := emitUseStates(b, s, n); err != nil {
		return "", err
	}
	if err := emitStates(b, s, n); err != nil {
		return "", err
	}
	if err := emitFace(b, s, e, scopes); err != nil {
		return "", err
	}
	return emitMenu(b, s, e, scopes, preview)
}

// renderEnv is the lowering environment for the file's own rules and items:
// watches, uses and states, reached through the results the functions take.
func renderEnv(s *spec.Spec) *celswift.Env {
	e := celswift.NewEnv(s.Watches).WithUses(s.Uses)
	for _, st := range s.States {
		e = e.WithState(st.Name, stateProp(st.Name))
	}
	return e.Prefixed("results.")
}

// scopeEnvs is what each use's rules and items lower against: self, reached
// through the results, and nothing of the file's.
func scopeEnvs(s *spec.Spec) map[string]*celswift.Env {
	out := map[string]*celswift.Env{}
	for _, u := range s.Uses {
		out[u.Name] = celswift.ForUse(u, u.Name).Prefixed("results.")
	}
	return out
}
