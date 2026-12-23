package ast

import (
	"strings"

	"github.com/asanoviskhak/alipp/src/token"
)

func joinExpressions(exprs []Expression) string {
	parts := make([]string, 0, len(exprs))
	for _, expr := range exprs {
		if expr != nil {
			parts = append(parts, expr.String())
		}
	}
	return strings.Join(parts, ", ")
}

// Identifier represents a variable or function name.
type Identifier struct {
	Token token.Token
	Value string
}

func (id *Identifier) expressionNode()      {}
func (id *Identifier) TokenLiteral() string { return id.Token.Literal }
func (id *Identifier) String() string       { return id.Value }

// IntegerLiteral represents a 64-bit integer literal.
type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

// FloatLiteral represents a 64-bit floating-point literal.
type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode()      {}
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FloatLiteral) String() string       { return fl.Token.Literal }

// Boolean represents a boolean literal.
type Boolean struct {
	Token token.Token
	Value bool
}

func (b *Boolean) expressionNode()      {}
func (b *Boolean) TokenLiteral() string { return b.Token.Literal }
func (b *Boolean) String() string       { return b.Token.Literal }

// NullLiteral represents the null literal.
type NullLiteral struct {
	Token token.Token
}

func (nl *NullLiteral) expressionNode()      {}
func (nl *NullLiteral) TokenLiteral() string { return nl.Token.Literal }
func (nl *NullLiteral) String() string       { return nl.Token.Literal }

// StringLiteral represents a string literal.
type StringLiteral struct {
	Token token.Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return sl.Token.Literal }

// PrefixExpression represents a unary prefix operator expression (e.g. `-x`, `!ok`).
type PrefixExpression struct {
	Token    token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	var out strings.Builder

	out.WriteString("(")
	out.WriteString(pe.Operator)
	if pe.Right != nil {
		out.WriteString(pe.Right.String())
	}
	out.WriteString(")")

	return out.String()
}

// InfixExpression represents a binary infix operator expression.
type InfixExpression struct {
	Token    token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) String() string {
	var out strings.Builder

	out.WriteString("(")
	if ie.Left != nil {
		out.WriteString(ie.Left.String())
	}
	out.WriteString(" " + ie.Operator + " ")
	if ie.Right != nil {
		out.WriteString(ie.Right.String())
	}
	out.WriteString(")")

	return out.String()
}

// IfExpression represents a conditional expression with an optional else branch.
type IfExpression struct {
	Token       token.Token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *IfExpression) expressionNode()      {}
func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) String() string {
	var out strings.Builder

	out.WriteString(ie.TokenLiteral() + " ")
	if ie.Condition != nil {
		out.WriteString(ie.Condition.String())
	}
	out.WriteString(" ")
	if ie.Consequence != nil {
		out.WriteString(ie.Consequence.String())
	}

	if ie.Alternative != nil {
		out.WriteString(" же ")
		out.WriteString(ie.Alternative.String())
	}

	return out.String()
}

// WhileExpression represents a while loop expression.
type WhileExpression struct {
	Token     token.Token
	Condition Expression
	Body      *BlockStatement
}

func (we *WhileExpression) expressionNode()      {}
func (we *WhileExpression) TokenLiteral() string { return we.Token.Literal }
func (we *WhileExpression) String() string {
	var out strings.Builder

	out.WriteString(we.TokenLiteral() + " ")
	if we.Condition != nil {
		out.WriteString(we.Condition.String())
	}
	out.WriteString(" ")
	if we.Body != nil {
		out.WriteString(we.Body.String())
	}

	return out.String()
}

// ForExpression represents a C-style for loop expression.
type ForExpression struct {
	Token     token.Token
	Init      Statement
	Condition Expression
	Post      Statement
	Body      *BlockStatement
}

func (fe *ForExpression) expressionNode()      {}
func (fe *ForExpression) TokenLiteral() string { return fe.Token.Literal }
func (fe *ForExpression) String() string {
	var out strings.Builder

	out.WriteString(fe.TokenLiteral() + " (")
	if fe.Init != nil {
		initStr := fe.Init.String()
		out.WriteString(initStr)
		if !strings.HasSuffix(initStr, ";") {
			out.WriteString(";")
		}
	} else {
		out.WriteString(";")
	}
	out.WriteString(" ")
	if fe.Condition != nil {
		out.WriteString(fe.Condition.String())
	}
	out.WriteString("; ")
	if fe.Post != nil {
		out.WriteString(fe.Post.String())
	}
	out.WriteString(") ")
	if fe.Body != nil {
		out.WriteString(fe.Body.String())
	}

	return out.String()
}

