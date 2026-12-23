package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/token"
)

func checkParserErrors(t *testing.T, parser *Parser) {
	t.Helper()
	errors := parser.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("parser has %d errors", len(errors))
	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}
	t.FailNow()
}

func TestLetStatement(t *testing.T) {
	tests := []struct {
		input              string
		expectedIdentifier string
		expectedValue      interface{}
	}{
		{"сакта x = 3;", "x", 3},
		{"сакта y = 12;", "y", 12},
		{"сакта bishkek = 312;", "bishkek", 312},
		{"сакта тууралык = туура", "тууралык", true},
		{"сакта foobar = y", "foobar", "y"},
	}

	for _, tt := range tests {
		lexerInstance := lexer.New(tt.input)
		parserInstance := NewParser(lexerInstance)

		program := parserInstance.ParseProgram()
		checkParserErrors(t, parserInstance)

		if program == nil {
			t.Fatalf("ParseProgram() returned nil")
		}

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
		}

		statement := program.Statements[0]
		if !testLetStatement(t, statement, tt.expectedIdentifier) {
			return
		}

		val := statement.(*ast.LetStatement).Value
		if !testLiteralExpression(t, val, tt.expectedValue) {
			return
		}
	}

	// Multiple let statements in one program (with and without semicolons)
	multiInput := `сакта x = 3;
сакта y = 12
сакта bishkek = 312;`
	l := lexer.New(multiInput)
	p := NewParser(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements does not contain 3 statements. got=%d", len(program.Statements))
	}

	multiExpected := []struct {
		ident string
		val   int64
	}{
		{"x", 3},
		{"y", 12},
		{"bishkek", 312},
	}
	for i, exp := range multiExpected {
		stmt := program.Statements[i]
		if !testLetStatement(t, stmt, exp.ident) {
			return
		}
		if !testIntegerLiteral(t, stmt.(*ast.LetStatement).Value, exp.val) {
			return
		}
	}

	// Reconciled contract: let-bound anonymous function literal must keep fl.Name == ""
	fnLetInput := `сакта f = функ(x) { кайтар x; };`
	fnParser := NewParser(lexer.New(fnLetInput))
	fnProgram := fnParser.ParseProgram()
	checkParserErrors(t, fnParser)

	if len(fnProgram.Statements) != 1 {
		t.Fatalf("expected 1 statement, got=%d", len(fnProgram.Statements))
	}
	if !testLetStatement(t, fnProgram.Statements[0], "f") {
		return
	}
	fl, ok := fnProgram.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("expected *ast.FunctionLiteral, got=%T", fnProgram.Statements[0].(*ast.LetStatement).Value)
	}
	if fl.Name != "" {
		t.Errorf("expected anonymous function literal Name to stay empty, got=%q", fl.Name)
	}
}

func testLetStatement(t *testing.T, statement ast.Statement, name string) bool {
	if statement.TokenLiteral() != "сакта" {
		t.Errorf("statement.TokenLiteral not 'сакта'. got=%q", statement.TokenLiteral())
		return false
	}

	letStatement, ok := statement.(*ast.LetStatement)
	if !ok {
		t.Errorf("statement not *ast.LetStatement. got=%T", statement)
		return false
	}

	if letStatement.Name.Value != name {
		t.Errorf("letStatement.Name.Value not '%s'. got=%s", name, letStatement.Name.Value)
		return false
	}

	if letStatement.Name.TokenLiteral() != name {
		t.Errorf("letStatement.Name.TokenLiteral() not '%s'. got=%s", name, letStatement.Name.TokenLiteral())
		return false
	}

	return true
}

func TestReturnStatement(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue interface{}
	}{
		{"кайтар 3;", 3},
		{"кайтар 7;", 7},
		{"кайтар 891011;", 891011},
		{"кайтар 42", 42},
		{"кайтар туура;", true},
		{"кайтар foobar", "foobar"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := NewParser(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
		}

		returnStmt, ok := program.Statements[0].(*ast.ReturnStatement)
		if !ok {
			t.Fatalf("statement not *ast.ReturnStatement. got=%T", program.Statements[0])
		}
		if returnStmt.TokenLiteral() != "кайтар" {
			t.Errorf("returnStmt.TokenLiteral not 'кайтар', got %q", returnStmt.TokenLiteral())
		}
		if !testLiteralExpression(t, returnStmt.ReturnValue, tt.expectedValue) {
			return
		}
	}

	// Bare return with semicolon and at EOF
	bareInputs := []string{
		"кайтар;",
		"кайтар",
	}
	for _, input := range bareInputs {
		p := NewParser(lexer.New(input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("input %q: expected 1 statement, got=%d", input, len(program.Statements))
		}
		ret, ok := program.Statements[0].(*ast.ReturnStatement)
		if !ok {
			t.Fatalf("input %q: expected *ast.ReturnStatement, got=%T", input, program.Statements[0])
		}
		if ret.ReturnValue != nil {
			t.Errorf("input %q: expected ReturnValue to be nil, got=%v", input, ret.ReturnValue)
		}
	}

	// Bare return before '}' inside a block
	blockInput := `эгер (туура) { кайтар }`
	bp := NewParser(lexer.New(blockInput))
	bProg := bp.ParseProgram()
	checkParserErrors(t, bp)

	if len(bProg.Statements) != 1 {
		t.Fatalf("expected 1 statement, got=%d", len(bProg.Statements))
	}
	ifExpr, ok := bProg.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("expected *ast.IfExpression, got=%T", bProg.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if len(ifExpr.Consequence.Statements) != 1 {
		t.Fatalf("expected 1 consequence statement, got=%d", len(ifExpr.Consequence.Statements))
	}
	blockRet, ok := ifExpr.Consequence.Statements[0].(*ast.ReturnStatement)
	if !ok {
		t.Fatalf("expected *ast.ReturnStatement inside block, got=%T", ifExpr.Consequence.Statements[0])
	}
	if blockRet.ReturnValue != nil {
		t.Errorf("expected bare return in block to have nil ReturnValue, got=%v", blockRet.ReturnValue)
	}
}

func TestIdentifierExpression(t *testing.T) {
	input := "салам;"

	l := lexer.New(input)
	p := NewParser(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if statementsLength := len(program.Statements); statementsLength != 1 {
		t.Fatalf("program doesn't have enough statements. got=%d", statementsLength)
	}

	statement, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("statement is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	identifier, ok := statement.Expression.(*ast.Identifier)
	if !ok {
		t.Fatalf("expression is not a *ast.Identifier. got=%T", statement.Expression)
	}

	testValue := "салам"
	if currentValue := identifier.Value; currentValue != testValue {
		t.Errorf("identifier.Value not %s. got=%s", testValue, currentValue)
	}
	if currentLiteral := identifier.TokenLiteral(); currentLiteral != testValue {
		t.Errorf("identifier.TokenLiteral() is not %s. got=%s", testValue, currentLiteral)
	}
}

func TestIntegerExpression(t *testing.T) {
	input := "5;"

	l := lexer.New(input)
	p := NewParser(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if statementsLength := len(program.Statements); statementsLength != 1 {
		t.Fatalf("program doesn't have enough statements. got=%d", statementsLength)
	}

	statement, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("statement is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	integerLiteral, ok := statement.Expression.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("expression is not a *ast.IntegerLiteral. got=%T", statement.Expression)
	}

	if currentValue := integerLiteral.Value; currentValue != 5 {
		t.Errorf("integerLiteral.Value not %d. got=%d", 5, currentValue)
	}

	testValue := "5"
	if currentLiteral := integerLiteral.TokenLiteral(); currentLiteral != testValue {
		t.Errorf("integerLiteral.TokenLiteral() is not %s. got=%s", testValue, currentLiteral)
	}
}

func TestBooleanExpression(t *testing.T) {
	tests := []struct {
		input           string
		expectedBoolean bool
		expectedLiteral string
	}{
		{"туура;", true, "туура"},
		{"ката;", false, "ката"},
		{"туура", true, "туура"},
		{"ката", false, "ката"},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program has not enough statements. got=%d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
		}

		boolean, ok := stmt.Expression.(*ast.Boolean)
		if !ok {
			t.Fatalf("exp not *ast.Boolean. got=%T", stmt.Expression)
		}
		if boolean.Value != tt.expectedBoolean {
			t.Errorf("boolean.Value not %t. got=%t", tt.expectedBoolean, boolean.Value)
		}
		if boolean.TokenLiteral() != tt.expectedLiteral {
			t.Errorf("boolean.TokenLiteral not %q. got=%q", tt.expectedLiteral, boolean.TokenLiteral())
		}
	}
}

func TestNullLiteralExpression(t *testing.T) {
	for _, input := range []string{"бош;", "бош"} {
		p := NewParser(lexer.New(input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program has not enough statements. got=%d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
		}

		nl, ok := stmt.Expression.(*ast.NullLiteral)
		if !ok {
			t.Fatalf("exp not *ast.NullLiteral. got=%T", stmt.Expression)
		}
		if nl.TokenLiteral() != "бош" {
			t.Errorf("nl.TokenLiteral not 'бош'. got=%q", nl.TokenLiteral())
		}
	}
}

func TestStringLiteralExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`"салам дүйнө";`, "салам дүйнө"},
		{`"hello world"`, "hello world"},
		{`""`, ""},
		{`"сап\nжаңы"`, "сап\nжаңы"},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program has not enough statements. got=%d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
		}

		literal, ok := stmt.Expression.(*ast.StringLiteral)
		if !ok {
			t.Fatalf("exp not *ast.StringLiteral. got=%T", stmt.Expression)
		}
		if literal.Value != tt.expected {
			t.Errorf("literal.Value not %q. got=%q", tt.expected, literal.Value)
		}
	}
}

func TestParsingPrefix(test *testing.T) {
	prefixTests := []struct {
		input    string
		operator string
		value    interface{}
	}{
		{"!5;", "!", 5},
		{"-15;", "-", 15},
		{"!туура;", "!", true},
		{"!ката;", "!", false},
	}

	for _, currentTest := range prefixTests {
		l := lexer.New(currentTest.input)
		p := NewParser(l)
		program := p.ParseProgram()
		checkParserErrors(test, p)

		if len(program.Statements) != 1 {
			test.Fatalf("program.Statements does not contain %d statements, got=%d", 1, len(program.Statements))
		}

		statement, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			test.Fatalf("program.Statements[0] is not ast.ExpressionStatement, got=%T", program.Statements[0])
		}

		expression, ok := statement.Expression.(*ast.PrefixExpression)
		if !ok {
			test.Fatalf("statement is not ast.PrefixExpression, got=%T", statement.Expression)
		}

		if expression.Operator != currentTest.operator {
			test.Fatalf("expression.Operator is not '%s'. got=%s", currentTest.operator, expression.Operator)
		}

		if !testLiteralExpression(test, expression.Right, currentTest.value) {
			return
		}
	}
}

