package transpiler

import (
	"fmt"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
)

const indentStep = "  "

type transpiler struct {
	usedHelpers map[string]bool
	scopes      []map[string]varInfo
}

// Transpile compiles an Alipp AST Program into executable JavaScript source code.
func Transpile(program *ast.Program) (string, error) {
	if program == nil {
		return "", fmt.Errorf("transpiler: program is nil")
	}
	if len(program.Statements) == 0 {
		return "", nil
	}

	t := &transpiler{
		usedHelpers: make(map[string]bool),
	}
	return t.transpileProgram(program)
}

func (t *transpiler) transpileProgram(program *ast.Program) (string, error) {
	t.pushScope()
	defer t.popScope()

	stmts := make([]string, 0, len(program.Statements))
	for _, stmt := range program.Statements {
		if stmt == nil {
			continue
		}
		s, err := t.transpileStatement(stmt, "")
		if err != nil {
			return "", err
		}
		if s != "" {
			stmts = append(stmts, s)
		}
	}

	if len(stmts) == 0 {
		return "", nil
	}

	var out strings.Builder
	if helpers := t.emitHelpers(); helpers != "" {
		out.WriteString(helpers)
		out.WriteString("\n\n")
	}
	out.WriteString(strings.Join(stmts, "\n"))
	out.WriteString("\n")
	return out.String(), nil
}

func (t *transpiler) pushScope() {
	t.scopes = append(t.scopes, make(map[string]varInfo))
}

func (t *transpiler) popScope() {
	if len(t.scopes) > 0 {
		t.scopes = t.scopes[:len(t.scopes)-1]
	}
}

func (t *transpiler) declare(name string, kind exprKind) {
	if len(t.scopes) > 0 {
		depth := len(t.scopes) - 1
		t.scopes[depth][name] = varInfo{kind: kind, depth: depth}
	}
}

func (t *transpiler) isDeclaredInCurrentScope(name string) bool {
	if len(t.scopes) == 0 {
		return false
	}
	_, ok := t.scopes[len(t.scopes)-1][name]
	return ok
}

func (t *transpiler) lookupVar(name string) (varInfo, int, bool) {
	for i := len(t.scopes) - 1; i >= 0; i-- {
		if info, ok := t.scopes[i][name]; ok {
			return info, i, true
		}
	}
	return varInfo{}, -1, false
}

func (t *transpiler) isShadowed(name string) bool {
	_, _, ok := t.lookupVar(name)
	return ok
}

func (t *transpiler) lookupKind(name string) exprKind {
	info, _, ok := t.lookupVar(name)
	if !ok {
		return kindUnknown
	}
	return info.kind
}

func (t *transpiler) transpileBlock(block *ast.BlockStatement, indent string, returning bool) (string, error) {
	t.pushScope()
	defer t.popScope()
	return t.transpileBlockInCurrentScope(block, indent, returning)
}

func nonNilStatements(block *ast.BlockStatement) []ast.Statement {
	if block == nil {
		return nil
	}
	stmts := make([]ast.Statement, 0, len(block.Statements))
	for _, s := range block.Statements {
		if s != nil {
			stmts = append(stmts, s)
		}
	}
	return stmts
}

func (t *transpiler) transpileBlockInCurrentScope(block *ast.BlockStatement, indent string, returning bool) (string, error) {
	stmts := nonNilStatements(block)
	if len(stmts) == 0 {
		if returning {
			return indent + "return null;", nil
		}
		return "", nil
	}

	lines := make([]string, 0, len(stmts))
	for i, stmt := range stmts {
		isLast := i == len(stmts)-1
		if !returning || !isLast {
			line, err := t.transpileStatement(stmt, indent)
			if err != nil {
				return "", err
			}
			if line != "" {
				lines = append(lines, line)
			}
			continue
		}

		tailLines, err := t.transpileTailReturnStatement(stmt, indent)
		if err != nil {
			return "", err
		}
		lines = append(lines, tailLines...)
	}

	return strings.Join(lines, "\n"), nil
}

func formatBracedBlock(body, indent string) string {
	if body == "" {
		return "{}"
	}
	return fmt.Sprintf("{\n%s\n%s}", body, indent)
}
