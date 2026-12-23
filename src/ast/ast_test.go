package ast

import (
	"testing"

	"github.com/asanoviskhak/alipp/src/token"
)

func TestString(t *testing.T) {
	program := &Program{
		Statements: []Statement{
			&LetStatement{
				Token: token.Token{
					Type:    token.LET,
					Literal: "сакта",
				},
				Name: &Identifier{
					Token: token.Token{
						Type:    token.IDENT,
						Literal: "myVar",
					},
					Value: "myVar",
				},
				Value: &Identifier{
					Token: token.Token{
						Type:    token.IDENT,
						Literal: "anotherVar",
					},
					Value: "anotherVar",
				},
			},
		},
	}

	if program.String() != "сакта myVar = anotherVar;" {
		t.Errorf("program.String() wrong. got=%q", program.String())
	}
}

func TestInterfaceCompliance(t *testing.T) {
	var _ Node = (*Program)(nil)
	var _ Statement = (*LetStatement)(nil)
	var _ Statement = (*ReturnStatement)(nil)
	var _ Statement = (*ExpressionStatement)(nil)
	var _ Statement = (*BlockStatement)(nil)
	var _ Statement = (*BreakStatement)(nil)
	var _ Statement = (*ContinueStatement)(nil)

	var _ Expression = (*Identifier)(nil)
	var _ Expression = (*IntegerLiteral)(nil)
	var _ Expression = (*FloatLiteral)(nil)
	var _ Expression = (*PrefixExpression)(nil)
	var _ Expression = (*InfixExpression)(nil)
	var _ Expression = (*Boolean)(nil)
	var _ Expression = (*NullLiteral)(nil)
	var _ Expression = (*StringLiteral)(nil)
	var _ Expression = (*IfExpression)(nil)
	var _ Expression = (*WhileExpression)(nil)
	var _ Expression = (*ForExpression)(nil)
	var _ Expression = (*FunctionLiteral)(nil)
	var _ Expression = (*CallExpression)(nil)
	var _ Expression = (*ArrayLiteral)(nil)
	var _ Expression = (*IndexExpression)(nil)
	var _ Expression = (*HashLiteral)(nil)
	var _ Expression = (*AssignExpression)(nil)
	var _ Expression = (*CompoundAssignExpression)(nil)
}

func TestBoolean(t *testing.T) {
	tests := []struct {
		node        *Boolean
		wantLiteral string
		wantString  string
		wantValue   bool
	}{
		{
			node: &Boolean{
				Token: token.Token{Type: token.TRUE, Literal: "туура"},
				Value: true,
			},
			wantLiteral: "туура",
			wantString:  "туура",
			wantValue:   true,
		},
		{
			node: &Boolean{
				Token: token.Token{Type: token.FALSE, Literal: "ката"},
				Value: false,
			},
			wantLiteral: "ката",
			wantString:  "ката",
			wantValue:   false,
		},
	}

	for _, tt := range tests {
		if tt.node.TokenLiteral() != tt.wantLiteral {
			t.Errorf("Boolean.TokenLiteral() = %q, want %q", tt.node.TokenLiteral(), tt.wantLiteral)
		}
		if tt.node.String() != tt.wantString {
			t.Errorf("Boolean.String() = %q, want %q", tt.node.String(), tt.wantString)
		}
		if tt.node.Value != tt.wantValue {
			t.Errorf("Boolean.Value = %v, want %v", tt.node.Value, tt.wantValue)
		}
	}
}

func TestNullLiteral(t *testing.T) {
	nl := &NullLiteral{
		Token: token.Token{Type: token.TokenType("ЖОК"), Literal: "жок"},
	}

	if nl.TokenLiteral() != "жок" {
		t.Errorf("NullLiteral.TokenLiteral() = %q, want %q", nl.TokenLiteral(), "жок")
	}
	if nl.String() != "жок" {
		t.Errorf("NullLiteral.String() = %q, want %q", nl.String(), "жок")
	}
}