func testIntegerLiteral(t *testing.T, integerLiteral ast.Expression, value int64) bool {
	integer, ok := integerLiteral.(*ast.IntegerLiteral)
	if !ok {
		t.Errorf("integerLiteral is not *ast.IntegerLiteral. got=%T", integerLiteral)
		return false
	}

	if integer.Value != value {
		t.Errorf("integer.Value is not %d. got=%d", value, integer.Value)
		return false
	}

	if integer.TokenLiteral() != fmt.Sprintf("%d", value) {
		t.Errorf("integer.TokenLiteral() is not %d. got=%s", value, integer.TokenLiteral())
		return false
	}

	return true
}

func testIdentifier(t *testing.T, exp ast.Expression, value string) bool {
	ident, ok := exp.(*ast.Identifier)
	if !ok {
		t.Errorf("exp not *ast.Identifier. got=%T", exp)
		return false
	}
	if ident.Value != value {
		t.Errorf("ident.Value not %s. got=%s", value, ident.Value)
		return false
	}
	if ident.TokenLiteral() != value {
		t.Errorf("ident.TokenLiteral not %s. got=%s", value, ident.TokenLiteral())
		return false
	}
	return true
}

func testBooleanLiteral(t *testing.T, exp ast.Expression, value bool) bool {
	bo, ok := exp.(*ast.Boolean)
	if !ok {
		t.Errorf("exp not *ast.Boolean. got=%T", exp)
		return false
	}
	if bo.Value != value {
		t.Errorf("bo.Value not %t. got=%t", value, bo.Value)
		return false
	}
	expectedLiteral := "ката"
	if value {
		expectedLiteral = "туура"
	}
	if bo.TokenLiteral() != expectedLiteral {
		t.Errorf("bo.TokenLiteral not %s. got=%s", expectedLiteral, bo.TokenLiteral())
		return false
	}
	return true
}

func testLiteralExpression(t *testing.T, exp ast.Expression, expected interface{}) bool {
	switch v := expected.(type) {
	case int:
		return testIntegerLiteral(t, exp, int64(v))
	case int64:
		return testIntegerLiteral(t, exp, v)
	case string:
		return testIdentifier(t, exp, v)
	case bool:
		return testBooleanLiteral(t, exp, v)
	}
	t.Errorf("type of exp not handled. got=%T", exp)
	return false
}

func testInfixExpression(t *testing.T, exp ast.Expression, left interface{}, operator string, right interface{}) bool {
	opExp, ok := exp.(*ast.InfixExpression)
	if !ok {
		t.Errorf("exp is not *ast.InfixExpression. got=%T(%s)", exp, exp)
		return false
	}
	if !testLiteralExpression(t, opExp.Left, left) {
		return false
	}
	if opExp.Operator != operator {
		t.Errorf("exp.Operator is not '%s'. got=%q", operator, opExp.Operator)
		return false
	}
	if !testLiteralExpression(t, opExp.Right, right) {
		return false
	}
	return true
}

func TestParsingInfixExpressions(t *testing.T) {
	infixTests := []struct {
		input      string
		leftValue  interface{}
		operator   string
		rightValue interface{}
	}{
		{"5 + 5;", 5, "+", 5},
		{"5 - 5;", 5, "-", 5},
		{"5 * 5;", 5, "*", 5},
		{"5 / 5;", 5, "/", 5},
		{"5 % 5;", 5, "%", 5},
		{"5 > 5;", 5, ">", 5},
		{"5 < 5;", 5, "<", 5},
		{"5 <= 5;", 5, "<=", 5},
		{"5 >= 5;", 5, ">=", 5},
		{"5 == 5;", 5, "==", 5},
		{"5 != 5;", 5, "!=", 5},
		{"5 && 5;", 5, "&&", 5},
		{"5 || 5;", 5, "||", 5},
		{"туура == туура;", true, "==", true},
		{"туура != ката;", true, "!=", false},
		{"ката == ката;", false, "==", false},
		{"туура && ката;", true, "&&", false},
		{"ката || туура;", false, "||", true},
	}

	for _, tt := range infixTests {
		l := lexer.New(tt.input)
		p := NewParser(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. got=%d\n",
				1, len(program.Statements))
		}

		statement, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
				program.Statements[0])
		}

		if !testInfixExpression(t, statement.Expression, tt.leftValue, tt.operator, tt.rightValue) {
			return
		}
	}
}

func TestOperatorPrecedenceParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"-a * b",
			"((-a) * b)",
		},
		{
			"!-a",
			"(!(-a))",
		},
		{
			"a + b + c",
			"((a + b) + c)",
		},
		{
			"a + b - c",
			"((a + b) - c)",
		},
		{
			"a * b * c",
			"((a * b) * c)",
		},
		{
			"a * b / c",
			"((a * b) / c)",
		},
		{
			"a + b / c",
			"(a + (b / c))",
		},
		{
			"a + b * c + d / e - f",
			"(((a + (b * c)) + (d / e)) - f)",
		},
		{
			"3 + 4; -5 * 5",
			"(3 + 4)((-5) * 5)",
		},
		{
			"5 > 4 == 3 < 4",
			"((5 > 4) == (3 < 4))",
		},
		{
			"5 < 4 != 3 > 4",
			"((5 < 4) != (3 > 4))",
		},
		{
			"3 + 4 * 5 == 3 * 1 + 4 * 5",
			"((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))",
		},
		// Booleans
		{
			"туура",
			"туура",
		},
		{
			"ката",
			"ката",
		},
		{
			"3 > 5 == ката",
			"((3 > 5) == ката)",
		},
		{
			"3 < 5 == туура",
			"((3 < 5) == туура)",
		},
		// Grouping
		{
			"1 + (2 + 3) + 4",
			"((1 + (2 + 3)) + 4)",
		},
		{
			"(5 + 5) * 2",
			"((5 + 5) * 2)",
		},
		{
			"2 / (5 + 5)",
			"(2 / (5 + 5))",
		},
		{
			"-(5 + 5)",
			"(-(5 + 5))",
		},
		{
			"!(туура == туура)",
			"(!(туура == туура))",
		},
		// Modulo, <=, >=, &&, ||
		{
			"a + b % c",
			"(a + (b % c))",
		},
		{
			"a * b % c",
			"((a * b) % c)",
		},
		{
			"a <= b == c >= d",
			"((a <= b) == (c >= d))",
		},
		{
			"a || b && c",
			"(a || (b && c))",
		},
		{
			"a == b && c != d || e < f",
			"(((a == b) && (c != d)) || (e < f))",
		},
		// Assignment & right-associativity
		{
			"a = b + c",
			"(a = (b + c))",
		},
		{
			"a = b = 5",
			"(a = (b = 5))",
		},
		{
			"a = b || c && d",
			"(a = (b || (c && d)))",
		},
		{
			"arr[i + 1] = x * 2",
			"((arr[(i + 1)]) = (x * 2))",
		},
		// Calls
		{
			"a + add(b * c) + d",
			"((a + add((b * c))) + d)",
		},
		{
			"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))",
			"add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))",
		},
		{
			"add(a + b + c * d / f + g)",
			"add((((a + b) + ((c * d) / f)) + g))",
		},
		// Indexes
		{
			"a * [1, 2, 3, 4][b * c] * d",
			"((a * ([1, 2, 3, 4][(b * c)])) * d)",
		},
		{
			"add(a * b[2], b[1], 2 * [1, 2][1])",
			"add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))",
		},
		{
			"arr[0][1]",
			"((arr[0])[1])",
		},
	}
	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := NewParser(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		actual := program.String()
		if actual != tt.expected {
			t.Errorf("input %q: expected=%q, got=%q", tt.input, tt.expected, actual)
		}
	}
}

func TestIfExpression(t *testing.T) {
	input := `эгер (x < y) { x }`

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not *ast.IfExpression. got=%T", stmt.Expression)
	}

	if !testInfixExpression(t, exp.Condition, "x", "<", "y") {
		return
	}

	if len(exp.Consequence.Statements) != 1 {
		t.Errorf("consequence is not 1 statement. got=%d", len(exp.Consequence.Statements))
	}

	consequence, ok := exp.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not *ast.ExpressionStatement. got=%T", exp.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if exp.Alternative != nil {
		t.Errorf("exp.Alternative was not nil. got=%+v", exp.Alternative)
	}
}

func TestIfElseExpression(t *testing.T) {
	input := `эгер (x < y) { x } же { y }`

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not *ast.IfExpression. got=%T", stmt.Expression)
	}

	if !testInfixExpression(t, exp.Condition, "x", "<", "y") {
		return
	}

	if len(exp.Consequence.Statements) != 1 {
		t.Fatalf("consequence is not 1 statement. got=%d", len(exp.Consequence.Statements))
	}

	consequence, ok := exp.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Consequence.Statements[0] is not *ast.ExpressionStatement. got=%T", exp.Consequence.Statements[0])
	}
	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if exp.Alternative == nil {
		t.Fatalf("exp.Alternative was nil")
	}
	if len(exp.Alternative.Statements) != 1 {
		t.Fatalf("alternative is not 1 statement. got=%d", len(exp.Alternative.Statements))
	}

	alternative, ok := exp.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Alternative.Statements[0] is not *ast.ExpressionStatement. got=%T", exp.Alternative.Statements[0])
	}
	if !testIdentifier(t, alternative.Expression, "y") {
		return
	}
}

func TestIfElseIfExpression(t *testing.T) {
	// Chained else-if
	input := `эгер (x < 0) { -1 } же эгер (x == 0) { 0 } же { 1 }`

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	outerIf, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("expected *ast.IfExpression, got=%T", program.Statements[0].(*ast.ExpressionStatement).Expression)
	}

	if !testInfixExpression(t, outerIf.Condition, "x", "<", 0) {
		return
	}
	if outerIf.Alternative == nil {
		t.Fatalf("outerIf.Alternative is nil")
	}
	if outerIf.Alternative.TokenLiteral() != "же" {
		t.Errorf("outerIf.Alternative.TokenLiteral() expected 'же', got=%q", outerIf.Alternative.TokenLiteral())
	}
	if len(outerIf.Alternative.Statements) != 1 {
		t.Fatalf("expected 1 statement in outerIf.Alternative, got=%d", len(outerIf.Alternative.Statements))
	}

	nestedStmt, ok := outerIf.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expected *ast.ExpressionStatement in Alternative, got=%T", outerIf.Alternative.Statements[0])
	}
	if nestedStmt.TokenLiteral() != "эгер" {
		t.Errorf("nestedStmt.TokenLiteral() expected 'эгер', got=%q", nestedStmt.TokenLiteral())
	}

	nestedIf, ok := nestedStmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("expected nested *ast.IfExpression, got=%T", nestedStmt.Expression)
	}
	if !testInfixExpression(t, nestedIf.Condition, "x", "==", 0) {
		return
	}
	if len(nestedIf.Consequence.Statements) != 1 {
		t.Fatalf("expected 1 statement in nestedIf.Consequence, got=%d", len(nestedIf.Consequence.Statements))
	}
	if !testIntegerLiteral(t, nestedIf.Consequence.Statements[0].(*ast.ExpressionStatement).Expression, 0) {
		return
	}
	if nestedIf.Alternative == nil || len(nestedIf.Alternative.Statements) != 1 {
		t.Fatalf("expected 1 statement in nestedIf.Alternative")
	}
	if !testIntegerLiteral(t, nestedIf.Alternative.Statements[0].(*ast.ExpressionStatement).Expression, 1) {
		return
	}

	// Nested blocks inside an if block must not terminate the outer block early
	nestedBlockInput := `эгер (a) {
		эгер (b) {
			x
		}
		y
	}`
	np := NewParser(lexer.New(nestedBlockInput))
	nProg := np.ParseProgram()
	checkParserErrors(t, np)

	if len(nProg.Statements) != 1 {
		t.Fatalf("expected 1 top-level statement, got=%d", len(nProg.Statements))
	}
	topIf, ok := nProg.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("expected *ast.IfExpression, got=%T", nProg.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if len(topIf.Consequence.Statements) != 2 {
		t.Fatalf("expected 2 statements in outer block (inner if + y), got=%d", len(topIf.Consequence.Statements))
	}
	if _, ok := topIf.Consequence.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression); !ok {
		t.Fatalf("expected first statement in outer block to be *ast.IfExpression, got=%T", topIf.Consequence.Statements[0])
	}
	if !testIdentifier(t, topIf.Consequence.Statements[1].(*ast.ExpressionStatement).Expression, "y") {
		return
	}
}

