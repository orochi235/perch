package celswift

import (
	"slices"

	celast "cel.dev/cel-go/common/ast"
	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Reads is what the action lowered against e, a field's, reads besides the typed
// text: Swift String expressions, always as many and in one order for one written
// item. Where they come out the same for two of its rows, so does the action,
// whatever is typed.
func (e *Env) Reads() []string { return *e.reads }

// run is the part of a template between two holes that read the typed text, as
// the inside of a Swift string literal. One with no hole is the same in every row.
type run struct {
	text string
	hole bool
}

func (e *Env) read(r run) {
	if r.hole {
		e.addRead(`"` + r.text + `"`)
	}
}

func (e *Env) addRead(swift string) {
	if e.reads != nil && !slices.Contains(*e.reads, swift) {
		*e.reads = append(*e.reads, swift)
	}
}

// readHole adds a hole to the run it is in, or ends the run at one that reads the
// typed text, of which it takes the largest parts that do not.
func (e *Env) readHole(r *run, expr, lowered string) error {
	if e.reads == nil {
		return nil
	}
	x, err := node.ParseCEL(expr)
	if err != nil {
		return err
	}
	if !readsQuery(x) {
		r.text += `\(` + lowered + `)`
		r.hole = true
		return nil
	}
	e.read(*r)
	*r = run{}
	return e.readBeside(x, expr)
}

func (e *Env) readBeside(x celast.Expr, src string) error {
	if readsQuery(x) {
		for _, part := range operands(x) {
			if err := e.readBeside(part, src); err != nil {
				return err
			}
		}
		return nil
	}
	if x.Kind() == celast.LiteralKind {
		return nil
	}
	v, err := e.lower(x, src)
	if err != nil {
		return err
	}
	switch v.typ.Kind {
	case spec.TypeString:
		e.addRead(v.swift)
	case spec.TypeAny, spec.TypeList, spec.TypeObject:
		// These have no text a template would show, or less than they hold.
		e.addRead("String(reflecting: " + v.swift + ")")
	default:
		e.addRead("String(" + v.swift + ")")
	}
	return nil
}

func readsQuery(x celast.Expr) bool {
	if x.Kind() == celast.IdentKind {
		return x.AsIdent() == "query"
	}
	return slices.ContainsFunc(operands(x), readsQuery)
}

// operands are the expressions x is made from, of the kinds perch lowers.
func operands(x celast.Expr) []celast.Expr {
	switch x.Kind() {
	case celast.SelectKind:
		return []celast.Expr{x.AsSelect().Operand()}
	case celast.CallKind:
		c := x.AsCall()
		if c.IsMemberFunction() {
			return append([]celast.Expr{c.Target()}, c.Args()...)
		}
		return c.Args()
	}
	return nil
}
