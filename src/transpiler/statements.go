package transpiler

import (
	"fmt"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
)

func (t *transpiler) transpileStatement(stmt ast.Statement, indent string) (string, error) {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		return t.transpileLetStatement(s, indent)
	case *ast.ReturnStatement:
		return t.transpileReturnStatement(s, indent)
	case *ast.BreakStatement:
		return indent + "break;", nil
	case *ast.ContinueStatement:
		return indent + "continue;", nil
	case *ast.ExpressionStatement:
		return t.transpileExpressionStatement(s, indent)
	case *ast.BlockStatement:
		body, err := t.transpileBlock(s, indent+indentStep, false)
		if err != nil {
			return "", err
		}
		return indent + formatBracedBlock(body, indent), nil
	default:
		return "", fmt.Errorf("transpiler: unsupported statement type %T", stmt)
	}
}

func (t *transpiler) transpileTailReturnStatement(stmt ast.Statement, indent string) ([]string, error) {
	switch s := stmt.(type) {
	case *ast.ReturnStatement:
		line, err := t.transpileReturnStatement(s, indent)
		if err != nil {
			return nil, err
		}
		return []string{line}, nil
	case *ast.BreakStatement:
		return []string{indent + "break;"}, nil
	case *ast.ContinueStatement:
		return []string{indent + "continue;"}, nil
	case *ast.ExpressionStatement:
		if s.Expression == nil {
			return []string{indent + "return null;"}, nil
		}
		switch e := s.Expression.(type) {
		case *ast.IfExpression:
			line, err := t.transpileIfReturn(e, indent)
			if err != nil {
				return nil, err
			}
			return []string{line}, nil
		case *ast.WhileExpression:
			line, err := t.transpileWhileStmt(e, indent)
			if err != nil {
				return nil, err
			}
			return []string{line, indent + "return null;"}, nil
		case *ast.ForExpression:
			line, err := t.transpileForStmt(e, indent)
			if err != nil {
				return nil, err
			}
			return []string{line, indent + "return null;"}, nil
		case *ast.FunctionLiteral:
			if e.Name != "" {
				decl, err := t.transpileNamedFunctionDecl(e, indent)
				if err != nil {
					return nil, err
				}
				return []string{decl, fmt.Sprintf("%sreturn %s;", indent, e.Name)}, nil
			}
			fn, err := t.transpileFunctionLiteral(e, indent)
			if err != nil {
				return nil, err
			}
			return []string{fmt.Sprintf("%sreturn %s;", indent, fn)}, nil
		case *ast.AssignExpression:
			assign, err := t.transpileAssignExpr(e, indent, false)
			if err != nil {
				return nil, err
			}
			return []string{fmt.Sprintf("%sreturn %s;", indent, assign)}, nil
		case *ast.CompoundAssignExpression:
			assign, err := t.transpileCompoundAssignExpr(e, indent, false)
			if err != nil {
				return nil, err
			}
			return []string{fmt.Sprintf("%sreturn %s;", indent, assign)}, nil
		default:
			expr, err := t.transpileExpr(e, indent)
			if err != nil {
				return nil, err
			}
			return []string{fmt.Sprintf("%sreturn %s;", indent, expr)}, nil
		}
	case *ast.LetStatement:
		line, err := t.transpileLetStatement(s, indent)
		if err != nil {
			return nil, err
		}
		return []string{line, indent + "return null;"}, nil
	default:
		line, err := t.transpileStatement(stmt, indent)
		if err != nil {
			return nil, err
		}
		if line != "" {
			return []string{line, indent + "return null;"}, nil
		}
		return []string{indent + "return null;"}, nil
	}
}

func (t *transpiler) transpileLetStatement(n *ast.LetStatement, indent string) (string, error) {
	if n.Name == nil {
		return "", fmt.Errorf("transpiler: let statement missing name")
	}
	if n.Value == nil {
		return "", fmt.Errorf("transpiler: let statement %q missing value", n.Name.Value)
	}

	name := n.Name.Value
	alreadyDeclared := t.isDeclaredInCurrentScope(name)

	if _, isFn := n.Value.(*ast.FunctionLiteral); isFn && !alreadyDeclared {
		t.declare(name, kindUnknown)
	}

	val, err := t.transpileExpr(n.Value, indent)
	if err != nil {
		return "", err
	}

	valKind := t.inferKind(n.Value)
	t.declare(name, valKind)

	if alreadyDeclared {
		return fmt.Sprintf("%s%s = %s;", indent, name, val), nil
	}
	return fmt.Sprintf("%slet %s = %s;", indent, name, val), nil
}

func (t *transpiler) transpileReturnStatement(n *ast.ReturnStatement, indent string) (string, error) {
	if n.ReturnValue == nil {
		return indent + "return;", nil
	}
	val, err := t.transpileExpr(n.ReturnValue, indent)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%sreturn %s;", indent, val), nil
}