func TestWhileExpression(t *testing.T) {
	input := `кайтала (i < 10) { i = i + 1; }`

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.WhileExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not *ast.WhileExpression. got=%T", stmt.Expression)
	}

	if exp.TokenLiteral() != "кайтала" {
		t.Errorf("exp.TokenLiteral not 'кайтала'. got=%q", exp.TokenLiteral())
	}

	if !testInfixExpression(t, exp.Condition, "i", "<", 10) {
		return
	}

	if len(exp.Body.Statements) != 1 {
		t.Fatalf("body does not contain 1 statement. got=%d", len(exp.Body.Statements))
	}

	bodyStmt, ok := exp.Body.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("body statement is not *ast.ExpressionStatement. got=%T", exp.Body.Statements[0])
	}

	assign, ok := bodyStmt.Expression.(*ast.AssignExpression)
	if !ok {
		t.Fatalf("body expression is not *ast.AssignExpression. got=%T", bodyStmt.Expression)
	}
	if !testIdentifier(t, assign.Target, "i") {
		return
	}
	if !testInfixExpression(t, assign.Value, "i", "+", 1) {
		return
	}
}

func TestFunctionLiteralParsing(t *testing.T) {
	tests := []struct {
		input        string
		expectedName string
	}{
		{"функция(x, y) { x + y; }", ""},
		{"функ(x, y) { x + y; }", ""},
		{"функция кош(x, y) { x + y; }", "кош"},
		{"функ кош(x, y) { x + y; }", "кош"},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("input %q: expected 1 statement, got=%d", tt.input, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("input %q: expected *ast.ExpressionStatement, got=%T", tt.input, program.Statements[0])
		}

		function, ok := stmt.Expression.(*ast.FunctionLiteral)
		if !ok {
			t.Fatalf("input %q: expected *ast.FunctionLiteral, got=%T", tt.input, stmt.Expression)
		}

		if function.Name != tt.expectedName {
			t.Errorf("input %q: function.Name expected %q, got=%q", tt.input, tt.expectedName, function.Name)
		}

		if len(function.Parameters) != 2 {
			t.Fatalf("input %q: expected 2 parameters, got=%d", tt.input, len(function.Parameters))
		}

		testLiteralExpression(t, function.Parameters[0], "x")
		testLiteralExpression(t, function.Parameters[1], "y")

		if len(function.Body.Statements) != 1 {
			t.Fatalf("input %q: expected 1 body statement, got=%d", tt.input, len(function.Body.Statements))
		}

		bodyStmt, ok := function.Body.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("input %q: function body stmt is not *ast.ExpressionStatement, got=%T", tt.input, function.Body.Statements[0])
		}

		testInfixExpression(t, bodyStmt.Expression, "x", "+", "y")
	}
}

func TestFunctionParameterParsing(t *testing.T) {
	tests := []struct {
		input          string
		expectedParams []string
	}{
		{input: "функция() {};", expectedParams: []string{}},
		{input: "функ() {};", expectedParams: []string{}},
		{input: "функция(x) {};", expectedParams: []string{"x"}},
		{input: "функ(x, y, z) {};", expectedParams: []string{"x", "y", "z"}},
		{input: "функция тест(а, б) {};", expectedParams: []string{"а", "б"}},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		function := stmt.Expression.(*ast.FunctionLiteral)

		if len(function.Parameters) != len(tt.expectedParams) {
			t.Errorf("input %q: length parameters wrong. want %d, got=%d",
				tt.input, len(tt.expectedParams), len(function.Parameters))
		}

		for i, ident := range tt.expectedParams {
			testLiteralExpression(t, function.Parameters[i], ident)
		}
	}
}

func TestCallExpressionParsing(t *testing.T) {
	input := "кош(1, 2 * 3, 4 + 5);"

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not *ast.CallExpression. got=%T", stmt.Expression)
	}

	if !testIdentifier(t, exp.Function, "кош") {
		return
	}

	if len(exp.Arguments) != 3 {
		t.Fatalf("wrong length of arguments. got=%d", len(exp.Arguments))
	}

	testLiteralExpression(t, exp.Arguments[0], 1)
	testInfixExpression(t, exp.Arguments[1], 2, "*", 3)
	testInfixExpression(t, exp.Arguments[2], 4, "+", 5)

	// Zero-argument call
	p0 := NewParser(lexer.New("бош_чакыруу()"))
	prog0 := p0.ParseProgram()
	checkParserErrors(t, p0)
	ce0 := prog0.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if len(ce0.Arguments) != 0 {
		t.Errorf("expected 0 arguments, got=%d", len(ce0.Arguments))
	}

	// Immediately invoked function literal
	pIife := NewParser(lexer.New("функ(x) { x }(5)"))
	progIife := pIife.ParseProgram()
	checkParserErrors(t, pIife)
	ceIife, ok := progIife.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("expected *ast.CallExpression for IIFE, got=%T", progIife.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if _, ok := ceIife.Function.(*ast.FunctionLiteral); !ok {
		t.Fatalf("expected *ast.FunctionLiteral as IIFE callee, got=%T", ceIife.Function)
	}
	if len(ceIife.Arguments) != 1 || !testIntegerLiteral(t, ceIife.Arguments[0], 5) {
		t.Fatalf("unexpected IIFE arguments: %v", ceIife.Arguments)
	}
}

