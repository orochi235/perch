package celswift

import (
	"fmt"

	celast "cel.dev/cel-go/common/ast"
	"github.com/orochi235/perch/v2/internal/spec"
)

func (e *Env) lowerComparison(op string, l, r celast.Expr, src string) (value, error) {
	lv, err := e.lower(l, src)
	if err != nil {
		return value{}, err
	}
	rv, err := e.lower(r, src)
	if err != nil {
		return value{}, err
	}
	ls, rs, err := coercePair(lv, rv, src)
	if err != nil {
		return value{}, err
	}
	untyped := lv.typ.Kind == spec.TypeAny || rv.typ.Kind == spec.TypeAny
	if !untyped && lv.typ.Kind == spec.TypeString {
		// A Swift String's own operators are not CEL's.
		return value{swift: "(" + ls + ".order(" + rs + ") " + op + " 0)", typ: typ(spec.TypeBool)}, nil
	}
	if op == "==" || op == "!=" {
		return value{swift: "(" + ls + " " + op + " " + rs + ")", typ: typ(spec.TypeBool)}, nil
	}
	switch {
	case lv.typ.Kind == spec.TypeBool || rv.typ.Kind == spec.TypeBool:
		return value{}, fmt.Errorf("%q: %s orders numbers and strings, not bools", src, op)
	case untyped:
		// JSONValue is not Comparable: two values order only when both are
		// numbers or both are strings, and any other pair is false.
		return value{swift: "(" + ls + ".order(" + rs + ").map { $0 " + op + " 0 } ?? false)", typ: typ(spec.TypeBool)}, nil
	}
	return value{swift: "(" + ls + " " + op + " " + rs + ")", typ: typ(spec.TypeBool)}, nil
}

// sameType is whether two values have one Swift type. Each declared object is
// its own struct, so two objects match only when they are the same declaration.
func sameType(a, b *spec.Type) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case spec.TypeList:
		return sameType(a.Elem, b.Elem)
	case spec.TypeObject:
		return a == b
	}
	return true
}

// describe names a type for a diagnostic, down to a list's elements.
func describe(t *spec.Type) string {
	switch t.Kind {
	case spec.TypeList:
		return "a list of " + bare(t.Elem)
	case spec.TypeInt, spec.TypeAny:
		return "an " + bare(t)
	case spec.TypeObject:
		return "an " + bare(t)
	}
	return "a " + bare(t)
}

func bare(t *spec.Type) string {
	switch t.Kind {
	case spec.TypeList:
		return "list of " + bare(t.Elem)
	case spec.TypeObject:
		return "object {" + fieldNames(t) + "}"
	}
	return t.Kind.String()
}

// coercePair brings two operands to one Swift type. With an untyped one, both
// compare as JSONValue, which keeps the kind the watch gave: reading it as the
// other side's type would make a true or a "3" pass for a number.
func coercePair(l, r value, src string) (string, string, error) {
	lk, rk := l.typ.Kind, r.typ.Kind
	switch {
	case lk == rk && lk != spec.TypeObject && lk != spec.TypeList:
		return l.swift, r.swift, nil
	case lk == spec.TypeAny:
		zero, err := zeroJSON(rk, src)
		return l.swift + ".or(" + zero + ")", asJSON(r), err
	case rk == spec.TypeAny:
		zero, err := zeroJSON(lk, src)
		return asJSON(l), r.swift + ".or(" + zero + ")", err
	}
	return "", "", fmt.Errorf("%q: cannot compare a %v with a %v", src, lk, rk)
}

// zeroJSON is the JSONValue a null or a missing key compares as, against a
// declared value of kind k.
func zeroJSON(k spec.TypeKind, src string) (string, error) {
	switch k {
	case spec.TypeBool:
		return ".bool(false)", nil
	case spec.TypeInt, spec.TypeDouble:
		return ".int(0)", nil
	case spec.TypeString:
		return `.string("")`, nil
	}
	return "", fmt.Errorf("%q: cannot compare against a %v", src, k)
}

func asBool(v value, src string) (string, error) {
	switch v.typ.Kind {
	case spec.TypeBool:
		return v.swift, nil
	case spec.TypeAny:
		return v.swift + ".asBool", nil
	}
	return "", fmt.Errorf("%q: want a bool, got %v", src, v.typ.Kind)
}

// asString refuses the two kinds with no text form. Lowering them anyway would
// emit Swift that does not compile, which reports the mistake against generated
// source instead of against the expression that caused it.
func asString(v value, src string) (string, error) {
	switch v.typ.Kind {
	case spec.TypeString:
		return v.swift, nil
	case spec.TypeAny:
		return v.swift + ".asString", nil
	case spec.TypeDouble:
		// String(2.0) is "2.0", where an untyped 2.0 reads as "2".
		return asJSON(v) + ".asString", nil
	case spec.TypeObject, spec.TypeList:
		return "", fmt.Errorf("%q: a %v has no text form; select a field of it", src, v.typ.Kind)
	}
	return "String(" + v.swift + ")", nil
}

func asJSON(v value) string {
	if v.typ.Kind == spec.TypeAny {
		return v.swift
	}
	return "JSONValue(" + v.swift + ")"
}