func TestStringLiteral(t *testing.T) {
	tests := []struct {
		literal string
		value   string
	}{
		{literal: "салам дүйнө", value: "салам дүйнө"},
		{literal: "", value: ""},
		{literal: "hello", value: "hello"},
	}

	for _, tt := range tests {
		sl := &StringLiteral{
			Token: token.Token{Type: token.TokenType("САП"), Literal: tt.literal},
			Value: tt.value,
		}
		if sl.TokenLiteral() != tt.literal {
			t.Errorf("StringLiteral.TokenLiteral() = %q, want %q", sl.TokenLiteral(), tt.literal)
		}
		if sl.String() != tt.literal {
			t.Errorf("StringLiteral.String() = %q, want %q", sl.String(), tt.literal)
		}
		if sl.Value != tt.value {
			t.Errorf("StringLiteral.Value = %q, want %q", sl.Value, tt.value)
		}
	}
}

func TestBlockStatement(t *testing.T) {
	bs := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []Statement{
			&LetStatement{
				Token: token.Token{Type: token.LET, Literal: "сакта"},
				Name: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "x"},
					Value: "x",
				},
				Value: &IntegerLiteral{
					Token: token.Token{Type: token.INT, Literal: "5"},
					Value: 5,
				},
			},
			&ReturnStatement{
				Token: token.Token{Type: token.RETURN, Literal: "кайтар"},
				ReturnValue: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "x"},
					Value: "x",
				},
			},
		},
	}

	if bs.TokenLiteral() != "{" {
		t.Errorf("BlockStatement.TokenLiteral() = %q, want %q", bs.TokenLiteral(), "{")
	}
	want := "сакта x = 5;кайтар x;"
	if bs.String() != want {
		t.Errorf("BlockStatement.String() = %q, want %q", bs.String(), want)
	}

	empty := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
	}
	if empty.String() != "" {
		t.Errorf("empty BlockStatement.String() = %q, want %q", empty.String(), "")
	}
}

func TestIfExpression(t *testing.T) {
	cond := &InfixExpression{
		Token:    token.Token{Type: token.LT, Literal: "<"},
		Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
		Operator: "<",
		Right:    &Identifier{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
	}
	cons := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []Statement{
			&ExpressionStatement{
				Token:      token.Token{Type: token.IDENT, Literal: "x"},
				Expression: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
			},
		},
	}
	alt := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []Statement{
			&ExpressionStatement{
				Token:      token.Token{Type: token.IDENT, Literal: "y"},
				Expression: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
			},
		},
	}

	// Without Alternative
	ifOnly := &IfExpression{
		Token:       token.Token{Type: token.IF, Literal: "эгер"},
		Condition:   cond,
		Consequence: cons,
	}
	if ifOnly.TokenLiteral() != "эгер" {
		t.Errorf("IfExpression.TokenLiteral() = %q, want %q", ifOnly.TokenLiteral(), "эгер")
	}
	if got, want := ifOnly.String(), "эгер (x < y) x"; got != want {
		t.Errorf("IfExpression (no alt).String() = %q, want %q", got, want)
	}

	// With Alternative
	ifElse := &IfExpression{
		Token:       token.Token{Type: token.IF, Literal: "эгер"},
		Condition:   cond,
		Consequence: cons,
		Alternative: alt,
	}
	if got, want := ifElse.String(), "эгер (x < y) x же y"; got != want {
		t.Errorf("IfExpression (with alt).String() = %q, want %q", got, want)
	}

	// Nested же эгер (else-if)
	nestedElseIf := &IfExpression{
		Token:       token.Token{Type: token.IF, Literal: "эгер"},
		Condition:   cond,
		Consequence: cons,
		Alternative: &BlockStatement{
			Token: token.Token{Type: token.IF, Literal: "эгер"},
			Statements: []Statement{
				&ExpressionStatement{
					Token: token.Token{Type: token.IF, Literal: "эгер"},
					Expression: &IfExpression{
						Token: token.Token{Type: token.IF, Literal: "эгер"},
						Condition: &InfixExpression{
							Token:    token.Token{Type: token.EQ, Literal: "=="},
							Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
							Operator: "==",
							Right:    &Identifier{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
						},
						Consequence: &BlockStatement{
							Token: token.Token{Type: token.LBRACE, Literal: "{"},
							Statements: []Statement{
								&ExpressionStatement{
									Token:      token.Token{Type: token.INT, Literal: "0"},
									Expression: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
								},
							},
						},
						Alternative: alt,
					},
				},
			},
		},
	}
	if got, want := nestedElseIf.String(), "эгер (x < y) x же эгер (x == y) 0 же y"; got != want {
		t.Errorf("nested IfExpression.String() = %q, want %q", got, want)
	}
}