// FunctionLiteral represents an anonymous or named function declaration.
type FunctionLiteral struct {
	Token      token.Token
	Name       string
	Parameters []*Identifier
	Body       *BlockStatement
}

func (fn *FunctionLiteral) expressionNode()      {}
func (fn *FunctionLiteral) TokenLiteral() string { return fn.Token.Literal }
func (fn *FunctionLiteral) String() string {
	var out strings.Builder

	params := make([]string, 0, len(fn.Parameters))
	for _, param := range fn.Parameters {
		if param != nil {
			params = append(params, param.String())
		}
	}

	out.WriteString(fn.TokenLiteral())
	if fn.Name != "" {
		out.WriteString(" " + fn.Name)
	}
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") ")
	if fn.Body != nil {
		out.WriteString(fn.Body.String())
	}

	return out.String()
}

// CallExpression represents a function invocation.
type CallExpression struct {
	Token     token.Token
	Function  Expression
	Arguments []Expression
}

func (ce *CallExpression) expressionNode()      {}
func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }
func (ce *CallExpression) String() string {
	var out strings.Builder

	if ce.Function != nil {
		out.WriteString(ce.Function.String())
	}
	out.WriteString("(")
	out.WriteString(joinExpressions(ce.Arguments))
	out.WriteString(")")

	return out.String()
}

// ArrayLiteral represents an array literal expression.
type ArrayLiteral struct {
	Token    token.Token
	Elements []Expression
}

func (al *ArrayLiteral) expressionNode()      {}
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }
func (al *ArrayLiteral) String() string {
	var out strings.Builder

	out.WriteString("[")
	out.WriteString(joinExpressions(al.Elements))
	out.WriteString("]")

	return out.String()
}

// IndexExpression represents an indexing operation (e.g. `arr[0]`).
type IndexExpression struct {
	Token token.Token
	Left  Expression
	Index Expression
}

func (idx *IndexExpression) expressionNode()      {}
func (idx *IndexExpression) TokenLiteral() string { return idx.Token.Literal }
func (idx *IndexExpression) String() string {
	var out strings.Builder

	out.WriteString("(")
	if idx.Left != nil {
		out.WriteString(idx.Left.String())
	}
	out.WriteString("[")
	if idx.Index != nil {
		out.WriteString(idx.Index.String())
	}
	out.WriteString("])")

	return out.String()
}

// HashPair represents a single key-value entry in a HashLiteral.
type HashPair struct {
	Key   Expression
	Value Expression
}

// HashLiteral represents a map/hash literal expression.
type HashLiteral struct {
	Token token.Token
	Pairs []HashPair
}

func (hl *HashLiteral) expressionNode()      {}
func (hl *HashLiteral) TokenLiteral() string { return hl.Token.Literal }
func (hl *HashLiteral) String() string {
	var out strings.Builder

	pairs := make([]string, 0, len(hl.Pairs))
	for _, pair := range hl.Pairs {
		var keyStr, valStr string
		if pair.Key != nil {
			keyStr = pair.Key.String()
		}
		if pair.Value != nil {
			valStr = pair.Value.String()
		}
		pairs = append(pairs, keyStr+":"+valStr)
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}

// AssignExpression represents an assignment expression (`target = value`).
type AssignExpression struct {
	Token  token.Token
	Target Expression
	Value  Expression
}

func (ae *AssignExpression) expressionNode()      {}
func (ae *AssignExpression) TokenLiteral() string { return ae.Token.Literal }
func (ae *AssignExpression) String() string {
	var out strings.Builder

	out.WriteString("(")
	if ae.Target != nil {
		out.WriteString(ae.Target.String())
	}
	out.WriteString(" = ")
	if ae.Value != nil {
		out.WriteString(ae.Value.String())
	}
	out.WriteString(")")

	return out.String()
}

// CompoundAssignExpression represents a compound assignment expression (e.g. `target += value`).
type CompoundAssignExpression struct {
	Token    token.Token
	Target   Expression
	Operator string
	Value    Expression
}

func (cae *CompoundAssignExpression) expressionNode()      {}
func (cae *CompoundAssignExpression) TokenLiteral() string { return cae.Token.Literal }
func (cae *CompoundAssignExpression) String() string {
	var out strings.Builder

	out.WriteString("(")
	if cae.Target != nil {
		out.WriteString(cae.Target.String())
	}
	out.WriteString(" " + cae.Operator + " ")
	if cae.Value != nil {
		out.WriteString(cae.Value.String())
	}
	out.WriteString(")")

	return out.String()
}
