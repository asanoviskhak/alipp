package formatter

import (
	"strconv"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
)

// Precedence levels mirroring src/parser/parser.go.
const (
	precLowest      = iota + 1
	precAssign      // = += -= *= /= %= (right-associative)
	precOr          // ||
	precAnd         // &&
	precEquals      // == !=
	precLessGreater // < > <= >=
	precSum         // + -
	precProduct     // * / %
	precPrefix      // -X or !X
	precCall        // fn(x)
	precIndex       // arr[i]
	precPrimary     // identifiers, literals, arrays, hashes
)

func (f *formatter) formatExpression(expr ast.Expression, depth int) {
	if expr == nil {
		return
	}

	switch e := expr.(type) {
	case *ast.Identifier:
		f.buf.WriteString(e.Value)

	case *ast.IntegerLiteral:
		if e.Token.Literal != "" {
			f.buf.WriteString(e.Token.Literal)
		} else {
			f.buf.WriteString(strconv.FormatInt(e.Value, 10))
		}

	case *ast.FloatLiteral:
		if e.Token.Literal != "" {
			f.buf.WriteString(e.Token.Literal)
		} else {
			s := strconv.FormatFloat(e.Value, 'f', -1, 64)
			if !strings.Contains(s, ".") {
				s += ".0"
			}
			f.buf.WriteString(s)
		}

	case *ast.Boolean:
		if e.Value {
			f.buf.WriteString("туура")
		} else {
			f.buf.WriteString("ката")
		}

	case *ast.NullLiteral:
		f.buf.WriteString("бош")

	case *ast.StringLiteral:
		f.buf.WriteString(quoteString(e.Value))

	case *ast.ArrayLiteral:
		f.formatArray(e, depth)

	case *ast.HashLiteral:
		f.formatHash(e, depth)

	case *ast.PrefixExpression:
		f.formatPrefix(e, depth)

	case *ast.InfixExpression:
		f.formatInfix(e, depth)

	case *ast.AssignExpression:
		f.formatAssign(e, depth)

	case *ast.CompoundAssignExpression:
		f.formatCompoundAssign(e, depth)

	case *ast.CallExpression:
		f.formatCall(e, depth)

	case *ast.IndexExpression:
		f.formatIndex(e, depth)

	case *ast.FunctionLiteral:
		f.formatFunction(e, depth)

	case *ast.IfExpression:
		f.formatIf(e, depth)

	case *ast.WhileExpression:
		f.formatWhile(e, depth)

	case *ast.ForExpression:
		f.formatFor(e, depth)
	}
}

func (f *formatter) formatArray(e *ast.ArrayLiteral, depth int) {
	f.buf.WriteByte('[')
	f.formatExprList(e.Elements, depth)
	f.buf.WriteByte(']')
}

func (f *formatter) formatHash(e *ast.HashLiteral, depth int) {
	f.buf.WriteByte('{')
	for i, pair := range e.Pairs {
		if i > 0 {
			f.buf.WriteString(", ")
		}
		f.formatExpression(pair.Key, depth)
		f.buf.WriteString(": ")
		f.formatExpression(pair.Value, depth)
	}
	f.buf.WriteByte('}')
}

func (f *formatter) formatPrefix(e *ast.PrefixExpression, depth int) {
	f.buf.WriteString(e.Operator)
	f.formatChild(e.Right, depth, exprPrecedence(e.Right) < precPrefix)
}

func (f *formatter) formatInfix(e *ast.InfixExpression, depth int) {
	opPrec := infixPrecedence(e.Operator)
	f.formatChild(e.Left, depth, exprPrecedence(e.Left) < opPrec)
	f.buf.WriteByte(' ')
	f.buf.WriteString(e.Operator)
	f.buf.WriteByte(' ')
	f.formatChild(e.Right, depth, exprPrecedence(e.Right) <= opPrec)
}

func (f *formatter) formatAssign(e *ast.AssignExpression, depth int) {
	f.formatAssignment(e.Target, "=", e.Value, depth)
}

func (f *formatter) formatCompoundAssign(e *ast.CompoundAssignExpression, depth int) {
	op := e.Operator
	if op == "" {
		op = e.Token.Literal
	}
	f.formatAssignment(e.Target, op, e.Value, depth)
}

func (f *formatter) formatAssignment(target ast.Expression, op string, value ast.Expression, depth int) {
	f.formatChild(target, depth, exprPrecedence(target) <= precAssign)
	f.buf.WriteByte(' ')
	f.buf.WriteString(op)
	f.buf.WriteByte(' ')
	f.formatExpression(value, depth)
}

func (f *formatter) formatCall(e *ast.CallExpression, depth int) {
	f.formatReceiver(e.Function, depth)
	f.buf.WriteByte('(')
	f.formatExprList(e.Arguments, depth)
	f.buf.WriteByte(')')
}

func (f *formatter) formatIndex(e *ast.IndexExpression, depth int) {
	f.formatReceiver(e.Left, depth)
	f.buf.WriteByte('[')
	f.formatExpression(e.Index, depth)
	f.buf.WriteByte(']')
}

func (f *formatter) formatFunction(e *ast.FunctionLiteral, depth int) {
	f.buf.WriteString("функ")
	if e.Name != "" {
		f.buf.WriteByte(' ')
		f.buf.WriteString(e.Name)
	}
	f.buf.WriteByte('(')
	first := true
	for _, param := range e.Parameters {
		if param == nil {
			continue
		}
		if !first {
			f.buf.WriteString(", ")
		}
		first = false
		f.buf.WriteString(param.Value)
	}
	f.buf.WriteString(") ")
	f.formatBlock(e.Body, depth)
}

func (f *formatter) formatExprList(exprs []ast.Expression, depth int) {
	for i, expr := range exprs {
		if i > 0 {
			f.buf.WriteString(", ")
		}
		f.formatExpression(expr, depth)
	}
}

func (f *formatter) formatReceiver(expr ast.Expression, depth int) {
	f.formatChild(expr, depth, exprPrecedence(expr) < precCall)
}

func (f *formatter) formatChild(expr ast.Expression, depth int, parenthesize bool) {
	if expr == nil {
		return
	}
	if parenthesize {
		f.buf.WriteByte('(')
		f.formatExpression(expr, depth)
		f.buf.WriteByte(')')
		return
	}
	f.formatExpression(expr, depth)
}

func exprPrecedence(expr ast.Expression) int {
	switch e := expr.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.FloatLiteral,
		*ast.Boolean, *ast.NullLiteral, *ast.StringLiteral,
		*ast.ArrayLiteral, *ast.HashLiteral:
		return precPrimary
	case *ast.IndexExpression:
		return precIndex
	case *ast.CallExpression:
		return precCall
	case *ast.PrefixExpression:
		return precPrefix
	case *ast.InfixExpression:
		return infixPrecedence(e.Operator)
	case *ast.AssignExpression, *ast.CompoundAssignExpression:
		return precAssign
	default:
		return precLowest
	}
}

func infixPrecedence(op string) int {
	switch op {
	case "||":
		return precOr
	case "&&":
		return precAnd
	case "==", "!=":
		return precEquals
	case "<", ">", "<=", ">=":
		return precLessGreater
	case "+", "-":
		return precSum
	case "*", "/", "%":
		return precProduct
	default:
		return precLowest
	}
}

// quoteString encodes s as an alipp string literal, escaping only the five
// escape sequences recognized by lexer.readString: \\, \", \n, \t, and \r.
func quoteString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
