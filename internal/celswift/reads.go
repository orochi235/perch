package celswift

import (
	"slices"
	"strings"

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
	return e.readBeside(x, expr, func(read string) string { return read })
}

// readBeside adds the largest parts of x that do not read the typed text. used
// wraps each in the conditions it is under, so that a part of a branch no text can
// reach is read as "" while that holds, whatever it is worth.
func (e *Env) readBeside(x celast.Expr, src string, used func(read string) string) error {
	if !readsQuery(x) {
		return e.readPart(x, src, used)
	}
	if x.Kind() == celast.CallKind {
		switch c := x.AsCall(); c.FunctionName() {
		case "_?_:_":
			if !readsQuery(c.Args()[0]) {
				return e.readBranches(c.Args(), src, used)
			}
		case "_&&_", "_||_":
			return e.readLogical(x, src, used)
		}
	}
	for _, part := range operands(x) {
		if err := e.readBeside(part, src, used); err != nil {
			return err
		}
	}
	return nil
}

// readBranches reads a ?: whose condition no text decides.
func (e *Env) readBranches(args []celast.Expr, src string, used func(string) string) error {
	cond, err := e.readCondition(args[:1], "", src, used)
	if err != nil {
		return err
	}
	if err := e.readBeside(args[1], src, func(read string) string { return used("(" + cond + " ? " + read + ` : "")`) }); err != nil {
		return err
	}
	return e.readBeside(args[2], src, func(read string) string { return used("(" + cond + ` ? "" : ` + read + ")") })
}

// readLogical reads a run of && or ||. An operand that no text decides can settle
// the whole of it, on whichever side of the others it is.
func (e *Env) readLogical(x celast.Expr, src string, used func(string) string) error {
	name := x.AsCall().FunctionName()
	var fixed, typed []celast.Expr
	var split func(celast.Expr)
	split = func(x celast.Expr) {
		switch {
		case !readsQuery(x):
			fixed = append(fixed, x)
		case x.Kind() == celast.CallKind && x.AsCall().FunctionName() == name:
			for _, operand := range x.AsCall().Args() {
				split(operand)
			}
		default:
			typed = append(typed, x)
		}
	}
	split(x)
	inner := used
	if len(fixed) > 0 {
		cond, err := e.readCondition(fixed, strings.Trim(name, "_"), src, used)
		if err != nil {
			return err
		}
		inner = func(read string) string { return used("(" + cond + " ? " + read + ` : "")`) }
		if name == "_||_" {
			inner = func(read string) string { return used("(" + cond + ` ? "" : ` + read + ")") }
		}
	}
	for _, x := range typed {
		if err := e.readBeside(x, src, inner); err != nil {
			return err
		}
	}
	return nil
}

// readCondition adds what the operands of op come to as one condition, and returns
// it in Swift, as the action itself has it.
func (e *Env) readCondition(operands []celast.Expr, op, src string, used func(string) string) (string, error) {
	parts := make([]string, len(operands))
	for i, x := range operands {
		v, err := e.lower(x, src)
		if err != nil {
			return "", err
		}
		if parts[i], err = asBool(v, src); err != nil {
			return "", err
		}
	}
	cond := strings.Join(parts, " "+op+" ")
	if len(parts) > 1 {
		cond = "(" + cond + ")"
	}
	e.addRead(used("String(" + cond + ")"))
	return cond, nil
}

// readPart adds an expression that does not read the typed text.
func (e *Env) readPart(x celast.Expr, src string, used func(string) string) error {
	if x.Kind() == celast.LiteralKind {
		return nil
	}
	v, err := e.lower(x, src)
	if err != nil {
		return err
	}
	switch v.typ.Kind {
	case spec.TypeString:
		e.addRead(used(v.swift))
	case spec.TypeAny, spec.TypeList, spec.TypeObject:
		// These have no text a template would show, or less than they hold.
		e.addRead(used("String(reflecting: " + v.swift + ")"))
	default:
		e.addRead(used("String(" + v.swift + ")"))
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
