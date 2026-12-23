package formatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/parser"
)

func mustParse(t *testing.T, src string) *ast.Program {
	t.Helper()
	l := lexer.New(src)
	p := parser.NewParser(l)
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("unexpected parse errors for %q:\n%s", src, strings.Join(p.Errors(), "\n"))
	}
	return prog
}

func assertFormat(t *testing.T, input, expected string) {
	t.Helper()
	got, err := Format(input)
	if err != nil {
		t.Fatalf("Format(%q) returned error: %v", input, err)
	}
	if got != expected {
		t.Fatalf("Format(%q):\ngot:\n%q\nwant:\n%q", input, got, expected)
	}
	// Verify idempotency.
	got2, err := Format(got)
	if err != nil {
		t.Fatalf("Format(Format(%q)) returned error: %v", input, err)
	}
	if got2 != got {
		t.Fatalf("not idempotent for %q:\nfirst:\n%q\nsecond:\n%q", input, got, got2)
	}
}

func assertRoundTripAST(t *testing.T, input string) {
	t.Helper()
	origAST := mustParse(t, input)
	formatted, err := Format(input)
	if err != nil {
		t.Fatalf("Format(%q) returned error: %v", input, err)
	}
	reparsedAST := mustParse(t, formatted)
	if origAST.String() != reparsedAST.String() {
		t.Fatalf("AST mismatch after Format(%q):\nformatted:\n%s\norig AST:     %s\nreparsed AST: %s",
			input, formatted, origAST.String(), reparsedAST.String())
	}
	// Verify idempotency as well.
	formatted2, err := Format(formatted)
	if err != nil {
		t.Fatalf("second Format failed: %v", err)
	}
	if formatted2 != formatted {
		t.Fatalf("not idempotent:\nfirst:\n%q\nsecond:\n%q", formatted, formatted2)
	}
}

func TestEmptyAndCommentOnlyInput(t *testing.T) {
	cases := []string{
		"",
		"   \n\t\r\n  ",
		"// бир сап комментарий",
		"// line 1\n// line 2\n",
		"/* блок комментарий */",
		"/* a */ // b\n   /* c */",
	}
	for _, tc := range cases {
		got, err := Format(tc)
		if err != nil {
			t.Fatalf("Format(%q) unexpected error: %v", tc, err)
		}
		if got != "" {
			t.Fatalf("Format(%q) = %q, want empty string", tc, got)
		}
	}

	if got := FormatProgram(nil); got != "" {
		t.Fatalf("FormatProgram(nil) = %q, want empty", got)
	}
	if got := FormatProgram(&ast.Program{}); got != "" {
		t.Fatalf("FormatProgram(empty) = %q, want empty", got)
	}
	if got := FormatProgram(&ast.Program{Statements: []ast.Statement{nil, &ast.ExpressionStatement{}}}); got != "" {
		t.Fatalf("FormatProgram(nil stmts) = %q, want empty", got)
	}
}

func TestParseErrors(t *testing.T) {
	invalidInputs := []string{
		"сакта = 5;",
		"эгер (x { 1; }",
		"функ (a, ) {}",
		"үчүн (сакта i = 0; i < 10) {}",
		`"unterminated string`,
		"1 + = 2;",
	}
	for _, input := range invalidInputs {
		got, err := Format(input)
		if err == nil {
			t.Fatalf("Format(%q) expected error, got output %q", input, got)
		}
		if got != "" {
			t.Fatalf("Format(%q) on error returned non-empty output %q", input, got)
		}
		if !strings.Contains(err.Error(), "parse errors:") {
			t.Fatalf("Format(%q) error %q missing 'parse errors:' prefix", input, err.Error())
		}
	}
}

