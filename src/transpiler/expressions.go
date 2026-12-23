package transpiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
)

func (t *transpiler) transpileExpr(expr ast.Expression, indent string) (string, error) {
	switch e := expr.(type) {
	case *ast.Identifier:
		return t.transpileIdentifier(e), nil
	case *ast.IntegerLiteral:
		return strconv.FormatInt(e.Value, 10), nil
	case *ast.FloatLiteral:
		return formatJSFloat(e.Value), nil
	case *ast.Boolean:
		if e.Value {
			return "true", nil
		}
		return "false", nil
	case *ast.NullLiteral:
		return "null", nil
	case *ast.StringLiteral:
		return transpileString(e.Value)
	case *ast.PrefixExpression:
		return t.transpilePrefixExpr(e, indent)
	case *ast.InfixExpression:
		return t.transpileInfixExpr(e, indent)
	case *ast.IfExpression:
		body, err := t.transpileIfReturn(e, indent+indentStep)
		if err != nil {
			return "", err
		}
		return wrapIIFE(body, indent, false), nil
	case *ast.WhileExpression:
		body, err := t.transpileWhileStmt(e, indent+indentStep)
		if err != nil {
			return "", err
		}
		return wrapIIFE(body, indent, true), nil
	case *ast.ForExpression:
		body, err := t.transpileForStmt(e, indent+indentStep)
		if err != nil {
			return "", err
		}
		return wrapIIFE(body, indent, true), nil
	case *ast.FunctionLiteral:
		return t.transpileFunctionLiteral(e, indent)
	case *ast.CallExpression:
		return t.transpileCallExpr(e, indent)
	case *ast.ArrayLiteral:
		return t.transpileArrayLiteral(e, indent)
	case *ast.IndexExpression:
		return t.transpileIndexExpr(e, indent)
	case *ast.HashLiteral:
		return t.transpileHashLiteral(e, indent)
	case *ast.AssignExpression:
		return t.transpileAssignExpr(e, indent, true)
	case *ast.CompoundAssignExpression:
		return t.transpileCompoundAssignExpr(e, indent, true)
	default:
		return "", fmt.Errorf("transpiler: unsupported expression type %T", expr)
	}
}

func (t *transpiler) transpileIdentifier(n *ast.Identifier) string {
	if !t.isShadowed(n.Value) {
		if n.Value == "көрсөтүү" {
			return "console.log"
		}
		if helper, ok := builtinHelpers[n.Value]; ok {
			t.useHelper(helper)
			return helper
		}
	}
	return n.Value
}

func (t *transpiler) transpilePrefixExpr(n *ast.PrefixExpression, indent string) (string, error) {
	if n.Right == nil {
		return "", fmt.Errorf("transpiler: prefix expression %q missing operand", n.Operator)
	}
	right, err := t.transpileExpr(n.Right, indent)
	if err != nil {
		return "", err
	}

	switch n.Operator {
	case "-":
		return fmt.Sprintf("(-%s)", right), nil
	case "!":
		return fmt.Sprintf("(!%s)", t.wrapTruthy(n.Right, right)), nil
	default:
		return "", fmt.Errorf("transpiler: unsupported prefix operator %q", n.Operator)
	}
}

func (t *transpiler) transpileDivision(left, right string, lk, rk exprKind) string {
	if lk == kindFloat || rk == kindFloat {
		return fmt.Sprintf("(%s / %s)", left, right)
	}
	if lk == kindInt && rk == kindInt {
		return fmt.Sprintf("Math.trunc(%s / %s)", left, right)
	}
	t.useHelper("__alipp_div")
	return fmt.Sprintf("__alipp_div(%s, %s)", left, right)
}

func (t *transpiler) transpileInfixExpr(n *ast.InfixExpression, indent string) (string, error) {
	if n.Left == nil || n.Right == nil {
		return "", fmt.Errorf("transpiler: infix expression %q missing operand", n.Operator)
	}

	lk := t.inferKind(n.Left)
	rk := t.inferKind(n.Right)

	left, err := t.transpileExpr(n.Left, indent)
	if err != nil {
		return "", err
	}
	right, err := t.transpileExpr(n.Right, indent)
	if err != nil {
		return "", err
	}

	switch n.Operator {
	case "==":
		return fmt.Sprintf("(%s === %s)", left, right), nil
	case "!=":
		return fmt.Sprintf("(%s !== %s)", left, right), nil
	case "/":
		return t.transpileDivision(left, right, lk, rk), nil
	case "&&", "||":
		left = t.wrapTruthy(n.Left, left)
		right = t.wrapTruthy(n.Right, right)
		return fmt.Sprintf("(%s %s %s)", left, n.Operator, right), nil
	case "+", "-", "*", "%", "<", ">", "<=", ">=":
		return fmt.Sprintf("(%s %s %s)", left, n.Operator, right), nil
	default:
		return "", fmt.Errorf("transpiler: unsupported infix operator %q", n.Operator)
	}
}