func TestWhileExpression(t *testing.T) {
	we := &WhileExpression{
		Token: token.Token{Type: token.TokenType("КАЙТАЛА"), Literal: "кайтала"},
		Condition: &InfixExpression{
			Token:    token.Token{Type: token.LT, Literal: "<"},
			Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
			Operator: "<",
			Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "10"}, Value: 10},
		},
		Body: &BlockStatement{
			Token: token.Token{Type: token.LBRACE, Literal: "{"},
			Statements: []Statement{
				&ExpressionStatement{
					Token: token.Token{Type: token.IDENT, Literal: "i"},
					Expression: &AssignExpression{
						Token:  token.Token{Type: token.ASSIGN, Literal: "="},
						Target: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
						Value: &InfixExpression{
							Token:    token.Token{Type: token.PLUS, Literal: "+"},
							Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
							Operator: "+",
							Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
						},
					},
				},
			},
		},
	}

	if we.TokenLiteral() != "кайтала" {
		t.Errorf("WhileExpression.TokenLiteral() = %q, want %q", we.TokenLiteral(), "кайтала")
	}
	want := "кайтала (i < 10) (i = (i + 1))"
	if we.String() != want {
		t.Errorf("WhileExpression.String() = %q, want %q", we.String(), want)
	}
}

func TestFunctionLiteral(t *testing.T) {
	body := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []Statement{
			&ExpressionStatement{
				Token: token.Token{Type: token.IDENT, Literal: "x"},
				Expression: &InfixExpression{
					Token:    token.Token{Type: token.PLUS, Literal: "+"},
					Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
					Operator: "+",
					Right:    &Identifier{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
				},
			},
		},
	}

	anon := &FunctionLiteral{
		Token: token.Token{Type: token.FUNCTION, Literal: "функ"},
		Parameters: []*Identifier{
			{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
			{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
		},
		Body: body,
	}
	if anon.TokenLiteral() != "функ" {
		t.Errorf("FunctionLiteral.TokenLiteral() = %q, want %q", anon.TokenLiteral(), "функ")
	}
	if got, want := anon.String(), "функ(x, y) (x + y)"; got != want {
		t.Errorf("anonymous FunctionLiteral.String() = %q, want %q", got, want)
	}

	named := &FunctionLiteral{
		Token: token.Token{Type: token.FUNCTION, Literal: "функция"},
		Name:  "кош",
		Parameters: []*Identifier{
			{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
			{Token: token.Token{Type: token.IDENT, Literal: "y"}, Value: "y"},
		},
		Body: body,
	}
	if named.TokenLiteral() != "функция" {
		t.Errorf("named FunctionLiteral.TokenLiteral() = %q, want %q", named.TokenLiteral(), "функция")
	}
	if got, want := named.String(), "функция кош(x, y) (x + y)"; got != want {
		t.Errorf("named FunctionLiteral.String() = %q, want %q", got, want)
	}

	noParams := &FunctionLiteral{
		Token: token.Token{Type: token.FUNCTION, Literal: "функ"},
		Body: &BlockStatement{
			Token: token.Token{Type: token.LBRACE, Literal: "{"},
			Statements: []Statement{
				&ExpressionStatement{
					Token:      token.Token{Type: token.INT, Literal: "1"},
					Expression: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
				},
			},
		},
	}
	if got, want := noParams.String(), "функ() 1"; got != want {
		t.Errorf("zero-param FunctionLiteral.String() = %q, want %q", got, want)
	}
}

func TestCallExpression(t *testing.T) {
	ce := &CallExpression{
		Token:    token.Token{Type: token.LPAREN, Literal: "("},
		Function: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "кош"}, Value: "кош"},
		Arguments: []Expression{
			&IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
			&InfixExpression{
				Token:    token.Token{Type: token.ASTERISK, Literal: "*"},
				Left:     &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "2"}, Value: 2},
				Operator: "*",
				Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "3"}, Value: 3},
			},
		},
	}

	if ce.TokenLiteral() != "(" {
		t.Errorf("CallExpression.TokenLiteral() = %q, want %q", ce.TokenLiteral(), "(")
	}
	if got, want := ce.String(), "кош(1, (2 * 3))"; got != want {
		t.Errorf("CallExpression.String() = %q, want %q", got, want)
	}

	noArgs := &CallExpression{
		Token:    token.Token{Type: token.LPAREN, Literal: "("},
		Function: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "иште"}, Value: "иште"},
	}
	if got, want := noArgs.String(), "иште()"; got != want {
		t.Errorf("zero-arg CallExpression.String() = %q, want %q", got, want)
	}
}

