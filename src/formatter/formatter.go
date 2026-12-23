package formatter

import (
	"fmt"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/parser"
)

// Indent is the canonical single-level indentation string (4 spaces).
const Indent = "    "

// Format lexes, parses, and formats alipp source code into canonical style.
//
// Format is AST-based and does not preserve comments or blank lines.
// If the input contains syntax errors, Format returns an error listing all
// parser diagnostics.
func Format(source string) (string, error) {
	l := lexer.New(source)
	p := parser.NewParser(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return "", fmt.Errorf("parse errors:\n%s", strings.Join(p.Errors(), "\n"))
	}
	return FormatProgram(program), nil
}

// FormatProgram formats an already-parsed AST program into canonical alipp
// source code. It returns "" if program is nil or contains no non-nil
// statements; otherwise it separates statements with "\n" and ends with a
// single trailing "\n".
func FormatProgram(program *ast.Program) string {
	if program == nil || len(program.Statements) == 0 {
		return ""
	}

	parts := formatStatements(program.Statements, 0)
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "\n") + "\n"
}

type formatter struct {
	buf strings.Builder
}

func isEmptyStatement(stmt ast.Statement) bool {
	if stmt == nil {
		return true
	}
	es, ok := stmt.(*ast.ExpressionStatement)
	return ok && es.Expression == nil
}

func formatStatements(stmts []ast.Statement, depth int) []string {
	var parts []string
	for _, stmt := range stmts {
		if formatted := formatStatementString(stmt, depth, false, true); formatted != "" {
			parts = append(parts, formatted)
		}
	}
	return parts
}

func formatStatementString(stmt ast.Statement, depth int, omitSemicolon bool, withIndent bool) string {
	if isEmptyStatement(stmt) {
		return ""
	}
	var f formatter
	f.formatStatement(stmt, depth, omitSemicolon, withIndent)
	return f.buf.String()
}

func (f *formatter) writeIndent(depth int) {
	for i := 0; i < depth; i++ {
		f.buf.WriteString(Indent)
	}
}

func (f *formatter) formatStatement(stmt ast.Statement, depth int, omitSemicolon bool, withIndent bool) {
	if isEmptyStatement(stmt) {
		return
	}
	if withIndent {
		f.writeIndent(depth)
	}

	emitSemi := !omitSemicolon
	switch s := stmt.(type) {
	case *ast.LetStatement:
		f.buf.WriteString("сакта ")
		if s.Name != nil {
			f.buf.WriteString(s.Name.Value)
		}
		f.buf.WriteString(" = ")
		f.formatExpression(s.Value, depth)

	case *ast.ReturnStatement:
		f.buf.WriteString("кайтар")
		if s.ReturnValue != nil {
			f.buf.WriteByte(' ')
			f.formatExpression(s.ReturnValue, depth)
		}

	case *ast.BreakStatement:
		f.buf.WriteString("токтот")

	case *ast.ContinueStatement:
		f.buf.WriteString("улант")

	case *ast.BlockStatement:
		f.formatBlock(s, depth)
		emitSemi = false

	case *ast.ExpressionStatement:
		f.formatExpression(s.Expression, depth)
		emitSemi = emitSemi && needsTrailingSemicolon(s.Expression)

	default:
		emitSemi = false
	}

	if emitSemi {
		f.buf.WriteByte(';')
	}
}

func needsTrailingSemicolon(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.IfExpression, *ast.WhileExpression, *ast.ForExpression:
		return false
	case *ast.FunctionLiteral:
		return e.Name == ""
	default:
		return true
	}
}

func (f *formatter) formatBlock(block *ast.BlockStatement, depth int) {
	if block == nil || len(block.Statements) == 0 {
		f.buf.WriteString("{}")
		return
	}

	parts := formatStatements(block.Statements, depth+1)
	if len(parts) == 0 {
		f.buf.WriteString("{}")
		return
	}

	f.buf.WriteString("{\n")
	f.buf.WriteString(strings.Join(parts, "\n"))
	f.buf.WriteByte('\n')
	f.writeIndent(depth)
	f.buf.WriteByte('}')
}

func (f *formatter) formatIf(e *ast.IfExpression, depth int) {
	f.buf.WriteString("эгер (")
	f.formatExpression(e.Condition, depth)
	f.buf.WriteString(") ")
	f.formatBlock(e.Consequence, depth)

	if e.Alternative != nil {
		f.buf.WriteString(" же ")
		if nested, ok := unwrapElseIf(e.Alternative); ok {
			f.formatIf(nested, depth)
		} else {
			f.formatBlock(e.Alternative, depth)
		}
	}
}

func (f *formatter) formatWhile(e *ast.WhileExpression, depth int) {
	f.buf.WriteString("кайтала (")
	f.formatExpression(e.Condition, depth)
	f.buf.WriteString(") ")
	f.formatBlock(e.Body, depth)
}

func (f *formatter) formatFor(e *ast.ForExpression, depth int) {
	f.buf.WriteString("үчүн (")
	f.formatStatement(e.Init, depth, true, false)
	f.buf.WriteString("; ")
	f.formatExpression(e.Condition, depth)
	f.buf.WriteString("; ")
	f.formatStatement(e.Post, depth, true, false)
	f.buf.WriteString(") ")
	f.formatBlock(e.Body, depth)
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
