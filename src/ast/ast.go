package ast

import "strings"

// Node is the base interface implemented by every AST node.
type Node interface {
	TokenLiteral() string
	String() string
}

// Statement represents an executable statement node in the AST.
type Statement interface {
	Node
	statementNode()
}

// Expression represents a value-producing expression node in the AST.
type Expression interface {
	Node
	expressionNode()
}

// Program is the root node of every AST produced by the parser.
type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 && p.Statements[0] != nil {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out strings.Builder

	for _, s := range p.Statements {
		if s != nil {
			out.WriteString(s.String())
		}
	}

	return out.String()
}

// Compile-time interface compliance assertions.
var (
	_ Node       = (*Program)(nil)
	_ Statement  = (*LetStatement)(nil)
	_ Statement  = (*ReturnStatement)(nil)
	_ Statement  = (*ExpressionStatement)(nil)
	_ Statement  = (*BlockStatement)(nil)
	_ Statement  = (*BreakStatement)(nil)
	_ Statement  = (*ContinueStatement)(nil)
	_ Expression = (*Identifier)(nil)
	_ Expression = (*IntegerLiteral)(nil)
	_ Expression = (*FloatLiteral)(nil)
	_ Expression = (*Boolean)(nil)
	_ Expression = (*NullLiteral)(nil)
	_ Expression = (*StringLiteral)(nil)
	_ Expression = (*PrefixExpression)(nil)
	_ Expression = (*InfixExpression)(nil)
	_ Expression = (*IfExpression)(nil)
	_ Expression = (*WhileExpression)(nil)
	_ Expression = (*ForExpression)(nil)
	_ Expression = (*FunctionLiteral)(nil)
	_ Expression = (*CallExpression)(nil)
	_ Expression = (*ArrayLiteral)(nil)
	_ Expression = (*IndexExpression)(nil)
	_ Expression = (*HashLiteral)(nil)
	_ Expression = (*AssignExpression)(nil)
	_ Expression = (*CompoundAssignExpression)(nil)
)