func TestArrayLiteralParsing(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	array, ok := stmt.Expression.(*ast.ArrayLiteral)
	if !ok {
		t.Fatalf("exp not *ast.ArrayLiteral. got=%T", stmt.Expression)
	}

	if len(array.Elements) != 3 {
		t.Fatalf("len(array.Elements) not 3. got=%d", len(array.Elements))
	}

	testIntegerLiteral(t, array.Elements[0], 1)
	testInfixExpression(t, array.Elements[1], 2, "*", 2)
	testInfixExpression(t, array.Elements[2], 3, "+", 3)

	// Empty array
	pe := NewParser(lexer.New("[]"))
	proge := pe.ParseProgram()
	checkParserErrors(t, pe)
	emptyArr, ok := proge.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ArrayLiteral)
	if !ok {
		t.Fatalf("expected *ast.ArrayLiteral for [], got=%T", proge.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if len(emptyArr.Elements) != 0 {
		t.Errorf("expected 0 elements, got=%d", len(emptyArr.Elements))
	}
}

func TestIndexExpressionParsing(t *testing.T) {
	input := "myArray[1 + 1]"

	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	indexExp, ok := stmt.Expression.(*ast.IndexExpression)
	if !ok {
		t.Fatalf("exp not *ast.IndexExpression. got=%T", stmt.Expression)
	}

	if !testIdentifier(t, indexExp.Left, "myArray") {
		return
	}

	if !testInfixExpression(t, indexExp.Index, 1, "+", 1) {
		return
	}
}

func TestHashLiteralParsing(t *testing.T) {
	// Empty hash literal
	pEmpty := NewParser(lexer.New("{}"))
	progEmpty := pEmpty.ParseProgram()
	checkParserErrors(t, pEmpty)
	emptyHash, ok := progEmpty.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expected *ast.HashLiteral, got=%T", progEmpty.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if len(emptyHash.Pairs) != 0 {
		t.Errorf("emptyHash.Pairs has wrong length. got=%d", len(emptyHash.Pairs))
	}

	// String keys preserving exact source order + duplicate keys
	input := `{"бир": 1, "эки": 2, "бир": 3}`
	p := NewParser(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)
	hash, ok := stmt.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("exp is not *ast.HashLiteral. got=%T", stmt.Expression)
	}

	expectedPairs := []struct {
		key string
		val int64
	}{
		{"бир", 1},
		{"эки", 2},
		{"бир", 3},
	}
	if len(hash.Pairs) != len(expectedPairs) {
		t.Fatalf("hash.Pairs has wrong length. want=%d, got=%d", len(expectedPairs), len(hash.Pairs))
	}

	for i, expected := range expectedPairs {
		pair := hash.Pairs[i]
		keyLit, ok := pair.Key.(*ast.StringLiteral)
		if !ok {
			t.Fatalf("pair %d key is not *ast.StringLiteral. got=%T", i, pair.Key)
		}
		if keyLit.Value != expected.key {
			t.Errorf("pair %d key expected %q, got=%q", i, expected.key, keyLit.Value)
		}
		testIntegerLiteral(t, pair.Value, expected.val)
	}

	// Hash literal with expression values
	exprInput := `{"бир": 0 + 1, "эки": 10 - 8, "үч": 15 / 5}`
	pe := NewParser(lexer.New(exprInput))
	proge := pe.ParseProgram()
	checkParserErrors(t, pe)

	hashExpr := proge.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.HashLiteral)
	if len(hashExpr.Pairs) != 3 {
		t.Fatalf("hashExpr.Pairs has wrong length. got=%d", len(hashExpr.Pairs))
	}
	testInfixExpression(t, hashExpr.Pairs[0].Value, 0, "+", 1)
	testInfixExpression(t, hashExpr.Pairs[1].Value, 10, "-", 8)
	testInfixExpression(t, hashExpr.Pairs[2].Value, 15, "/", 5)
}

