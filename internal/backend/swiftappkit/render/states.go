package render

import (
	"fmt"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// emitStates writes each of the file's states as a property of Results. A
// condition is lowered against the watches and uses, never these states: the
// ordering already excludes every earlier state, so naming one could only ever
// be a constant, and a guard that contributes nothing is worse than one
// refused. They are properties rather than locals because a state a given
// function never reads is then simply unread, instead of an unused binding the
// compiler warns about.
func emitStates(b *swift.Buf, s *spec.Spec, n swift.Names) error {
	// self., because a watch or use named default reads as a keyword bare.
	e := celswift.NewEnv(s.Watches).WithUses(s.Uses).Prefixed("self.")
	return emitStateList(b, "Results", s.States, e, n, stateProp, "")
}

// emitUseStates writes each use's states as properties of its own struct, so
// a use's list is ordered against itself and nothing else.
func emitUseStates(b *swift.Buf, s *spec.Spec, n swift.Names) error {
	for _, u := range s.Uses {
		e := celswift.ForUseStates(u, "self")
		own := func(name string) string { return name }
		if err := emitStateList(b, n.UseType(u), u.States, e, n, own, "use."+u.Name+": "); err != nil {
			return err
		}
	}
	return nil
}

// emitStateList writes one ordered list as properties of typeName, each
// testing in turn the conditions of the states before it. It tests those and
// not their properties, which would each test every state before them again.
// prop names a state's property, and where prefixes an error.
func emitStateList(b *swift.Buf, typeName string, states []spec.State, e *celswift.Env, n swift.Names, prop func(string) string, where string) error {
	if len(states) == 0 {
		return nil
	}
	b.Line("extension %s {", typeName)
	b.In()
	var earlier []string
	for i, st := range states {
		holds := "true"
		if st.Cond != "" {
			cond, err := e.LowerCondition(st.Cond)
			if err != nil {
				return fmt.Errorf("%sstate[%d].%s: %w", where, i, st.Name, err)
			}
			holds = "(" + cond + ")"
		}
		b.Line("var %s: Bool {", swift.Decl(prop(st.Name)))
		b.In()
		n.Unhide(b)
		// A statement each: one long && is slow for swiftc to type-check.
		for _, cond := range earlier {
			b.Line("if %s { return false }", cond)
		}
		b.Line("return %s", holds)
		b.Out()
		b.Line("}")
		earlier = append(earlier, holds)
	}
	b.Out()
	b.Line("}")
	b.Line("")
	return nil
}

// stateProp names a file state's property on Results. The prefix keeps it
// clear of the names the emitter mints; a watch or use named state_x beside a
// state x would still take the same name, which spec refuses.
func stateProp(name string) string { return "state_" + name }