func TestArrayLiteral(t *testing.T) {
	al := &ArrayLiteral{
		Token: token.Token{Type: token.TokenType("["), Literal: "["},
		Elements: []Expression{
			&IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
			&StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "эки"}, Value: "эки"},
			&Boolean{Token: token.Token{Type: token.TRUE, Literal: "туура"}, Value: true},
		},
	}

	if al.TokenLiteral() != "[" {
		t.Errorf("ArrayLiteral.TokenLiteral() = %q, want %q", al.TokenLiteral(), "[")
	}
	if got, want := al.String(), "[1, эки, туура]"; got != want {
		t.Errorf("ArrayLiteral.String() = %q, want %q", got, want)
	}

	empty := &ArrayLiteral{
		Token: token.Token{Type: token.TokenType("["), Literal: "["},
	}
	if got, want := empty.String(), "[]"; got != want {
		t.Errorf("empty ArrayLiteral.String() = %q, want %q", got, want)
	}
}

func TestIndexExpression(t *testing.T) {
	ie := &IndexExpression{
		Token: token.Token{Type: token.TokenType("["), Literal: "["},
		Left:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "тизме"}, Value: "тизме"},
		Index: &InfixExpression{
			Token:    token.Token{Type: token.PLUS, Literal: "+"},
			Left:     &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
			Operator: "+",
			Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
		},
	}

	if ie.TokenLiteral() != "[" {
		t.Errorf("IndexExpression.TokenLiteral() = %q, want %q", ie.TokenLiteral(), "[")
	}
	if got, want := ie.String(), "(тизме[(1 + 1)])"; got != want {
		t.Errorf("IndexExpression.String() = %q, want %q", got, want)
	}
}

func TestHashLiteral(t *testing.T) {
	// Deterministic ordering and duplicate keys
	hl := &HashLiteral{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Pairs: []HashPair{
			{
				Key:   &StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "бир"}, Value: "бир"},
				Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
			},
			{
				Key:   &StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "эки"}, Value: "эки"},
				Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "2"}, Value: 2},
			},
			{
				Key:   &StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "бир"}, Value: "бир"},
				Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "3"}, Value: 3},
			},
		},
	}

	if hl.TokenLiteral() != "{" {
		t.Errorf("HashLiteral.TokenLiteral() = %q, want %q", hl.TokenLiteral(), "{")
	}

	want := "{бир:1, эки:2, бир:3}"
	// Run multiple times to ensure deterministic slice-backed ordering
	for i := 0; i < 10; i++ {
		if got := hl.String(); got != want {
			t.Fatalf("HashLiteral.String() iteration %d = %q, want %q", i, got, want)
		}
	}

	empty := &HashLiteral{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
	}
	if got, want := empty.String(), "{}"; got != want {
		t.Errorf("empty HashLiteral.String() = %q, want %q", got, want)
	}
}