func TestStatementsAndLiterals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "let integer",
			input:    "сакта   x=42",
			expected: "сакта x = 42;\n",
		},
		{
			name:     "let float",
			input:    "сакта пи = 3.1415",
			expected: "сакта пи = 3.1415;\n",
		},
		{
			name:     "booleans and null",
			input:    "сакта а=туура;сакта б=ката;сакта в=бош",
			expected: "сакта а = туура;\nсакта б = ката;\nсакта в = бош;\n",
		},
		{
			name:     "return with value and bare return",
			input:    "функ f(x){эгер(x){кайтар}кайтар x+1}",
			expected: "функ f(x) {\n    эгер (x) {\n        кайтар;\n    }\n    кайтар x + 1;\n}\n",
		},
		{
			name:     "break and continue",
			input:    "кайтала(туура){эгер(a){улант}токтот}",
			expected: "кайтала (туура) {\n    эгер (a) {\n        улант;\n    }\n    токтот;\n}\n",
		},
		{
			name:     "arrays and hashes",
			input:    `сакта a=[1,2,3];сакта b=[];сакта h={"а":1,"б":2};сакта eh={}`,
			expected: "сакта a = [1, 2, 3];\nсакта b = [];\nсакта h = {\"а\": 1, \"б\": 2};\nсакта eh = {};\n",
		},
		{
			name:     "index and call expressions",
			input:    `a[0];a[0][1];f();f(1,2,3);f(x)[0];a[0](x);f(x)(y)`,
			expected: "a[0];\na[0][1];\nf();\nf(1, 2, 3);\nf(x)[0];\na[0](x);\nf(x)(y);\n",
		},
		{
			name:     "named function omits semicolon, anonymous keeps semicolon",
			input:    "функ салам(ат){кайтар ат}\nфунк(x){кайтар x}",
			expected: "функ салам(ат) {\n    кайтар ат;\n}\nфунк(x) {\n    кайтар x;\n};\n",
		},
		{
			name:     "empty blocks",
			input:    "функ f(){}эгер(туура){}же{}кайтала(ката){}үчүн(;;){}",
			expected: "функ f() {}\nэгер (туура) {} же {}\nкайтала (ката) {}\nүчүн (; ; ) {}\n",
		},
		{
			name:     "assignments and compound assignments",
			input:    "x=1;x+=2;x-=3;x*=4;x/=5;x%=6;a[0]=7;a[0]+=8;a=b=c;a+=b=c",
			expected: "x = 1;\nx += 2;\nx -= 3;\nx *= 4;\nx /= 5;\nx %= 6;\na[0] = 7;\na[0] += 8;\na = b = c;\na += b = c;\n",
		},
		{
			name:     "comments are stripped cleanly",
			input:    "// header\nсакта x = 1; /* inline */ // trailing\nсакта y = 2;",
			expected: "сакта x = 1;\nсакта y = 2;\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertFormat(t, tc.input, tc.expected)
			assertRoundTripAST(t, tc.input)
		})
	}
}

func TestFunctionKeywordCanonicalization(t *testing.T) {
	input := "функция кош(а, б) { кайтар а + б; }\nсакта f = функция(x) { кайтар x * 2; };"
	expected := "функ кош(а, б) {\n    кайтар а + б;\n}\nсакта f = функ(x) {\n    кайтар x * 2;\n};\n"
	assertFormat(t, input, expected)

	// Re-parsed formatted output uses canonical "функ" and matches structure.
	prog := mustParse(t, expected)
	if len(prog.Statements) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(prog.Statements))
	}
	fnStmt, ok := prog.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expected ExpressionStatement, got %T", prog.Statements[0])
	}
	fnLit, ok := fnStmt.Expression.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("expected FunctionLiteral, got %T", fnStmt.Expression)
	}
	if fnLit.TokenLiteral() != "функ" || fnLit.Name != "кош" || len(fnLit.Parameters) != 2 {
		t.Fatalf("unexpected function literal after canonicalization: %+v", fnLit)
	}
}