func TestAssignExpressionParsing(t *testing.T) {
	// Identifier assignment
	p1 := NewParser(lexer.New("x = 10;"))
	prog1 := p1.ParseProgram()
	checkParserErrors(t, p1)

	assign1, ok := prog1.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.AssignExpression)
	if !ok {
		t.Fatalf("expected *ast.AssignExpression, got=%T", prog1.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if !testIdentifier(t, assign1.Target, "x") {
		return
	}
	if !testIntegerLiteral(t, assign1.Value, 10) {
		return
	}

	// Index assignment
	p2 := NewParser(lexer.New("arr[i + 1] = x * 2;"))
	prog2 := p2.ParseProgram()
	checkParserErrors(t, p2)

	assign2, ok := prog2.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.AssignExpression)
	if !ok {
		t.Fatalf("expected *ast.AssignExpression, got=%T", prog2.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	idxTarget, ok := assign2.Target.(*ast.IndexExpression)
	if !ok {
		t.Fatalf("expected *ast.IndexExpression target, got=%T", assign2.Target)
	}
	if !testIdentifier(t, idxTarget.Left, "arr") {
		return
	}
	if !testInfixExpression(t, idxTarget.Index, "i", "+", 1) {
		return
	}
	if !testInfixExpression(t, assign2.Value, "x", "*", 2) {
		return
	}

	// Right-associative chained assignment: a = b = 5 -> (a = (b = 5))
	p3 := NewParser(lexer.New("a = b = 5;"))
	prog3 := p3.ParseProgram()
	checkParserErrors(t, p3)

	outer, ok := prog3.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.AssignExpression)
	if !ok {
		t.Fatalf("expected outer *ast.AssignExpression, got=%T", prog3.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if !testIdentifier(t, outer.Target, "a") {
		return
	}
	inner, ok := outer.Value.(*ast.AssignExpression)
	if !ok {
		t.Fatalf("expected inner *ast.AssignExpression, got=%T", outer.Value)
	}
	if !testIdentifier(t, inner.Target, "b") {
		return
	}
	if !testIntegerLiteral(t, inner.Value, 5) {
		return
	}
}

func TestParserErrorsAndNoInfiniteLoops(t *testing.T) {
	tests := []struct {
		name              string
		input             string
		expectedErrSubstr string
	}{
		{"let missing assign", "сакта x 5;", "expected next token to be ="},
		{"let missing ident", "сакта = 5;", "expected next token to be ИДЕНТИФИКАТОР"},
		{"let eof after assign", "сакта x =", "no prefix parse function for БҮТТҮ"},
		{"let rbrace after assign", "эгер (туура) { сакта x = }", "expected expression after '=', got } instead"},
		{"grouped unclosed", "(1 + 2", "expected next token to be )"},
		{"grouped empty", "()", "no prefix parse function for )"},
		{"if missing lparen", "эгер x < y { x }", "expected next token to be ("},
		{"if unclosed block", "эгер (x < y) { x", "expected next token to be }"},
		{"else unclosed block", "эгер (x < y) { x } же { y", "expected next token to be }"},
		{"else missing lbrace", "эгер (x < y) { x } же 123", "expected next token to be {"},
		{"while missing lparen", "кайтала x < 10 { x }", "expected next token to be ("},
		{"while unclosed block", "кайтала (x < 10) { x", "expected next token to be }"},
		{"func non-ident param", "функ(123) { x }", "expected next token to be ИДЕНТИФИКАТОР"},
		{"func trailing comma", "функ(x, ) { x }", "expected next token to be ИДЕНТИФИКАТОР"},
		{"func missing rparen", "функ(x { x }", "expected next token to be )"},
		{"func eof in params", "функ(x", "expected next token to be )"},
		{"func eof after lparen", "функ(", "expected next token to be ИДЕНТИФИКАТОР"},
		{"func unclosed body", "функ() { x", "expected next token to be }"},
		{"array unclosed", "[1, 2", "expected next token to be ]"},
		{"array eof", "[", "no prefix parse function for БҮТТҮ"},
		{"array trailing comma", "[1, ]", "no prefix parse function for ]"},
		{"index unclosed", "arr[1", "expected next token to be ]"},
		{"index empty", "arr[]", "no prefix parse function for ]"},
		{"call unclosed", "foo(1, 2", "expected next token to be )"},
		{"hash unclosed empty", "{", "expected next token to be }"},
		{"hash unclosed pair", `{"a": 1`, "expected next token to be ,"},
		{"hash unclosed trailing comma", `{"a": 1,`, "expected next token to be }"},
		{"hash missing colon", `{"a" 1}`, "expected next token to be :"},
		{"hash missing value", `{"a":}`, "no prefix parse function for }"},
		{"assign integer target", "5 = 10", "invalid assignment target: *ast.IntegerLiteral"},
		{"assign infix target", "a + b = 10", "invalid assignment target: *ast.InfixExpression"},
		{"assign string target", `"abc" = 1`, "invalid assignment target: *ast.StringLiteral"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(lexer.New(tt.input))
			program := p.ParseProgram()

			// Ensure String() never panics on partially parsed programs
			_ = program.String()

			errs := p.Errors()
			if len(errs) == 0 {
				t.Fatalf("input %q: expected parser errors, got none", tt.input)
			}

			found := false
			for _, e := range errs {
				if strings.Contains(e, tt.expectedErrSubstr) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("input %q: expected error containing %q, got %v", tt.input, tt.expectedErrSubstr, errs)
			}
		})
	}
}

func TestErrorPositionDiagnostics(t *testing.T) {
	overflowFloat := strings.Repeat("9", 400) + ".0"

	tests := []struct {
		name        string
		input       string
		expectedErr string
	}{
		{
			name:        "peekError on line 2",
			input:       "сакта x = 1;\nсакта y 2;",
			expectedErr: "[2:9] expected next token to be =, got БҮТҮН_САН instead",
		},
		{
			name:        "let rbrace after assign on line 2",
			input:       "эгер (туура) {\n  сакта x = }",
			expectedErr: "[2:13] expected expression after '=', got } instead",
		},
		{
			name:        "noPrefixParseFnError on line 3",
			input:       "сакта a = 1;\nсакта b = 2;\n  )",
			expectedErr: "[3:3] no prefix parse function for ) found",
		},
		{
			name:        "parseBlockStatement unexpected EOF",
			input:       "эгер (туура) {\n  x",
			expectedErr: "[2:4] expected next token to be }, got БҮТТҮ instead",
		},
		{
			name:        "invalid assign target on line 2",
			input:       "сакта a = 1;\n5 = 10;",
			expectedErr: "[2:3] invalid assignment target: *ast.IntegerLiteral",
		},
		{
			name:        "invalid compound assign target on line 2",
			input:       "сакта a = 1;\n5 += 10;",
			expectedErr: "[2:3] invalid assignment target: *ast.IntegerLiteral",
		},
		{
			name:        "integer parse overflow on line 2",
			input:       "сакта x = 1;\n99999999999999999999999999999999;",
			expectedErr: `[2:1] wasn't able to parse "99999999999999999999999999999999" as integer`,
		},
		{
			name:        "float parse overflow on line 2",
			input:       "сакта x = 1;\n" + overflowFloat + ";",
			expectedErr: fmt.Sprintf("[2:1] wasn't able to parse %q as float", overflowFloat),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(lexer.New(tt.input))
			program := p.ParseProgram()
			_ = program.String()

			errs := p.Errors()
			if len(errs) == 0 {
				t.Fatalf("input %q: expected parser errors, got none", tt.input)
			}

			found := false
			for _, e := range errs {
				if e == tt.expectedErr {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("input %q: expected exact error %q, got %v", tt.input, tt.expectedErr, errs)
			}
		})
	}

	// Verify addError formatting when Column == 0 and when Line == 0
	p := NewParser(lexer.New(""))
	p.addError(token.Token{Line: 4, Column: 0}, "line only %d", 1)
	p.addError(token.Token{Line: 0, Column: 0}, "no pos")
	if len(p.Errors()) != 2 {
		t.Fatalf("expected 2 errors, got=%d", len(p.Errors()))
	}
	if p.Errors()[0] != "[4] line only 1" {
		t.Errorf("expected '[4] line only 1', got %q", p.Errors()[0])
	}
	if p.Errors()[1] != "no pos" {
		t.Errorf("expected 'no pos', got %q", p.Errors()[1])
	}
}

func TestFloatLiteralParsing(t *testing.T) {
	tests := []struct {
		input           string
		expectedValue   float64
		expectedLiteral string
	}{
		{"3.14;", 3.14, "3.14"},
		{"0.5", 0.5, "0.5"},
		{"123.456;", 123.456, "123.456"},
		{"0.0;", 0.0, "0.0"},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("input %q: expected 1 statement, got=%d", tt.input, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("input %q: expected *ast.ExpressionStatement, got=%T", tt.input, program.Statements[0])
		}

		fl, ok := stmt.Expression.(*ast.FloatLiteral)
		if !ok {
			t.Fatalf("input %q: expected *ast.FloatLiteral, got=%T", tt.input, stmt.Expression)
		}

		if fl.Value != tt.expectedValue {
			t.Errorf("input %q: fl.Value expected %v, got=%v", tt.input, tt.expectedValue, fl.Value)
		}
		if fl.TokenLiteral() != tt.expectedLiteral {
			t.Errorf("input %q: fl.TokenLiteral() expected %q, got=%q", tt.input, tt.expectedLiteral, fl.TokenLiteral())
		}
		if fl.String() != tt.expectedLiteral {
			t.Errorf("input %q: fl.String() expected %q, got=%q", tt.input, tt.expectedLiteral, fl.String())
		}
	}

	// Prefix negation and infix expression with floats
	pExpr := NewParser(lexer.New("-1.5 + 2.25 * 4.0;"))
	progExpr := pExpr.ParseProgram()
	checkParserErrors(t, pExpr)
	if progExpr.String() != "((-1.5) + (2.25 * 4.0))" {
		t.Errorf("unexpected float expression AST string: got=%q", progExpr.String())
	}

	// Let statement with float
	pLet := NewParser(lexer.New("сакта pi = 3.14159;"))
	progLet := pLet.ParseProgram()
	checkParserErrors(t, pLet)
	letStmt, ok := progLet.Statements[0].(*ast.LetStatement)
	if !ok {
		t.Fatalf("expected *ast.LetStatement, got=%T", progLet.Statements[0])
	}
	fl, ok := letStmt.Value.(*ast.FloatLiteral)
	if !ok || fl.Value != 3.14159 {
		t.Fatalf("expected FloatLiteral 3.14159, got=%T (%v)", letStmt.Value, letStmt.Value)
	}

	// Overflow float literal produces error
	huge := strings.Repeat("9", 400) + ".5"
	pErr := NewParser(lexer.New(huge))
	_ = pErr.ParseProgram()
	if len(pErr.Errors()) == 0 {
		t.Fatalf("expected error for overflow float literal, got none")
	}
	if !strings.Contains(pErr.Errors()[0], "as float") {
		t.Errorf("expected float parse error, got %q", pErr.Errors()[0])
	}
}

func TestBreakAndContinueStatements(t *testing.T) {
	// Standalone break & continue with and without semicolons
	tests := []struct {
		input           string
		expectedKind    string
		expectedLiteral string
		expectedString  string
	}{
		{"токтот;", "break", "токтот", "токтот;"},
		{"токтот", "break", "токтот", "токтот;"},
		{"улант;", "continue", "улант", "улант;"},
		{"улант", "continue", "улант", "улант;"},
	}

	for _, tt := range tests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("input %q: expected 1 statement, got=%d", tt.input, len(program.Statements))
		}

		stmt := program.Statements[0]
		switch tt.expectedKind {
		case "break":
			if _, ok := stmt.(*ast.BreakStatement); !ok {
				t.Fatalf("input %q: expected *ast.BreakStatement, got=%T", tt.input, stmt)
			}
		case "continue":
			if _, ok := stmt.(*ast.ContinueStatement); !ok {
				t.Fatalf("input %q: expected *ast.ContinueStatement, got=%T", tt.input, stmt)
			}
		}

		if stmt.TokenLiteral() != tt.expectedLiteral {
			t.Errorf("input %q: TokenLiteral expected %q, got=%q", tt.input, tt.expectedLiteral, stmt.TokenLiteral())
		}
		if stmt.String() != tt.expectedString {
			t.Errorf("input %q: String expected %q, got=%q", tt.input, tt.expectedString, stmt.String())
		}
	}

	// Inside while loop (with and without semicolons, followed by more statements)
	loopInput := `кайтала (туура) {
		эгер (i == 2) { улант }
		эгер (i == 5) { токтот; }
		улант;
		токтот
	}`
	p := NewParser(lexer.New(loopInput))
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("expected 1 top-level statement, got=%d", len(program.Statements))
	}
	we, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.WhileExpression)
	if !ok {
		t.Fatalf("expected *ast.WhileExpression, got=%T", program.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	if len(we.Body.Statements) != 4 {
		t.Fatalf("expected 4 statements in while body, got=%d", len(we.Body.Statements))
	}

	if1 := we.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if _, ok := if1.Consequence.Statements[0].(*ast.ContinueStatement); !ok {
		t.Fatalf("expected *ast.ContinueStatement inside first if, got=%T", if1.Consequence.Statements[0])
	}
	if2 := we.Body.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if _, ok := if2.Consequence.Statements[0].(*ast.BreakStatement); !ok {
		t.Fatalf("expected *ast.BreakStatement inside second if, got=%T", if2.Consequence.Statements[0])
	}
	if _, ok := we.Body.Statements[2].(*ast.ContinueStatement); !ok {
		t.Fatalf("expected *ast.ContinueStatement as 3rd statement, got=%T", we.Body.Statements[2])
	}
	if _, ok := we.Body.Statements[3].(*ast.BreakStatement); !ok {
		t.Fatalf("expected *ast.BreakStatement as 4th statement, got=%T", we.Body.Statements[3])
	}
}

func TestCompoundAssignExpressionParsing(t *testing.T) {
	// All 5 compound assignment operators on identifiers
	opTests := []struct {
		input    string
		target   string
		operator string
		value    int64
	}{
		{"x += 5;", "x", "+=", 5},
		{"x -= 3;", "x", "-=", 3},
		{"x *= 2;", "x", "*=", 2},
		{"x /= 4;", "x", "/=", 4},
		{"x %= 7;", "x", "%=", 7},
	}

	for _, tt := range opTests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("input %q: expected 1 statement, got=%d", tt.input, len(program.Statements))
		}
		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("input %q: expected *ast.ExpressionStatement, got=%T", tt.input, program.Statements[0])
		}
		ca, ok := stmt.Expression.(*ast.CompoundAssignExpression)
		if !ok {
			t.Fatalf("input %q: expected *ast.CompoundAssignExpression, got=%T", tt.input, stmt.Expression)
		}
		if ca.Operator != tt.operator {
			t.Errorf("input %q: Operator expected %q, got=%q", tt.input, tt.operator, ca.Operator)
		}
		if ca.TokenLiteral() != tt.operator {
			t.Errorf("input %q: TokenLiteral expected %q, got=%q", tt.input, tt.operator, ca.TokenLiteral())
		}
		if !testIdentifier(t, ca.Target, tt.target) {
			return
		}
		if !testIntegerLiteral(t, ca.Value, tt.value) {
			return
		}
	}

	// Index expression targets with compound assignment
	pIdx := NewParser(lexer.New("arr[i + 1] *= x + 2;"))
	progIdx := pIdx.ParseProgram()
	checkParserErrors(t, pIdx)
	caIdx, ok := progIdx.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CompoundAssignExpression)
	if !ok {
		t.Fatalf("expected *ast.CompoundAssignExpression, got=%T", progIdx.Statements[0].(*ast.ExpressionStatement).Expression)
	}
	idxTarget, ok := caIdx.Target.(*ast.IndexExpression)
	if !ok {
		t.Fatalf("expected *ast.IndexExpression target, got=%T", caIdx.Target)
	}
	if !testIdentifier(t, idxTarget.Left, "arr") {
		return
	}
	if !testInfixExpression(t, idxTarget.Index, "i", "+", 1) {
		return
	}
	if caIdx.Operator != "*=" {
		t.Errorf("expected operator '*=', got=%q", caIdx.Operator)
	}
	if !testInfixExpression(t, caIdx.Value, "x", "+", 2) {
		return
	}

	// Right-associativity and precedence
	precTests := []struct {
		input    string
		expected string
	}{
		{"a += b += 5", "(a += (b += 5))"},
		{"a -= b *= c", "(a -= (b *= c))"},
		{"a += b = 5", "(a += (b = 5))"},
		{"a = b /= 2", "(a = (b /= 2))"},
		{"a += b + c * d", "(a += (b + (c * d)))"},
		{"a -= b || c && d", "(a -= (b || (c && d)))"},
		{"arr[0] %= k + 1", "((arr[0]) %= (k + 1))"},
	}

	for _, tt := range precTests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		actual := program.String()
		if actual != tt.expected {
			t.Errorf("input %q: expected=%q, got=%q", tt.input, tt.expected, actual)
		}
	}

	// Invalid targets for compound assignment
	invalidTests := []struct {
		input             string
		expectedErrSubstr string
	}{
		{"5 += 1", "invalid assignment target: *ast.IntegerLiteral"},
		{"a + b -= 2", "invalid assignment target: *ast.InfixExpression"},
		{`"abc" *= 3`, "invalid assignment target: *ast.StringLiteral"},
		{"туура /= 1", "invalid assignment target: *ast.Boolean"},
		{"3.14 %= 2", "invalid assignment target: *ast.FloatLiteral"},
	}

	for _, tt := range invalidTests {
		p := NewParser(lexer.New(tt.input))
		program := p.ParseProgram()
		_ = program.String()

		errs := p.Errors()
		if len(errs) == 0 {
			t.Fatalf("input %q: expected error, got none", tt.input)
		}
		found := false
		for _, e := range errs {
			if strings.Contains(e, tt.expectedErrSubstr) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("input %q: expected error containing %q, got %v", tt.input, tt.expectedErrSubstr, errs)
		}
	}
}