func TestAssignExpression(t *testing.T) {
	// Identifier target
	identAssign := &AssignExpression{
		Token:  token.Token{Type: token.ASSIGN, Literal: "="},
		Target: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
		Value:  &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "42"}, Value: 42},
	}
	if identAssign.TokenLiteral() != "=" {
		t.Errorf("AssignExpression.TokenLiteral() = %q, want %q", identAssign.TokenLiteral(), "=")
	}
	if got, want := identAssign.String(), "(x = 42)"; got != want {
		t.Errorf("AssignExpression (ident).String() = %q, want %q", got, want)
	}

	// IndexExpression target
	indexAssign := &AssignExpression{
		Token: token.Token{Type: token.ASSIGN, Literal: "="},
		Target: &IndexExpression{
			Token: token.Token{Type: token.TokenType("["), Literal: "["},
			Left:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "arr"}, Value: "arr"},
			Index: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
		},
		Value: &StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "жаңы"}, Value: "жаңы"},
	}
	if got, want := indexAssign.String(), "((arr[0]) = жаңы)"; got != want {
		t.Errorf("AssignExpression (index).String() = %q, want %q", got, want)
	}
}

func TestFloatLiteral(t *testing.T) {
	tests := []struct {
		literal string
		value   float64
	}{
		{literal: "3.14", value: 3.14},
		{literal: "0.0", value: 0.0},
		{literal: "0.5", value: 0.5},
		{literal: "12345.6789", value: 12345.6789},
	}

	for _, tt := range tests {
		fl := &FloatLiteral{
			Token: token.Token{Type: token.TokenType("БӨЛЧӨК_САН"), Literal: tt.literal},
			Value: tt.value,
		}
		if fl.TokenLiteral() != tt.literal {
			t.Errorf("FloatLiteral.TokenLiteral() = %q, want %q", fl.TokenLiteral(), tt.literal)
		}
		if fl.String() != tt.literal {
			t.Errorf("FloatLiteral.String() = %q, want %q", fl.String(), tt.literal)
		}
		if fl.Value != tt.value {
			t.Errorf("FloatLiteral.Value = %v, want %v", fl.Value, tt.value)
		}
	}
}

func TestBreakStatement(t *testing.T) {
	bs := &BreakStatement{
		Token: token.Token{Type: token.TokenType("ТОКТОТ"), Literal: "токтот"},
	}

	if bs.TokenLiteral() != "токтот" {
		t.Errorf("BreakStatement.TokenLiteral() = %q, want %q", bs.TokenLiteral(), "токтот")
	}
	if bs.String() != "токтот;" {
		t.Errorf("BreakStatement.String() = %q, want %q", bs.String(), "токтот;")
	}
}

func TestContinueStatement(t *testing.T) {
	cs := &ContinueStatement{
		Token: token.Token{Type: token.TokenType("УЛАНТ"), Literal: "улант"},
	}

	if cs.TokenLiteral() != "улант" {
		t.Errorf("ContinueStatement.TokenLiteral() = %q, want %q", cs.TokenLiteral(), "улант")
	}
	if cs.String() != "улант;" {
		t.Errorf("ContinueStatement.String() = %q, want %q", cs.String(), "улант;")
	}
}

func TestForExpression(t *testing.T) {
	cond := &InfixExpression{
		Token:    token.Token{Type: token.LT, Literal: "<"},
		Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
		Operator: "<",
		Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "10"}, Value: 10},
	}
	post := &ExpressionStatement{
		Token: token.Token{Type: token.IDENT, Literal: "i"},
		Expression: &CompoundAssignExpression{
			Token:    token.Token{Type: token.TokenType("+="), Literal: "+="},
			Target:   &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
			Operator: "+=",
			Value:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
		},
	}
	body := &BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []Statement{
			&ExpressionStatement{
				Token:      token.Token{Type: token.IDENT, Literal: "i"},
				Expression: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
			},
		},
	}

	// LetStatement init (already ends with ";")
	forLetInit := &ForExpression{
		Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
		Init: &LetStatement{
			Token: token.Token{Type: token.LET, Literal: "сакта"},
			Name:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
			Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
		},
		Condition: cond,
		Post:      post,
		Body:      body,
	}
	if forLetInit.TokenLiteral() != "үчүн" {
		t.Errorf("ForExpression.TokenLiteral() = %q, want %q", forLetInit.TokenLiteral(), "үчүн")
	}
	if got, want := forLetInit.String(), "үчүн (сакта i = 0; (i < 10); (i += 1)) i"; got != want {
		t.Errorf("ForExpression (LetStatement init).String() = %q, want %q", got, want)
	}

	// ExpressionStatement init (does not end with ";", so semicolon is appended)
	forExprInit := &ForExpression{
		Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
		Init: &ExpressionStatement{
			Token: token.Token{Type: token.IDENT, Literal: "i"},
			Expression: &AssignExpression{
				Token:  token.Token{Type: token.ASSIGN, Literal: "="},
				Target: &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
				Value:  &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
			},
		},
		Condition: cond,
		Post:      post,
		Body:      body,
	}
	if got, want := forExprInit.String(), "үчүн ((i = 0); (i < 10); (i += 1)) i"; got != want {
		t.Errorf("ForExpression (ExpressionStatement init).String() = %q, want %q", got, want)
	}

	// Nil init and post, with condition and body
	forCondOnly := &ForExpression{
		Token:     token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
		Condition: cond,
		Body:      body,
	}
	if got, want := forCondOnly.String(), "үчүн (; (i < 10); ) i"; got != want {
		t.Errorf("ForExpression (nil init/post).String() = %q, want %q", got, want)
	}

	// Nil init, post, and body
	forNoBody := &ForExpression{
		Token:     token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
		Condition: cond,
	}
	if got, want := forNoBody.String(), "үчүн (; (i < 10); ) "; got != want {
		t.Errorf("ForExpression (nil init/post/body).String() = %q, want %q", got, want)
	}
}