type assignTarget struct {
	lhs       string
	identName string
	indexLeft string
	indexKey  string
	trivial   bool
}

func (t *transpiler) transpileAssignTarget(target ast.Expression, indent string, kind string) (assignTarget, error) {
	switch tgt := target.(type) {
	case *ast.Identifier:
		return assignTarget{
			lhs:       tgt.Value,
			identName: tgt.Value,
			trivial:   true,
		}, nil
	case *ast.IndexExpression:
		if tgt.Left == nil || tgt.Index == nil {
			return assignTarget{}, fmt.Errorf("transpiler: incomplete index %s target", kind)
		}
		left, err := t.transpileExpr(tgt.Left, indent)
		if err != nil {
			return assignTarget{}, err
		}
		idx, err := t.transpileExpr(tgt.Index, indent)
		if err != nil {
			return assignTarget{}, err
		}
		return assignTarget{
			lhs:       fmt.Sprintf("%s[%s]", left, idx),
			indexLeft: left,
			indexKey:  idx,
			trivial:   isTrivialExpr(tgt.Left) && isTrivialExpr(tgt.Index),
		}, nil
	default:
		return assignTarget{}, fmt.Errorf("transpiler: invalid %s target %T", kind, target)
	}
}

func (t *transpiler) transpileAssignExpr(n *ast.AssignExpression, indent string, parenthesize bool) (string, error) {
	if n.Target == nil || n.Value == nil {
		return "", fmt.Errorf("transpiler: incomplete assignment expression")
	}

	target, err := t.transpileAssignTarget(n.Target, indent, "assignment")
	if err != nil {
		return "", err
	}

	valStr, err := t.transpileExpr(n.Value, indent)
	if err != nil {
		return "", err
	}

	if target.identName != "" {
		t.recordAssignment(target.identName, t.inferKind(n.Value))
	}

	return wrapParenIf(fmt.Sprintf("%s = %s", target.lhs, valStr), parenthesize), nil
}

func (t *transpiler) transpileCompoundAssignExpr(n *ast.CompoundAssignExpression, indent string, parenthesize bool) (string, error) {
	if n.Target == nil || n.Value == nil {
		return "", fmt.Errorf("transpiler: incomplete compound assignment expression")
	}
	switch n.Operator {
	case "+=", "-=", "*=", "/=", "%=":
	default:
		return "", fmt.Errorf("transpiler: unsupported compound assignment operator %q", n.Operator)
	}

	lk := t.inferKind(n.Target)
	rk := t.inferKind(n.Value)
	resKind := t.inferCompoundAssignKind(n.Target, n.Operator, n.Value)

	target, err := t.transpileAssignTarget(n.Target, indent, "compound assignment")
	if err != nil {
		return "", err
	}

	valStr, err := t.transpileExpr(n.Value, indent)
	if err != nil {
		return "", err
	}

	if target.identName != "" {
		t.recordAssignment(target.identName, resKind)
	}

	if n.Operator != "/=" || lk == kindFloat || rk == kindFloat {
		return wrapParenIf(fmt.Sprintf("%s %s %s", target.lhs, n.Operator, valStr), parenthesize), nil
	}

	if target.trivial {
		divExpr := t.transpileDivision(target.lhs, valStr, lk, rk)
		return wrapParenIf(fmt.Sprintf("%s = %s", target.lhs, divExpr), parenthesize), nil
	}

	divExpr := t.transpileDivision("__t[__k]", valStr, lk, rk)
	return fmt.Sprintf("(() => { const __t = %s, __k = %s; return __t[__k] = %s; })()", target.indexLeft, target.indexKey, divExpr), nil
}

func (t *transpiler) transpileFunctionLiteral(n *ast.FunctionLiteral, indent string) (string, error) {
	if n.Body == nil {
		return "", fmt.Errorf("transpiler: function literal missing body")
	}

	params := make([]string, 0, len(n.Parameters))
	t.pushScope()
	defer t.popScope()

	if n.Name != "" {
		t.declare(n.Name, kindUnknown)
	}
	for _, p := range n.Parameters {
		if p == nil {
			return "", fmt.Errorf("transpiler: nil function parameter")
		}
		params = append(params, p.Value)
		t.declare(p.Value, kindUnknown)
	}

	body, err := t.transpileBlockInCurrentScope(n.Body, indent+indentStep, true)
	if err != nil {
		return "", err
	}

	var header strings.Builder
	header.WriteString("function")
	if n.Name != "" {
		header.WriteString(" ")
		header.WriteString(n.Name)
	}
	header.WriteString("(")
	header.WriteString(strings.Join(params, ", "))
	header.WriteString(") ")
	header.WriteString(formatBracedBlock(body, indent))

	return header.String(), nil
}

