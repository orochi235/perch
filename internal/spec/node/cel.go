package node

import (
	"strconv"
	"strings"

	"cel.dev/cel-go/cel"
	celast "cel.dev/cel-go/common/ast"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/parser/gen"
	"github.com/antlr4-go/antlr/v4"
	"gopkg.in/yaml.v3"
)

var celParser = newCELParser()

func newCELParser() *cel.Env {
	e, err := cel.NewEnv()
	if err != nil {
		panic("node: cel.NewEnv: " + err.Error())
	}
	return e
}

// ParseCEL parses src without resolving its names. !!x keeps both operators, as
// !(!x) does, so that a caller can check the type of what they negate.
func ParseCEL(src string) (celast.Expr, error) {
	x, err := parseCEL(src)
	if err != nil {
		return nil, err
	}
	if spelled, ok := splitNegations(src); ok {
		return parseCEL(spelled)
	}
	return x, nil
}

func parseCEL(src string) (celast.Expr, error) {
	parsed, iss := celParser.Parse(src)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}
	return parsed.NativeRep().Expr(), nil
}

// splitNegations writes each even run of ! or - in src as !(!x), and reports
// whether there was one. cel-go parses !!x to a bare x, dropping the operators,
// but keeps one operator of an odd run. src must already parse.
func splitNegations(src string) (string, bool) {
	runes := []rune(src)
	var toks []antlr.Token
	for _, t := range gen.NewCELLexer(antlr.NewInputStream(src)).GetAllTokens() {
		if t.GetChannel() == antlr.TokenDefaultChannel {
			toks = append(toks, t)
		}
	}
	after := make([]string, len(toks)) // the parentheses to add behind each token
	found := false
	for i := 0; i < len(toks); i++ {
		op := toks[i].GetTokenType()
		if op != gen.CELLexerEXCLAM && op != gen.CELLexerMINUS || i > 0 && endsOperand(toks[i-1]) {
			continue
		}
		end := i + 1
		for toks[end].GetTokenType() == op {
			end++
		}
		if (end-i)%2 == 0 {
			after[i] += "("
			after[memberEnd(toks, end)-1] += ")"
			found = true
		}
		i = end - 1
	}
	if !found {
		return src, false
	}
	var b strings.Builder
	at := 0
	for i, t := range toks {
		b.WriteString(string(runes[at : t.GetStop()+1]))
		b.WriteString(after[i])
		at = t.GetStop() + 1
	}
	b.WriteString(string(runes[at:]))
	return b.String(), true
}

// endsOperand is whether an operand can end at t, which makes a - behind it a
// subtraction.
func endsOperand(t antlr.Token) bool {
	switch t.GetTokenType() {
	case gen.CELLexerRPAREN, gen.CELLexerRPRACKET, gen.CELLexerRBRACE,
		gen.CELLexerIDENTIFIER, gen.CELLexerESC_IDENTIFIER,
		gen.CELLexerCEL_TRUE, gen.CELLexerCEL_FALSE, gen.CELLexerNUL,
		gen.CELLexerNUM_INT, gen.CELLexerNUM_UINT, gen.CELLexerNUM_FLOAT,
		gen.CELLexerSTRING, gen.CELLexerBYTES:
		return true
	}
	return false
}

// memberEnd is the index just past the operand starting at toks[i]: a name,
// literal or bracketed group, with every selection, call and index on it.
func memberEnd(toks []antlr.Token, i int) int {
	if toks[i].GetTokenType() == gen.CELLexerMINUS { // the sign of a number: !!-3
		i++
	}
	for depth := 0; i < len(toks); i++ {
		switch t := toks[i].GetTokenType(); t {
		case gen.CELLexerLPAREN, gen.CELLexerLBRACKET, gen.CELLexerLBRACE:
			depth++
		case gen.CELLexerRPAREN, gen.CELLexerRPRACKET, gen.CELLexerRBRACE:
			if depth == 0 {
				return i
			}
			depth--
		default:
			if depth == 0 && t != gen.CELLexerDOT && !endsOperand(toks[i]) {
				return i
			}
		}
	}
	return i
}

// LiteralNumber is the number n writes out, in any spelling YAML or CEL has for
// one: 2, " 2 ", +2, 0x2, 0o2, 1_2, 2u, (2). It is false for an expression that
// has to be evaluated.
func LiteralNumber(n *yaml.Node) (float64, bool) {
	if f, ok := literalNumber(n.Value); ok {
		return f, true
	}
	// Quoted, a spelling only YAML has is not a number.
	if tag := n.ShortTag(); tag != "!!int" && tag != "!!float" {
		return 0, false
	}
	var f float64
	err := n.Decode(&f)
	return f, err == nil
}

// LiteralBool is the true or false that src writes out, however it is spaced,
// parenthesized or commented. It is false for ok when src has to be evaluated.
func LiteralBool(src string) (value, ok bool) {
	b, ok := literal(src).(types.Bool)
	return bool(b), ok
}

// literal is the CEL literal src writes out, or nil when it is anything else.
func literal(src string) ref.Val {
	x, err := ParseCEL(src)
	if err != nil || x.Kind() != celast.LiteralKind {
		return nil
	}
	return x.AsLiteral()
}

func literalNumber(src string) (float64, bool) {
	if f, err := strconv.ParseFloat(strings.TrimSpace(src), 64); err == nil {
		return f, true
	}
	switch l := literal(src).(type) {
	case types.Int:
		return float64(l), true
	case types.Uint:
		return float64(l), true
	case types.Double:
		return float64(l), true
	}
	return 0, false
}