func TestForExpressionParsing(t *testing.T) {
	// 1. Full for loop with let init, condition, and compound assign post
	t.Run("full let init", func(t *testing.T) {
		input := `үчүн (сакта i = 0; i < 10; i += 1) { sum += i; }`
		p := NewParser(lexer.New(input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("expected 1 statement, got=%d", len(program.Statements))
		}
		fe, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ForExpression)
		if !ok {
			t.Fatalf("expected *ast.ForExpression, got=%T", program.Statements[0].(*ast.ExpressionStatement).Expression)
		}
		if fe.TokenLiteral() != "үчүн" {
			t.Errorf("expected TokenLiteral 'үчүн', got=%q", fe.TokenLiteral())
		}

		// Init
		if !testLetStatement(t, fe.Init, "i") {
			return
		}
		if !testIntegerLiteral(t, fe.Init.(*ast.LetStatement).Value, 0) {
			return
		}

		// Condition
		if !testInfixExpression(t, fe.Condition, "i", "<", 10) {
			return
		}

		// Post
		postStmt, ok := fe.Post.(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("expected *ast.ExpressionStatement post, got=%T", fe.Post)
		}
		postCA, ok := postStmt.Expression.(*ast.CompoundAssignExpression)
		if !ok {
			t.Fatalf("expected *ast.CompoundAssignExpression post, got=%T", postStmt.Expression)
		}
		if !testIdentifier(t, postCA.Target, "i") || postCA.Operator != "+=" || !testIntegerLiteral(t, postCA.Value, 1) {
			return
		}

		// Body
		if len(fe.Body.Statements) != 1 {
			t.Fatalf("expected 1 body statement, got=%d", len(fe.Body.Statements))
		}
		bodyCA, ok := fe.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CompoundAssignExpression)
		if !ok {
			t.Fatalf("expected *ast.CompoundAssignExpression in body, got=%T", fe.Body.Statements[0])
		}
		if !testIdentifier(t, bodyCA.Target, "sum") || bodyCA.Operator != "+=" || !testIdentifier(t, bodyCA.Value, "i") {
			return
		}
	})

	// 2. Expression init
	t.Run("expression init", func(t *testing.T) {
		input := `үчүн (i = 0; i < 5; i = i + 1) { x }`
		p := NewParser(lexer.New(input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		fe := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ForExpression)
		initStmt, ok := fe.Init.(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("expected *ast.ExpressionStatement init, got=%T", fe.Init)
		}
		initAssign, ok := initStmt.Expression.(*ast.AssignExpression)
		if !ok {
			t.Fatalf("expected *ast.AssignExpression init, got=%T", initStmt.Expression)
		}
		if !testIdentifier(t, initAssign.Target, "i") || !testIntegerLiteral(t, initAssign.Value, 0) {
			return
		}
		if !testInfixExpression(t, fe.Condition, "i", "<", 5) {
			return
		}
		postAssign, ok := fe.Post.(*ast.ExpressionStatement).Expression.(*ast.AssignExpression)
		if !ok {
			t.Fatalf("expected *ast.AssignExpression post, got=%T", fe.Post)
		}
		if !testIdentifier(t, postAssign.Target, "i") || !testInfixExpression(t, postAssign.Value, "i", "+", 1) {
			return
		}
		if len(fe.Body.Statements) != 1 {
			t.Fatalf("expected 1 body statement, got=%d", len(fe.Body.Statements))
		}
	})

	// 3. Omitted clauses combinations
	t.Run("omitted clauses", func(t *testing.T) {
		cases := []struct {
			name     string
			input    string
			hasInit  bool
			hasCond  bool
			hasPost  bool
			bodyLen  int
			expected string
		}{
			{"all omitted", `үчүн (;;) {}`, false, false, false, 0, "үчүн (; ; ) "},
			{"all omitted spaced with break", `үчүн ( ; ; ) { токтот; }`, false, false, false, 1, "үчүн (; ; ) токтот;"},
			{"omitted init", `үчүн (; i < 10; i += 1) { x }`, false, true, true, 1, "үчүн (; (i < 10); (i += 1)) x"},
			{"omitted cond", `үчүн (сакта i = 0; ; i += 1) { токтот }`, true, false, true, 1, "үчүн (сакта i = 0; ; (i += 1)) токтот;"},
			{"omitted post", `үчүн (сакта i = 0; i < 10; ) { i += 1 }`, true, true, false, 1, "үчүн (сакта i = 0; (i < 10); ) (i += 1)"},
			{"only init", `үчүн (сакта i = 0; ; ) { токтот; }`, true, false, false, 1, "үчүн (сакта i = 0; ; ) токтот;"},
			{"only cond", `үчүн (; i < 3; ) { i += 1; }`, false, true, false, 1, "үчүн (; (i < 3); ) (i += 1)"},
			{"only post", `үчүн (; ; i += 1) { токтот; }`, false, false, true, 1, "үчүн (; ; (i += 1)) токтот;"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p := NewParser(lexer.New(tc.input))
				program := p.ParseProgram()
				checkParserErrors(t, p)

				if len(program.Statements) != 1 {
					t.Fatalf("expected 1 statement, got=%d", len(program.Statements))
				}
				fe, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ForExpression)
				if !ok {
					t.Fatalf("expected *ast.ForExpression, got=%T", program.Statements[0].(*ast.ExpressionStatement).Expression)
				}
				if (fe.Init != nil) != tc.hasInit {
					t.Errorf("Init presence: want %t, got %t", tc.hasInit, fe.Init != nil)
				}
				if (fe.Condition != nil) != tc.hasCond {
					t.Errorf("Condition presence: want %t, got %t", tc.hasCond, fe.Condition != nil)
				}
				if (fe.Post != nil) != tc.hasPost {
					t.Errorf("Post presence: want %t, got %t", tc.hasPost, fe.Post != nil)
				}
				if len(fe.Body.Statements) != tc.bodyLen {
					t.Errorf("Body length: want %d, got %d", tc.bodyLen, len(fe.Body.Statements))
				}
				if program.String() != tc.expected {
					t.Errorf("String(): want %q, got %q", tc.expected, program.String())
				}
			})
		}
	})

	// 4. Nested for-loops with break, continue, and trailing statements
	t.Run("nested for loops", func(t *testing.T) {
		input := `
			сакта total = 0;
			үчүн (сакта i = 0; i < 3; i += 1) {
				үчүн (сакта j = 0; j < 3; j += 1) {
					эгер (j == 1) { улант; }
					эгер (j == 2) { токтот; }
					total += 1;
				}
				total += 10;
			}
			total;
		`
		p := NewParser(lexer.New(input))
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 3 {
			t.Fatalf("expected 3 top-level statements, got=%d", len(program.Statements))
		}
		outerFor, ok := program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.ForExpression)
		if !ok {
			t.Fatalf("expected outer *ast.ForExpression, got=%T", program.Statements[1])
		}
		if len(outerFor.Body.Statements) != 2 {
			t.Fatalf("expected 2 statements in outer for body, got=%d", len(outerFor.Body.Statements))
		}
		innerFor, ok := outerFor.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ForExpression)
		if !ok {
			t.Fatalf("expected inner *ast.ForExpression, got=%T", outerFor.Body.Statements[0])
		}
		if len(innerFor.Body.Statements) != 3 {
			t.Fatalf("expected 3 statements in inner for body, got=%d", len(innerFor.Body.Statements))
		}
		if !testIdentifier(t, program.Statements[2].(*ast.ExpressionStatement).Expression, "total") {
			return
		}
	})

	// 5. Malformed and EOF error cases (must report errors, never hang or panic)
	errorCases := []struct {
		name              string
		input             string
		expectedErrSubstr string
	}{
		{"missing lparen", "үчүн сакта i = 0; i < 10; i += 1) {}", "expected next token to be ("},
		{"missing semicolon after let init", "үчүн (сакта i = 0 i < 10; i += 1) {}", "expected next token to be ;"},
		{"missing semicolon after expr init", "үчүн (i = 0 i < 10; i += 1) {}", "expected next token to be ;"},
		{"invalid let init missing ident", "үчүн (сакта = 0; i < 10; i += 1) {}", "expected next token to be ИДЕНТИФИКАТОР"},
		{"let init missing value", "үчүн (сакта i = ; i < 10; i += 1) {}", "no prefix parse function for ;"},
		{"missing second semicolon", "үчүн (сакта i = 0; i < 10) {}", "expected next token to be ;"},
		{"only one semicolon", "үчүн (;) {}", "no prefix parse function for )"},
		{"extra semicolon in post", "үчүн (;;;) {}", "no prefix parse function for ;"},
		{"let disallowed in post", "үчүн (;; сакта i = 1) {}", "no prefix parse function for САКТА"},
		{"trailing semicolon in post", "үчүн (;; i += 1;) {}", "expected next token to be )"},
		{"missing rparen after post", "үчүн (;; i += 1 { }", "expected next token to be )"},
		{"missing lbrace", "үчүн (;;) x", "expected next token to be {"},
		{"unclosed body", "үчүн (;;) { x", "expected next token to be }"},
		{"eof after for", "үчүн", "expected next token to be ("},
		{"eof after lparen", "үчүн (", "no prefix parse function for БҮТТҮ"},
		{"eof inside let init", "үчүн (сакта", "expected next token to be ИДЕНТИФИКАТОР"},
		{"eof after first semicolon", "үчүн (сакта i = 0;", "no prefix parse function for БҮТТҮ"},
		{"eof after second semicolon", "үчүн (сакта i = 0; i < 10;", "no prefix parse function for БҮТТҮ"},
		{"eof after post", "үчүн (сакта i = 0; i < 10; i += 1", "expected next token to be )"},
		{"eof after rparen", "үчүн (;;)", "expected next token to be {"},
	}

	for _, tc := range errorCases {
		t.Run("error/"+tc.name, func(t *testing.T) {
			p := NewParser(lexer.New(tc.input))
			program := p.ParseProgram()
			_ = program.String()

			errs := p.Errors()
			if len(errs) == 0 {
				t.Fatalf("input %q: expected parser errors, got none", tc.input)
			}

			found := false
			for _, e := range errs {
				if strings.Contains(e, tc.expectedErrSubstr) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("input %q: expected error containing %q, got %v", tc.input, tc.expectedErrSubstr, errs)
			}
		})
	}
}