func (t *transpiler) transpileExpressionStatement(n *ast.ExpressionStatement, indent string) (string, error) {
	if n.Expression == nil {
		return "", nil
	}

	switch e := n.Expression.(type) {
	case *ast.FunctionLiteral:
		if e.Name != "" {
			return t.transpileNamedFunctionDecl(e, indent)
		}
		fn, err := t.transpileFunctionLiteral(e, indent)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s(%s);", indent, fn), nil
	case *ast.IfExpression:
		return t.transpileIfStmt(e, indent, false, false)
	case *ast.WhileExpression:
		return t.transpileWhileStmt(e, indent)
	case *ast.ForExpression:
		return t.transpileForStmt(e, indent)
	case *ast.AssignExpression:
		assign, err := t.transpileAssignExpr(e, indent, false)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s%s;", indent, assign), nil
	case *ast.CompoundAssignExpression:
		assign, err := t.transpileCompoundAssignExpr(e, indent, false)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s%s;", indent, assign), nil
	case *ast.HashLiteral:
		hash, err := t.transpileHashLiteral(e, indent)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s(%s);", indent, hash), nil
	default:
		expr, err := t.transpileExpr(n.Expression, indent)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s%s;", indent, expr), nil
	}
}

func (t *transpiler) transpileNamedFunctionDecl(n *ast.FunctionLiteral, indent string) (string, error) {
	t.declare(n.Name, kindUnknown)
	fn, err := t.transpileFunctionLiteral(n, indent)
	if err != nil {
		return "", err
	}
	return indent + fn, nil
}

func unwrapElseIf(alt *ast.BlockStatement) (*ast.IfExpression, bool) {
	if alt == nil || len(alt.Statements) != 1 {
		return nil, false
	}
	es, ok := alt.Statements[0].(*ast.ExpressionStatement)
	if !ok || es == nil {
		return nil, false
	}
	nested, ok := es.Expression.(*ast.IfExpression)
	if !ok || nested == nil {
		return nil, false
	}
	return nested, true
}

func (t *transpiler) transpileIfReturn(n *ast.IfExpression, indent string) (string, error) {
	return t.transpileIfStmt(n, indent, true, false)
}

func (t *transpiler) transpileIfStmt(n *ast.IfExpression, indent string, returning bool, isElseIf bool) (string, error) {
	if n.Condition == nil || n.Consequence == nil {
		return "", fmt.Errorf("transpiler: incomplete if expression")
	}

	cond, err := t.transpileCondition(n.Condition, indent)
	if err != nil {
		return "", err
	}

	conseq, err := t.transpileBlock(n.Consequence, indent+indentStep, returning)
	if err != nil {
		return "", err
	}

	var out strings.Builder
	if !isElseIf {
		out.WriteString(indent)
	}
	out.WriteString("if (")
	out.WriteString(cond)
	out.WriteString(") ")
	out.WriteString(formatBracedBlock(conseq, indent))

	if n.Alternative != nil {
		if nested, ok := unwrapElseIf(n.Alternative); ok {
			out.WriteString(" else ")
			nestedStr, err := t.transpileIfStmt(nested, indent, returning, true)
			if err != nil {
				return "", err
			}
			out.WriteString(nestedStr)
		} else {
			alt, err := t.transpileBlock(n.Alternative, indent+indentStep, returning)
			if err != nil {
				return "", err
			}
			out.WriteString(" else ")
			out.WriteString(formatBracedBlock(alt, indent))
		}
	} else if returning {
		out.WriteString("\n")
		out.WriteString(indent)
		out.WriteString("return null;")
	}

	return out.String(), nil
}

func (t *transpiler) transpileWhileStmt(n *ast.WhileExpression, indent string) (string, error) {
	if n.Condition == nil || n.Body == nil {
		return "", fmt.Errorf("transpiler: incomplete while expression")
	}

	t.widenLoopMutations(n.Body)

	cond, err := t.transpileCondition(n.Condition, indent)
	if err != nil {
		return "", err
	}

	body, err := t.transpileBlock(n.Body, indent+indentStep, false)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%swhile (%s) %s", indent, cond, formatBracedBlock(body, indent)), nil
}

func (t *transpiler) transpileForClause(stmt ast.Statement) (string, error) {
	if stmt == nil {
		return "", nil
	}
	clause, err := t.transpileStatement(stmt, "")
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(clause, ";"), nil
}

func (t *transpiler) transpileForStmt(n *ast.ForExpression, indent string) (string, error) {
	if n.Body == nil {
		return "", fmt.Errorf("transpiler: incomplete for expression")
	}

	t.pushScope()
	defer t.popScope()

	initStr, err := t.transpileForClause(n.Init)
	if err != nil {
		return "", err
	}

	t.widenLoopMutations(n.Post, n.Body)

	var condStr string
	if n.Condition != nil {
		condStr, err = t.transpileCondition(n.Condition, indent)
		if err != nil {
			return "", err
		}
	}

	postStr, err := t.transpileForClause(n.Post)
	if err != nil {
		return "", err
	}

	body, err := t.transpileBlock(n.Body, indent+indentStep, false)
	if err != nil {
		return "", err
	}

	var header strings.Builder
	header.WriteString(initStr)
	header.WriteString(";")
	if condStr != "" {
		header.WriteString(" ")
		header.WriteString(condStr)
	}
	header.WriteString(";")
	if postStr != "" {
		header.WriteString(" ")
		header.WriteString(postStr)
	}

	return fmt.Sprintf("%sfor (%s) %s", indent, header.String(), formatBracedBlock(body, indent)), nil
}

func wrapIIFE(body, indent string, appendReturnNull bool) string {
	if appendReturnNull {
		return fmt.Sprintf("(() => {\n%s\n%s%sreturn null;\n%s})()", body, indent, indentStep, indent)
	}
	return fmt.Sprintf("(() => {\n%s\n%s})()", body, indent)
}
