package node

import (
	"strconv"
	"strings"

	"cel.dev/cel-go/cel"
	celast "cel.dev/cel-go/common/ast"
	"cel.dev/cel-go/common/types"
)

var celParser = newCELParser()

func newCELParser() *cel.Env {
	e, err := cel.NewEnv()
	if err != nil {
		panic("node: cel.NewEnv: " + err.Error())
	}
	return e
}

// ParseCEL parses src without resolving its names.
func ParseCEL(src string) (celast.Expr, error) {
	parsed, iss := celParser.Parse(src)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}
	return parsed.NativeRep().Expr(), nil
}

// LiteralNumber is the number src writes out, in any spelling YAML or CEL has
// for one: 2, " 2 ", 0x2, 2u, (2). It is false for an expression that has to be
// evaluated.
func LiteralNumber(src string) (float64, bool) {
	if f, err := strconv.ParseFloat(strings.TrimSpace(src), 64); err == nil {
		return f, true
	}
	x, err := ParseCEL(src)
	if err != nil || x.Kind() != celast.LiteralKind {
		return 0, false
	}
	switch l := x.AsLiteral().(type) {
	case types.Int:
		return float64(l), true
	case types.Uint:
		return float64(l), true
	case types.Double:
		return float64(l), true
	}
	return 0, false
}