func TestIfElseIfChains(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:  "if else-if else chain",
			input: `эгер(x<0){кайтар -1}же эгер(x==0){кайтар 0}же эгер(x<10){кайтар 1}же{кайтар 2}`,
			expected: strings.Join([]string{
				"эгер (x < 0) {",
				"    кайтар -1;",
				"} же эгер (x == 0) {",
				"    кайтар 0;",
				"} же эгер (x < 10) {",
				"    кайтар 1;",
				"} же {",
				"    кайтар 2;",
				"}",
			}, "\n") + "\n",
		},
		{
			name:  "if else-if without trailing else",
			input: `эгер(a){1}же эгер(b){2}`,
			expected: strings.Join([]string{
				"эгер (a) {",
				"    1;",
				"} же эгер (b) {",
				"    2;",
				"}",
			}, "\n") + "\n",
		},
		{
			name:  "if in expression position keeps let semicolon",
			input: `функ баалоо(балл){сакта баа=эгер(балл>=90){"Эң жакшы"}же эгер(балл>=70){"Жакшы"}же{"Жетишсиз"};кайтар баа}`,
			expected: strings.Join([]string{
				"функ баалоо(балл) {",
				"    сакта баа = эгер (балл >= 90) {",
				"        \"Эң жакшы\";",
				"    } же эгер (балл >= 70) {",
				"        \"Жакшы\";",
				"    } же {",
				"        \"Жетишсиз\";",
				"    };",
				"    кайтар баа;",
				"}",
			}, "\n") + "\n",
		},
		{
			name:  "else wrapping single if unwraps to else-if",
			input: `эгер(a){1}же{эгер(b){2}же{3}}`,
			expected: strings.Join([]string{
				"эгер (a) {",
				"    1;",
				"} же эгер (b) {",
				"    2;",
				"} же {",
				"    3;",
				"}",
			}, "\n") + "\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertFormat(t, tc.input, tc.expected)
			assertRoundTripAST(t, tc.input)
		})
	}
}

func TestForLoopAllCombinations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "let init, cond, post",
			input:    "үчүн(сакта i=0;i<10;i+=1){сумма+=i}",
			expected: "үчүн (сакта i = 0; i < 10; i += 1) {\n    сумма += i;\n}\n",
		},
		{
			name:     "expr init, cond, post",
			input:    "үчүн(i=0;i<10;i=i+1){сумма+=i}",
			expected: "үчүн (i = 0; i < 10; i = i + 1) {\n    сумма += i;\n}\n",
		},
		{
			name:     "no init",
			input:    "үчүн(;i<10;i+=1){сумма+=i}",
			expected: "үчүн (; i < 10; i += 1) {\n    сумма += i;\n}\n",
		},
		{
			name:     "no cond",
			input:    "үчүн(сакта i=0;;i+=1){эгер(i>5){токтот}}",
			expected: "үчүн (сакта i = 0; ; i += 1) {\n    эгер (i > 5) {\n        токтот;\n    }\n}\n",
		},
		{
			name:     "no post",
			input:    "үчүн(сакта i=0;i<10;){i+=1}",
			expected: "үчүн (сакта i = 0; i < 10; ) {\n    i += 1;\n}\n",
		},
		{
			name:     "cond only",
			input:    "үчүн(;i<10;){i+=1}",
			expected: "үчүн (; i < 10; ) {\n    i += 1;\n}\n",
		},
		{
			name:     "init only",
			input:    "үчүн(сакта i=0;;){токтот}",
			expected: "үчүн (сакта i = 0; ; ) {\n    токтот;\n}\n",
		},
		{
			name:     "post only",
			input:    "үчүн(;;i+=1){токтот}",
			expected: "үчүн (; ; i += 1) {\n    токтот;\n}\n",
		},
		{
			name:     "all omitted",
			input:    "үчүн(;;){токтот}",
			expected: "үчүн (; ; ) {\n    токтот;\n}\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertFormat(t, tc.input, tc.expected)
			if strings.Contains(tc.expected, ";;") {
				t.Fatalf("unexpected double semicolon in %q", tc.expected)
			}
			assertRoundTripAST(t, tc.input)
		})
	}
}