func TestCompoundAssignExpression(t *testing.T) {
	// All 5 compound assignment operators with identifier target
	ops := []string{"+=", "-=", "*=", "/=", "%="}
	for _, op := range ops {
		cae := &CompoundAssignExpression{
			Token:    token.Token{Type: token.TokenType(op), Literal: op},
			Target:   &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
			Operator: op,
			Value:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "5"}, Value: 5},
		}
		if cae.TokenLiteral() != op {
			t.Errorf("CompoundAssignExpression(%s).TokenLiteral() = %q, want %q", op, cae.TokenLiteral(), op)
		}
		want := "(x " + op + " 5)"
		if got := cae.String(); got != want {
			t.Errorf("CompoundAssignExpression(%s).String() = %q, want %q", op, got, want)
		}
	}

	// IndexExpression target
	indexCompound := &CompoundAssignExpression{
		Token: token.Token{Type: token.TokenType("+="), Literal: "+="},
		Target: &IndexExpression{
			Token: token.Token{Type: token.TokenType("["), Literal: "["},
			Left:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "arr"}, Value: "arr"},
			Index: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
		},
		Operator: "+=",
		Value:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
	}
	if got, want := indexCompound.String(), "((arr[0]) += 1)"; got != want {
		t.Errorf("CompoundAssignExpression (index target).String() = %q, want %q", got, want)
	}

	// Nested RHS expression
	nestedRHS := &CompoundAssignExpression{
		Token:    token.Token{Type: token.TokenType("*="), Literal: "*="},
		Target:   &Identifier{Token: token.Token{Type: token.IDENT, Literal: "total"}, Value: "total"},
		Operator: "*=",
		Value: &InfixExpression{
			Token:    token.Token{Type: token.PLUS, Literal: "+"},
			Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "a"}, Value: "a"},
			Operator: "+",
			Right:    &FloatLiteral{Token: token.Token{Type: token.TokenType("БӨЛЧӨК_САН"), Literal: "1.5"}, Value: 1.5},
		},
	}
	if got, want := nestedRHS.String(), "(total *= (a + 1.5))"; got != want {
		t.Errorf("CompoundAssignExpression (nested RHS).String() = %q, want %q", got, want)
	}
}

