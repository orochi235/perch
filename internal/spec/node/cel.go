package node

import (
	"cel.dev/cel-go/cel"
	celast "cel.dev/cel-go/common/ast"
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