func TestPrecedenceAndParenthesization(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "multiplication binds tighter than addition",
			input:    "a + b * c;",
			expected: "a + b * c;\n",
		},
		{
			name:     "parenthesized addition inside multiplication",
			input:    "(a + b) * c;",
			expected: "(a + b) * c;\n",
		},
		{
			name:     "right-grouped subtraction preserved",
			input:    "a - (b - c);",
			expected: "a - (b - c);\n",
		},
		{
			name:     "right-grouped addition inside subtraction preserved",
			input:    "a - (b + c);",
			expected: "a - (b + c);\n",
		},
		{
			name:     "left-grouped subtraction strips redundant parens",
			input:    "(a - b) - c;",
			expected: "a - b - c;\n",
		},
		{
			name:     "right-grouped addition preserved for AST equivalence",
			input:    "a + (b + c);",
			expected: "a + (b + c);\n",
		},
		{
			name:     "right-grouped multiplication inside division preserved",
			input:    "a / (b * c);",
			expected: "a / (b * c);\n",
		},
		{
			name:     "modulo and division precedence",
			input:    "(a % b) / (c * d);",
			expected: "a % b / (c * d);\n",
		},
		{
			name:     "logical and/or precedence",
			input:    "a || b && c; (a || b) && c; a && (b && c);",
			expected: "a || b && c;\n(a || b) && c;\na && (b && c);\n",
		},
		{
			name:     "equality and comparison precedence",
			input:    "a < b == c >= d; (a == b) < c; a == (b != c);",
			expected: "a < b == c >= d;\n(a == b) < c;\na == (b != c);\n",
		},
		{
			name:     "prefix over infix requires parens",
			input:    "-(a + b); !(a && b); !(a == b); -a + b; !a && b;",
			expected: "-(a + b);\n!(a && b);\n!(a == b);\n-a + b;\n!a && b;\n",
		},
		{
			name:     "nested prefix operators",
			input:    "!!x; --x; -!x; !-x; -a[0]; -f(x);",
			expected: "!!x;\n--x;\n-!x;\n!-x;\n-a[0];\n-f(x);\n",
		},
		{
			name:     "index on prefix or infix requires parens",
			input:    "(-a)[0]; (a + b)[0]; (-f(x))[0];",
			expected: "(-a)[0];\n(a + b)[0];\n(-f(x))[0];\n",
		},
		{
			name:     "call on anonymous function or prefix requires parens",
			input:    "(функ(x) { кайтар x; })(5); (-f)(1); (a + b)(1);",
			expected: "(функ(x) {\n    кайтар x;\n})(5);\n(-f)(1);\n(a + b)(1);\n",
		},
		{
			name:     "assignment inside higher-precedence parent",
			input:    "x = (y = 5) + 1; (a = b)[0]; -(a = b); (a += 1) * 2;",
			expected: "x = (y = 5) + 1;\n(a = b)[0];\n-(a = b);\n(a += 1) * 2;\n",
		},
		{
			name:     "assignment of function and if does not add outer parens",
			input:    "f = функ(x) { кайтар x; }; v = эгер (c) { 1; } же { 2; };",
			expected: "f = функ(x) {\n    кайтар x;\n};\nv = эгер (c) {\n    1;\n} же {\n    2;\n};\n",
		},
		{
			name:     "redundant outer parens stripped",
			input:    "((1 + 2)); (((x))); сакта a = ((3 * 4));",
			expected: "1 + 2;\nx;\nсакта a = 3 * 4;\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertFormat(t, tc.input, tc.expected)
			assertRoundTripAST(t, tc.input)
		})
	}
}

func TestStringEscapesRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{
			name:     "empty string",
			value:    "",
			expected: `""`,
		},
		{
			name:     "kyrgyz utf-8",
			value:    "Салам, Кыргызстан! ӨөҮүҢң",
			expected: `"Салам, Кыргызстан! ӨөҮүҢң"`,
		},
		{
			name:     "all supported escapes",
			value:    "a\"b\\c\nd\te\rf",
			expected: `"a\"b\\c\nd\te\rf"`,
		},
		{
			name:     "bell control char not escaped as go-only \\a",
			value:    "bell:\aend",
			expected: "\"bell:\aend\"",
		},
		{
			name:     "backslash followed by x stays valid after round-trip",
			value:    `\x41`,
			expected: `"\\x41"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			quoted := quoteString(tc.value)
			if quoted != tc.expected {
				t.Fatalf("quoteString(%q) = %q, want %q", tc.value, quoted, tc.expected)
			}

			// Format synthetic StringLiteral -> parse -> verify exact decoded Value.
			prog := &ast.Program{
				Statements: []ast.Statement{
					&ast.ExpressionStatement{
						Expression: &ast.StringLiteral{Value: tc.value},
					},
				},
			}
			formatted := FormatProgram(prog)
			wantStmt := tc.expected + ";\n"
			if formatted != wantStmt {
				t.Fatalf("FormatProgram = %q, want %q", formatted, wantStmt)
			}

			reparsed := mustParse(t, formatted)
			es, ok := reparsed.Statements[0].(*ast.ExpressionStatement)
			if !ok {
				t.Fatalf("expected ExpressionStatement, got %T", reparsed.Statements[0])
			}
			sl, ok := es.Expression.(*ast.StringLiteral)
			if !ok {
				t.Fatalf("expected StringLiteral, got %T", es.Expression)
			}
			if sl.Value != tc.value {
				t.Fatalf("round-trip string value = %q, want %q", sl.Value, tc.value)
			}

			// Verify idempotency via Format.
			formatted2, err := Format(formatted)
			if err != nil {
				t.Fatalf("Format(%q) error: %v", formatted, err)
			}
			if formatted2 != formatted {
				t.Fatalf("not idempotent: %q vs %q", formatted2, formatted)
			}
		})
	}
}

func TestSyntheticASTFallbacksAndBlockStatement(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.LetStatement{
				Name:  &ast.Identifier{Value: "i"},
				Value: &ast.IntegerLiteral{Value: 123},
			},
			&ast.LetStatement{
				Name:  &ast.Identifier{Value: "f1"},
				Value: &ast.FloatLiteral{Value: 3.5},
			},
			&ast.LetStatement{
				Name:  &ast.Identifier{Value: "f2"},
				Value: &ast.FloatLiteral{Value: 3},
			},
			&ast.BlockStatement{
				Statements: []ast.Statement{
					&ast.LetStatement{
						Name:  &ast.Identifier{Value: "inner"},
						Value: &ast.Boolean{Value: true},
					},
				},
			},
			&ast.BlockStatement{},
			&ast.ExpressionStatement{
				Expression: &ast.AssignExpression{
					Target: &ast.AssignExpression{
						Target: &ast.Identifier{Value: "a"},
						Value:  &ast.Identifier{Value: "b"},
					},
					Value: &ast.Identifier{Value: "c"},
				},
			},
		},
	}

	got := FormatProgram(prog)
	want := strings.Join([]string{
		"сакта i = 123;",
		"сакта f1 = 3.5;",
		"сакта f2 = 3.0;",
		"{",
		"    сакта inner = туура;",
		"}",
		"{}",
		"(a = b) = c;",
	}, "\n") + "\n"
	if got != want {
		t.Fatalf("FormatProgram synthetic AST:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestExamplesRoundTripAndIdempotency(t *testing.T) {
	examplesDir := filepath.Join("..", "..", "examples")
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatalf("failed to read examples dir: %v", err)
	}

	found := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".alipp") {
			continue
		}
		found++
		t.Run(entry.Name(), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(examplesDir, entry.Name()))
			if err != nil {
				t.Fatalf("read failed: %v", err)
			}
			assertRoundTripAST(t, string(data))
		})
	}
	if found == 0 {
		t.Fatalf("no .alipp files found in %s", examplesDir)
	}
}