func (t *transpiler) transpileExprList(exprs []ast.Expression, indent string, itemKind string) ([]string, error) {
	out := make([]string, 0, len(exprs))
	for _, expr := range exprs {
		if expr == nil {
			return nil, fmt.Errorf("transpiler: nil %s", itemKind)
		}
		s, err := t.transpileExpr(expr, indent)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (t *transpiler) transpileCallExpr(n *ast.CallExpression, indent string) (string, error) {
	if n.Function == nil {
		return "", fmt.Errorf("transpiler: call expression missing callee")
	}

	if fnIdent, ok := n.Function.(*ast.Identifier); ok && !t.isShadowed(fnIdent.Value) && fnIdent.Value == "түрү" && len(n.Arguments) == 1 && n.Arguments[0] != nil {
		if t.inferKind(n.Arguments[0]) == kindFloat {
			return `"БӨЛЧӨК_САН"`, nil
		}
	}

	callee, err := t.transpileExpr(n.Function, indent)
	if err != nil {
		return "", err
	}
	_, isFn := n.Function.(*ast.FunctionLiteral)
	callee = wrapParenIf(callee, isFn)

	args, err := t.transpileExprList(n.Arguments, indent, "call argument")
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s(%s)", callee, strings.Join(args, ", ")), nil
}

func (t *transpiler) transpileArrayLiteral(n *ast.ArrayLiteral, indent string) (string, error) {
	elems, err := t.transpileExprList(n.Elements, indent, "array element")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[%s]", strings.Join(elems, ", ")), nil
}

func (t *transpiler) transpileIndexExpr(n *ast.IndexExpression, indent string) (string, error) {
	if n.Left == nil || n.Index == nil {
		return "", fmt.Errorf("transpiler: incomplete index expression")
	}
	leftKind := t.inferKind(n.Left)
	left, err := t.transpileExpr(n.Left, indent)
	if err != nil {
		return "", err
	}
	idx, err := t.transpileExpr(n.Index, indent)
	if err != nil {
		return "", err
	}
	if leftKind == kindArray || leftKind == kindHash {
		return fmt.Sprintf("(%s[%s] ?? null)", left, idx), nil
	}
	t.useHelper("__alipp_index")
	return fmt.Sprintf("__alipp_index(%s, %s)", left, idx), nil
}

func (t *transpiler) transpileHashLiteral(n *ast.HashLiteral, indent string) (string, error) {
	pairs := make([]string, 0, len(n.Pairs))
	for _, pair := range n.Pairs {
		if pair.Key == nil || pair.Value == nil {
			return "", fmt.Errorf("transpiler: incomplete hash pair")
		}
		keyStr, err := t.transpileExpr(pair.Key, indent)
		if err != nil {
			return "", err
		}
		valStr, err := t.transpileExpr(pair.Value, indent)
		if err != nil {
			return "", err
		}

		switch k := pair.Key.(type) {
		case *ast.StringLiteral, *ast.IntegerLiteral:
			pairs = append(pairs, fmt.Sprintf("%s: %s", keyStr, valStr))
		case *ast.FloatLiteral:
			if !math.IsNaN(k.Value) && !math.IsInf(k.Value, 0) && k.Value >= 0 {
				pairs = append(pairs, fmt.Sprintf("%s: %s", keyStr, valStr))
			} else {
				pairs = append(pairs, fmt.Sprintf("[%s]: %s", keyStr, valStr))
			}
		default:
			pairs = append(pairs, fmt.Sprintf("[%s]: %s", keyStr, valStr))
		}
	}
	return fmt.Sprintf("{%s}", strings.Join(pairs, ", ")), nil
}

func transpileString(s string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", err
	}
	res := strings.TrimSuffix(buf.String(), "\n")
	res = strings.ReplaceAll(res, "\u2028", `\u2028`)
	res = strings.ReplaceAll(res, "\u2029", `\u2029`)
	return res, nil
}

func formatJSFloat(v float64) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "Infinity"
	}
	if math.IsInf(v, -1) {
		return "-Infinity"
	}
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

func (t *transpiler) wrapTruthy(expr ast.Expression, code string) string {
	if t.isKnownBoolean(expr) {
		return code
	}
	t.useHelper("__alipp_truthy")
	return fmt.Sprintf("__alipp_truthy(%s)", code)
}

func (t *transpiler) transpileCondition(expr ast.Expression, indent string) (string, error) {
	s, err := t.transpileExpr(expr, indent)
	if err != nil {
		return "", err
	}
	return t.wrapTruthy(expr, s), nil
}

func wrapParenIf(s string, wrap bool) string {
	if wrap {
		return "(" + s + ")"
	}
	return s
}