func TestNilSafety(t *testing.T) {
	tests := []struct {
		name string
		node Node
		want string
	}{
		{
			name: "Program empty",
			node: &Program{},
			want: "",
		},
		{
			name: "Program with nil statement",
			node: &Program{
				Statements: []Statement{
					nil,
					&ExpressionStatement{
						Token:      token.Token{Type: token.INT, Literal: "1"},
						Expression: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
					},
					nil,
				},
			},
			want: "1",
		},
		{
			name: "LetStatement nil Name and Value",
			node: &LetStatement{Token: token.Token{Type: token.LET, Literal: "сакта"}},
			want: "сакта  = ;",
		},
		{
			name: "LetStatement nil Name with Value",
			node: &LetStatement{
				Token: token.Token{Type: token.LET, Literal: "сакта"},
				Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "5"}, Value: 5},
			},
			want: "сакта  = 5;",
		},
		{
			name: "ReturnStatement nil ReturnValue",
			node: &ReturnStatement{Token: token.Token{Type: token.RETURN, Literal: "кайтар"}},
			want: "кайтар ;",
		},
		{
			name: "ExpressionStatement nil Expression",
			node: &ExpressionStatement{Token: token.Token{Type: token.IDENT, Literal: "x"}},
			want: "",
		},
		{
			name: "PrefixExpression nil Right",
			node: &PrefixExpression{Token: token.Token{Type: token.MINUS, Literal: "-"}, Operator: "-"},
			want: "(-)",
		},
		{
			name: "InfixExpression nil Left and Right",
			node: &InfixExpression{Token: token.Token{Type: token.PLUS, Literal: "+"}, Operator: "+"},
			want: "( + )",
		},
		{
			name: "InfixExpression nil Left",
			node: &InfixExpression{
				Token:    token.Token{Type: token.PLUS, Literal: "+"},
				Operator: "+",
				Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "2"}, Value: 2},
			},
			want: "( + 2)",
		},
		{
			name: "InfixExpression nil Right",
			node: &InfixExpression{
				Token:    token.Token{Type: token.PLUS, Literal: "+"},
				Left:     &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
				Operator: "+",
			},
			want: "(1 + )",
		},
		{
			name: "BlockStatement with nil statements",
			node: &BlockStatement{
				Token: token.Token{Type: token.LBRACE, Literal: "{"},
				Statements: []Statement{
					nil,
					&ExpressionStatement{
						Token:      token.Token{Type: token.INT, Literal: "7"},
						Expression: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "7"}, Value: 7},
					},
					nil,
				},
			},
			want: "7",
		},
		{
			name: "IfExpression all nil children",
			node: &IfExpression{Token: token.Token{Type: token.IF, Literal: "эгер"}},
			want: "эгер  ",
		},
		{
			name: "IfExpression nil Condition and Consequence with empty Alternative",
			node: &IfExpression{
				Token:       token.Token{Type: token.IF, Literal: "эгер"},
				Alternative: &BlockStatement{Statements: []Statement{nil}},
			},
			want: "эгер   же ",
		},
		{
			name: "WhileExpression all nil children",
			node: &WhileExpression{Token: token.Token{Type: token.TokenType("КАЙТАЛА"), Literal: "кайтала"}},
			want: "кайтала  ",
		},
		{
			name: "FunctionLiteral nil Body and nil param",
			node: &FunctionLiteral{
				Token: token.Token{Type: token.FUNCTION, Literal: "функ"},
				Parameters: []*Identifier{
					nil,
					{Token: token.Token{Type: token.IDENT, Literal: "a"}, Value: "a"},
				},
			},
			want: "функ(a) ",
		},
		{
			name: "CallExpression nil Function and nil arg",
			node: &CallExpression{
				Token: token.Token{Type: token.LPAREN, Literal: "("},
				Arguments: []Expression{
					nil,
					&IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "3"}, Value: 3},
				},
			},
			want: "(3)",
		},
		{
			name: "ArrayLiteral with nil element",
			node: &ArrayLiteral{
				Token: token.Token{Type: token.TokenType("["), Literal: "["},
				Elements: []Expression{
					nil,
					&IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "9"}, Value: 9},
				},
			},
			want: "[9]",
		},
		{
			name: "IndexExpression nil Left and Index",
			node: &IndexExpression{Token: token.Token{Type: token.TokenType("["), Literal: "["}},
			want: "([])",
		},
		{
			name: "HashLiteral nil Key and Value",
			node: &HashLiteral{
				Token: token.Token{Type: token.LBRACE, Literal: "{"},
				Pairs: []HashPair{
					{Key: nil, Value: nil},
					{
						Key:   &StringLiteral{Token: token.Token{Type: token.TokenType("САП"), Literal: "k"}, Value: "k"},
						Value: nil,
					},
					{
						Key:   nil,
						Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
					},
				},
			},
			want: "{:, k:, :1}",
		},
		{
			name: "AssignExpression nil Target and Value",
			node: &AssignExpression{Token: token.Token{Type: token.ASSIGN, Literal: "="}},
			want: "( = )",
		},
		{
			name: "FloatLiteral zero value",
			node: &FloatLiteral{},
			want: "",
		},
		{
			name: "BreakStatement zero value",
			node: &BreakStatement{},
			want: ";",
		},
		{
			name: "ContinueStatement zero value",
			node: &ContinueStatement{},
			want: ";",
		},
		{
			name: "ForExpression all nil children",
			node: &ForExpression{Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"}},
			want: "үчүн (; ; ) ",
		},
		{
			name: "ForExpression only LetStatement Init",
			node: &ForExpression{
				Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
				Init: &LetStatement{
					Token: token.Token{Type: token.LET, Literal: "сакта"},
					Name:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
					Value: &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "0"}, Value: 0},
				},
			},
			want: "үчүн (сакта i = 0; ; ) ",
		},
		{
			name: "ForExpression only empty ExpressionStatement Init",
			node: &ForExpression{
				Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
				Init:  &ExpressionStatement{},
			},
			want: "үчүн (; ; ) ",
		},
		{
			name: "ForExpression only Condition",
			node: &ForExpression{
				Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
				Condition: &InfixExpression{
					Token:    token.Token{Type: token.LT, Literal: "<"},
					Left:     &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
					Operator: "<",
					Right:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "5"}, Value: 5},
				},
			},
			want: "үчүн (; (i < 5); ) ",
		},
		{
			name: "ForExpression only Post",
			node: &ForExpression{
				Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
				Post: &ExpressionStatement{
					Token: token.Token{Type: token.IDENT, Literal: "i"},
					Expression: &CompoundAssignExpression{
						Token:    token.Token{Type: token.TokenType("+="), Literal: "+="},
						Target:   &Identifier{Token: token.Token{Type: token.IDENT, Literal: "i"}, Value: "i"},
						Operator: "+=",
						Value:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "1"}, Value: 1},
					},
				},
			},
			want: "үчүн (; ; (i += 1)) ",
		},
		{
			name: "ForExpression only Body with nil statement",
			node: &ForExpression{
				Token: token.Token{Type: token.TokenType("ҮЧҮН"), Literal: "үчүн"},
				Body:  &BlockStatement{Statements: []Statement{nil}},
			},
			want: "үчүн (; ; ) ",
		},
		{
			name: "CompoundAssignExpression nil Target and Value",
			node: &CompoundAssignExpression{
				Token:    token.Token{Type: token.TokenType("+="), Literal: "+="},
				Operator: "+=",
			},
			want: "( += )",
		},
		{
			name: "CompoundAssignExpression nil Target with Value",
			node: &CompoundAssignExpression{
				Token:    token.Token{Type: token.TokenType("-="), Literal: "-="},
				Operator: "-=",
				Value:    &IntegerLiteral{Token: token.Token{Type: token.INT, Literal: "2"}, Value: 2},
			},
			want: "( -= 2)",
		},
		{
			name: "CompoundAssignExpression Target with nil Value",
			node: &CompoundAssignExpression{
				Token:    token.Token{Type: token.TokenType("*="), Literal: "*="},
				Target:   &Identifier{Token: token.Token{Type: token.IDENT, Literal: "x"}, Value: "x"},
				Operator: "*=",
			},
			want: "(x *= )",
		},
		{
			name: "CompoundAssignExpression zero value",
			node: &CompoundAssignExpression{},
			want: "(  )",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s panicked: %v", tt.name, r)
				}
			}()

			_ = tt.node.TokenLiteral()
			got := tt.node.String()
			if got != tt.want {
				t.Errorf("%s: String() = %q, want %q", tt.name, got, tt.want)
			}
		})
	}

	// Verify Program.TokenLiteral with nil first statement does not panic
	p := &Program{Statements: []Statement{nil}}
	if got := p.TokenLiteral(); got != "" {
		t.Errorf("Program{Statements: [nil]}.TokenLiteral() = %q, want %q", got, "")
	}
}
