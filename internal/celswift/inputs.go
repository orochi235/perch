package celswift

import (
	"slices"

	celast "cel.dev/cel-go/common/ast"
	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Inputs collects what the templates of a field's action read besides the typed
// text, as Swift String expressions. The action is one item's, so two rows with
// the same inputs do the same with any text, and nothing short of comparing them
// says so: two actions can agree on one text and differ on the next.
type Inputs struct {
	exprs []string
}

// Exprs is each input once, in the order the templates first read them.
func (in *Inputs) Exprs() []string { return in.exprs }

// WithInputs returns a copy of e that adds to in what each hole it lowers reads
// besides query: every largest part of the expression without query in it. A
// literal is left out, being the same in every row.
func (e *Env) WithInputs(in *Inputs) *Env {
	return &Env{vars: e.vars, inputs: in}
}

// record adds the inputs of the expression in one hole, which has been lowered.
func (in *Inputs) record(e *Env, expr string) error {
	x, err := node.ParseCEL(expr)
	if err != nil {
		return err
	}
	return in.add(e, x, expr)
}

func (in *Inputs) add(e *Env, x celast.Expr, src string) error {
	names := identifiers(x)
	if len(names) == 0 {
		return nil
	}
	if !slices.Contains(names, "query") {
		v, err := e.lower(x, src)
		if err != nil {
			return err
		}
		if s := asIdentity(v); !slices.Contains(in.exprs, s) {
			in.exprs = append(in.exprs, s)
		}
		return nil
	}
	for _, part := range operands(x) {
		if err := in.add(e, part, src); err != nil {
			return err
		}
	}
	return nil
}

// asIdentity is a value as text that is equal for equal values only, lists and
// objects included, which asString refuses.
func asIdentity(v value) string {
	switch v.typ.Kind {
	case spec.TypeString:
		return v.swift
	case spec.TypeInt, spec.TypeDouble, spec.TypeBool:
		return "String(" + v.swift + ")"
	}
	return "Reuse.text(" + v.swift + ")"
}

// identifiers is every name x reads.
func identifiers(x celast.Expr) []string {
	if x.Kind() == celast.IdentKind {
		return []string{x.AsIdent()}
	}
	var out []string
	for _, part := range operands(x) {
		out = append(out, identifiers(part)...)
	}
	return out
}

// operands is the expressions x is made from. Of the kinds perch lowers, only a
// selection and a call have any.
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
