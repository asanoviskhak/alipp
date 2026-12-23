package lexer

import (
	"testing"

	"github.com/asanoviskhak/alipp/src/token"
)

func TestNextToken(testing *testing.T) {
	input := `сакта five = 5;
сакта ten = 10;
сакта add = функ(x, y) {x + y;};
сакта result = add(five, ten);
!- / *5;
5 < 10 > 5;
эгер (5 < 10) {
кайтар туура;
} же {
кайтар ката;
}
10 == 10;
10 != 9;
`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.LET, "сакта"},
		{token.IDENT, "five"},
		{token.ASSIGN, "="},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.LET, "сакта"},
		{token.IDENT, "ten"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},
		{token.LET, "сакта"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.FUNCTION, "функ"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.LET, "сакта"},
		{token.IDENT, "result"},
		{token.ASSIGN, "="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.COMMA, ","},
		{token.IDENT, "ten"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.EXCLAMATION, "!"},
		{token.MINUS, "-"},
		{token.SLASH, "/"},
		{token.ASTERISK, "*"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.GT, ">"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.IF, "эгер"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.RETURN, "кайтар"},
		{token.TRUE, "туура"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.ELSE, "же"},
		{token.LBRACE, "{"},
		{token.RETURN, "кайтар"},
		{token.FALSE, "ката"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.INT, "10"},
		{token.EQ, "=="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},
		{token.INT, "10"},
		{token.NOT_EQ, "!="},
		{token.INT, "9"},
		{token.SEMICOLON, ";"},
		{token.EOF, ""},
	}

	lexerInstance := New(input)

	for index, tokenTest := range tests {
		tokenNext := lexerInstance.NextToken()
		if tokenNext.Type != tokenTest.expectedType {
			testing.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				index, tokenTest.expectedType, tokenNext.Type)
		}

		if tokenNext.Literal != tokenTest.expectedLiteral {
			testing.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				index, tokenTest.expectedLiteral, tokenNext.Literal)
		}
	}
}

type expectedToken struct {
	expectedType    token.TokenType
	expectedLiteral string
}

func assertTokens(t *testing.T, input string, tests []expectedToken) {
	t.Helper()
	l := New(input)
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q (literal=%q)",
				i, tt.expectedType, tok.Type, tok.Literal)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestWhitespaceHandling(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "multiple spaces",
			input: "   сакта    х   =    5  ;   ",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "х"},
				{token.ASSIGN, "="},
				{token.INT, "5"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "tabs and mixed spaces",
			input: "\t\tсакта\t\tсан\t =\t 42;\t",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "сан"},
				{token.ASSIGN, "="},
				{token.INT, "42"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name: "multiline indentation",
			input: `эгер (5 < 10) {
    кайтар туура;
} же {
	кайтар ката;
}`,
			want: []expectedToken{
				{token.IF, "эгер"},
				{token.LPAREN, "("},
				{token.INT, "5"},
				{token.LT, "<"},
				{token.INT, "10"},
				{token.RPAREN, ")"},
				{token.LBRACE, "{"},
				{token.RETURN, "кайтар"},
				{token.TRUE, "туура"},
				{token.SEMICOLON, ";"},
				{token.RBRACE, "}"},
				{token.ELSE, "же"},
				{token.LBRACE, "{"},
				{token.RETURN, "кайтар"},
				{token.FALSE, "ката"},
				{token.SEMICOLON, ";"},
				{token.RBRACE, "}"},
				{token.EOF, ""},
			},
		},
		{
			name:  "CRLF line endings",
			input: "сакта a = 1;\r\n\r\n   сакта b = 2;\r\n",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "a"},
				{token.ASSIGN, "="},
				{token.INT, "1"},
				{token.SEMICOLON, ";"},
				{token.LET, "сакта"},
				{token.IDENT, "b"},
				{token.ASSIGN, "="},
				{token.INT, "2"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "Unicode spaces",
			input: "\u00A0\u2003сакта\u2002а\u3000=\u00A07;",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "а"},
				{token.ASSIGN, "="},
				{token.INT, "7"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "whitespace only",
			input: "   \t\t\n\r\n\u00A0\u2003  ",
			want: []expectedToken{
				{token.EOF, ""},
			},
		},
		{
			name:  "empty input",
			input: "",
			want: []expectedToken{
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

func TestKyrgyzIdentifiersAndDigits(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "Kyrgyz specific letters lowercase and uppercase",
			input: "ө ү ң Ө Ү Ң өзгөрмө үйдө жаңы Өлчөм Үй Ңар",
			want: []expectedToken{
				{token.IDENT, "ө"},
				{token.IDENT, "ү"},
				{token.IDENT, "ң"},
				{token.IDENT, "Ө"},
				{token.IDENT, "Ү"},
				{token.IDENT, "Ң"},
				{token.IDENT, "өзгөрмө"},
				{token.IDENT, "үйдө"},
				{token.IDENT, "жаңы"},
				{token.IDENT, "Өлчөм"},
				{token.IDENT, "Үй"},
				{token.IDENT, "Ңар"},
				{token.EOF, ""},
			},
		},
		{
			name:  "digits after letter and underscore",
			input: "сан1 өзгөрмө_23 _башта0 x0y9 Ө1Ү2Ң3",
			want: []expectedToken{
				{token.IDENT, "сан1"},
				{token.IDENT, "өзгөрмө_23"},
				{token.IDENT, "_башта0"},
				{token.IDENT, "x0y9"},
				{token.IDENT, "Ө1Ү2Ң3"},
				{token.EOF, ""},
			},
		},
		{
			name:  "keyword prefixes with digits are identifiers",
			input: "сакта1 эгер2 же3 кайтар4 туура5 ката6 бош7 кайтала8 функ9 функция0",
			want: []expectedToken{
				{token.IDENT, "сакта1"},
				{token.IDENT, "эгер2"},
				{token.IDENT, "же3"},
				{token.IDENT, "кайтар4"},
				{token.IDENT, "туура5"},
				{token.IDENT, "ката6"},
				{token.IDENT, "бош7"},
				{token.IDENT, "кайтала8"},
				{token.IDENT, "функ9"},
				{token.IDENT, "функция0"},
				{token.EOF, ""},
			},
		},
		{
			name:  "leading digits split from identifier",
			input: "123сан 0өзгөрмө",
			want: []expectedToken{
				{token.INT, "123"},
				{token.IDENT, "сан"},
				{token.INT, "0"},
				{token.IDENT, "өзгөрмө"},
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

func TestStringLiteralsAndEscapes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "ASCII string",
			input: `"hello world"`,
			want: []expectedToken{
				{token.STRING, "hello world"},
				{token.EOF, ""},
			},
		},
		{
			name:  "empty string",
			input: `""`,
			want: []expectedToken{
				{token.STRING, ""},
				{token.EOF, ""},
			},
		},
		{
			name:  "Kyrgyz UTF-8 string",
			input: `"Салам, дүйнө! Өзгөрмө ңүө ӨҮҢ"`,
			want: []expectedToken{
				{token.STRING, "Салам, дүйнө! Өзгөрмө ңүө ӨҮҢ"},
				{token.EOF, ""},
			},
		},
		{
			name:  "escape sequences",
			input: `"a\"b\\c\nd\te\rf"`,
			want: []expectedToken{
				{token.STRING, "a\"b\\c\nd\te\rf"},
				{token.EOF, ""},
			},
		},
		{
			name:  "escaped trailing backslash before closing quote",
			input: `"path\\";`,
			want: []expectedToken{
				{token.STRING, `path\`},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "comment syntax inside string preserved",
			input: `"hello // not comment /* also not */"`,
			want: []expectedToken{
				{token.STRING, "hello // not comment /* also not */"},
				{token.EOF, ""},
			},
		},
		{
			name:  "unknown escape preserves backslash and char",
			input: `"hello\xworld\q"`,
			want: []expectedToken{
				{token.STRING, `hello\xworld\q`},
				{token.EOF, ""},
			},
		},
		{
			name:  "unterminated string at EOF",
			input: `"unterminated`,
			want: []expectedToken{
				{token.ILLEGAL, "unterminated"},
				{token.EOF, ""},
			},
		},
		{
			name:  "unterminated empty string",
			input: `"`,
			want: []expectedToken{
				{token.ILLEGAL, ""},
				{token.EOF, ""},
			},
		},
		{
			name:  "unterminated string with trailing backslash",
			input: `"trailing\`,
			want: []expectedToken{
				{token.ILLEGAL, `trailing\`},
				{token.EOF, ""},
			},
		},
		{
			name:  "unterminated string with escaped quote",
			input: `"escaped\"`,
			want: []expectedToken{
				{token.ILLEGAL, `escaped"`},
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

func TestComments(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "single line comment with LF",
			input: "сакта x = 1; // бул комментарий\nсакта y = 2;",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "x"},
				{token.ASSIGN, "="},
				{token.INT, "1"},
				{token.SEMICOLON, ";"},
				{token.LET, "сакта"},
				{token.IDENT, "y"},
				{token.ASSIGN, "="},
				{token.INT, "2"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "single line comment with CRLF",
			input: "1 // comment\r\n2",
			want: []expectedToken{
				{token.INT, "1"},
				{token.INT, "2"},
				{token.EOF, ""},
			},
		},
		{
			name:  "single line comment at EOF",
			input: "1 // trailing comment",
			want: []expectedToken{
				{token.INT, "1"},
				{token.EOF, ""},
			},
		},
		{
			name:  "block comment inline and multiline",
			input: "сакта /* inline */ x = /* multi\nline\ncomment */ 5;",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "x"},
				{token.ASSIGN, "="},
				{token.INT, "5"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "empty block comment",
			input: "1 /**/ 2",
			want: []expectedToken{
				{token.INT, "1"},
				{token.INT, "2"},
				{token.EOF, ""},
			},
		},
		{
			name:  "slash star slash unclosed",
			input: "1 /*/",
			want: []expectedToken{
				{token.INT, "1"},
				{token.EOF, ""},
			},
		},
		{
			name:  "slash star slash closed later",
			input: "1 /*/ still in comment */ 2",
			want: []expectedToken{
				{token.INT, "1"},
				{token.INT, "2"},
				{token.EOF, ""},
			},
		},
		{
			name:  "block comment with extra stars",
			input: "1 /***/ 2",
			want: []expectedToken{
				{token.INT, "1"},
				{token.INT, "2"},
				{token.EOF, ""},
			},
		},
		{
			name:  "unclosed block comment",
			input: "1 /* unclosed comment",
			want: []expectedToken{
				{token.INT, "1"},
				{token.EOF, ""},
			},
		},
		{
			name:  "unclosed block comment ending in star",
			input: "1 /* unclosed *",
			want: []expectedToken{
				{token.INT, "1"},
				{token.EOF, ""},
			},
		},
		{
			name:  "interleaved whitespace and comments",
			input: "  // c1\n  /* c2 */ \t // c3\n  /* c4 */  сакта x = 1; // end",
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "x"},
				{token.ASSIGN, "="},
				{token.INT, "1"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "division operator preserved",
			input: "10 / 2; 20/4; /",
			want: []expectedToken{
				{token.INT, "10"},
				{token.SLASH, "/"},
				{token.INT, "2"},
				{token.SEMICOLON, ";"},
				{token.INT, "20"},
				{token.SLASH, "/"},
				{token.INT, "4"},
				{token.SEMICOLON, ";"},
				{token.SLASH, "/"},
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

func TestBracketsAndColon(t *testing.T) {
	input := `[1, 2, 3]; {"ачкыч": "маани", "тизме": [10, 20][0]}; []`
	want := []expectedToken{
		{token.LBRACKET, "["},
		{token.INT, "1"},
		{token.COMMA, ","},
		{token.INT, "2"},
		{token.COMMA, ","},
		{token.INT, "3"},
		{token.RBRACKET, "]"},
		{token.SEMICOLON, ";"},
		{token.LBRACE, "{"},
		{token.STRING, "ачкыч"},
		{token.COLON, ":"},
		{token.STRING, "маани"},
		{token.COMMA, ","},
		{token.STRING, "тизме"},
		{token.COLON, ":"},
		{token.LBRACKET, "["},
		{token.INT, "10"},
		{token.COMMA, ","},
		{token.INT, "20"},
		{token.RBRACKET, "]"},
		{token.LBRACKET, "["},
		{token.INT, "0"},
		{token.RBRACKET, "]"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.LBRACKET, "["},
		{token.RBRACKET, "]"},
		{token.EOF, ""},
	}
	assertTokens(t, input, want)
}

func TestNewOperators(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "comparison modulo and logical operators",
			input: "a <= b && c >= d || e % 2 == 0; x < y; z > w;",
			want: []expectedToken{
				{token.IDENT, "a"},
				{token.LT_EQ, "<="},
				{token.IDENT, "b"},
				{token.AND, "&&"},
				{token.IDENT, "c"},
				{token.GT_EQ, ">="},
				{token.IDENT, "d"},
				{token.OR, "||"},
				{token.IDENT, "e"},
				{token.PERCENT, "%"},
				{token.INT, "2"},
				{token.EQ, "=="},
				{token.INT, "0"},
				{token.SEMICOLON, ";"},
				{token.IDENT, "x"},
				{token.LT, "<"},
				{token.IDENT, "y"},
				{token.SEMICOLON, ";"},
				{token.IDENT, "z"},
				{token.GT, ">"},
				{token.IDENT, "w"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "standalone ampersand and pipe are illegal",
			input: "1 & 2 | 3 &&& ||| & |",
			want: []expectedToken{
				{token.INT, "1"},
				{token.ILLEGAL, "&"},
				{token.INT, "2"},
				{token.ILLEGAL, "|"},
				{token.INT, "3"},
				{token.AND, "&&"},
				{token.ILLEGAL, "&"},
				{token.OR, "||"},
				{token.ILLEGAL, "|"},
				{token.ILLEGAL, "&"},
				{token.ILLEGAL, "|"},
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

func TestNewKeywords(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedToken
	}{
		{
			name:  "null and while keywords",
			input: "бош кайтала",
			want: []expectedToken{
				{token.NULL, "бош"},
				{token.WHILE, "кайтала"},
				{token.EOF, ""},
			},
		},
		{
			name: "combined snippet",
			input: `сакта i = 0;
сакта жыйынтык = бош;
кайтала (i <= 10 && жыйынтык == бош) {
    // эсептөө
    i = i + 1;
}`,
			want: []expectedToken{
				{token.LET, "сакта"},
				{token.IDENT, "i"},
				{token.ASSIGN, "="},
				{token.INT, "0"},
				{token.SEMICOLON, ";"},
				{token.LET, "сакта"},
				{token.IDENT, "жыйынтык"},
				{token.ASSIGN, "="},
				{token.NULL, "бош"},
				{token.SEMICOLON, ";"},
				{token.WHILE, "кайтала"},
				{token.LPAREN, "("},
				{token.IDENT, "i"},
				{token.LT_EQ, "<="},
				{token.INT, "10"},
				{token.AND, "&&"},
				{token.IDENT, "жыйынтык"},
				{token.EQ, "=="},
				{token.NULL, "бош"},
				{token.RPAREN, ")"},
				{token.LBRACE, "{"},
				{token.IDENT, "i"},
				{token.ASSIGN, "="},
				{token.IDENT, "i"},
				{token.PLUS, "+"},
				{token.INT, "1"},
				{token.SEMICOLON, ";"},
				{token.RBRACE, "}"},
				{token.EOF, ""},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokens(t, tc.input, tc.want)
		})
	}
}

type expectedTokenWithPos struct {
	expectedType    token.TokenType
	expectedLiteral string
	expectedLine    int
	expectedColumn  int
}

func assertTokensWithPos(t *testing.T, input string, tests []expectedTokenWithPos) {
	t.Helper()
	l := New(input)
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q (literal=%q, pos=%d:%d)",
				i, tt.expectedType, tok.Type, tok.Literal, tok.Line, tok.Column)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q (pos=%d:%d)",
				i, tt.expectedLiteral, tok.Literal, tok.Line, tok.Column)
		}
		if tok.Line != tt.expectedLine || tok.Column != tt.expectedColumn {
			t.Fatalf("tests[%d] - position wrong for %q (%q). expected=%d:%d, got=%d:%d",
				i, tok.Type, tok.Literal, tt.expectedLine, tt.expectedColumn, tok.Line, tok.Column)
		}
	}
}

func TestTokenPositions(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedTokenWithPos
	}{
		{
			name:  "empty input EOF at 1:1",
			input: "",
			want: []expectedTokenWithPos{
				{token.EOF, "", 1, 1},
			},
		},
		{
			name:  "single-line Cyrillic rune columns",
			input: "сакта өңү = 10;",
			want: []expectedTokenWithPos{
				{token.LET, "сакта", 1, 1},
				{token.IDENT, "өңү", 1, 7},
				{token.ASSIGN, "=", 1, 11},
				{token.INT, "10", 1, 13},
				{token.SEMICOLON, ";", 1, 15},
				{token.EOF, "", 1, 16},
			},
		},
		{
			name:  "leading tab counts as one column",
			input: "\tсакта x",
			want: []expectedTokenWithPos{
				{token.LET, "сакта", 1, 2},
				{token.IDENT, "x", 1, 8},
				{token.EOF, "", 1, 9},
			},
		},
		{
			name:  "LF newlines",
			input: "a\nb\nc",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.IDENT, "b", 2, 1},
				{token.IDENT, "c", 3, 1},
				{token.EOF, "", 3, 2},
			},
		},
		{
			name:  "CRLF newlines count as single newline",
			input: "a\r\nb\r\nc",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.IDENT, "b", 2, 1},
				{token.IDENT, "c", 3, 1},
				{token.EOF, "", 3, 2},
			},
		},
		{
			name:  "standalone CR newlines",
			input: "a\rb\rc",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.IDENT, "b", 2, 1},
				{token.IDENT, "c", 3, 1},
				{token.EOF, "", 3, 2},
			},
		},
		{
			name:  "CR followed by CRLF",
			input: "\r\r\na",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 3, 1},
				{token.EOF, "", 3, 2},
			},
		},
		{
			name:  "line and block comments",
			input: "x // комм\n/* сап1\nсап2 */ y",
			want: []expectedTokenWithPos{
				{token.IDENT, "x", 1, 1},
				{token.IDENT, "y", 3, 9},
				{token.EOF, "", 3, 10},
			},
		},
		{
			name:  "multiline string and escaped newline",
			input: "\"a\\nb\" \"c\nd\";",
			want: []expectedTokenWithPos{
				{token.STRING, "a\nb", 1, 1},
				{token.STRING, "c\nd", 1, 8},
				{token.SEMICOLON, ";", 2, 3},
				{token.EOF, "", 2, 4},
			},
		},
		{
			name:  "unterminated multiline string",
			input: "\"сап1\nсап2",
			want: []expectedTokenWithPos{
				{token.ILLEGAL, "сап1\nсап2", 1, 1},
				{token.EOF, "", 2, 5},
			},
		},
		{
			name:  "two-char operators and illegal character",
			input: "a == b && c <= d @ !=",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.EQ, "==", 1, 3},
				{token.IDENT, "b", 1, 6},
				{token.AND, "&&", 1, 8},
				{token.IDENT, "c", 1, 11},
				{token.LT_EQ, "<=", 1, 13},
				{token.IDENT, "d", 1, 16},
				{token.ILLEGAL, "@", 1, 18},
				{token.NOT_EQ, "!=", 1, 20},
				{token.EOF, "", 1, 22},
			},
		},
		{
			name:  "repeated EOF stability on empty input",
			input: "",
			want: []expectedTokenWithPos{
				{token.EOF, "", 1, 1},
				{token.EOF, "", 1, 1},
				{token.EOF, "", 1, 1},
			},
		},
		{
			name:  "repeated EOF stability after tokens",
			input: "a\nb",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.IDENT, "b", 2, 1},
				{token.EOF, "", 2, 2},
				{token.EOF, "", 2, 2},
				{token.EOF, "", 2, 2},
			},
		},
		{
			name:  "repeated EOF stability after trailing newline",
			input: "a\n",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.EOF, "", 2, 1},
				{token.EOF, "", 2, 1},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokensWithPos(t, tc.input, tc.want)
		})
	}
}

func TestFloatLiterals(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedTokenWithPos
	}{
		{
			name:  "simple float 3.14",
			input: "3.14",
			want: []expectedTokenWithPos{
				{token.FLOAT, "3.14", 1, 1},
				{token.EOF, "", 1, 5},
			},
		},
		{
			name:  "leading zero 0.5",
			input: "0.5",
			want: []expectedTokenWithPos{
				{token.FLOAT, "0.5", 1, 1},
				{token.EOF, "", 1, 4},
			},
		},
		{
			name:  "multi-digit float 123.456",
			input: "123.456",
			want: []expectedTokenWithPos{
				{token.FLOAT, "123.456", 1, 1},
				{token.EOF, "", 1, 8},
			},
		},
		{
			name:  "zero float 0.0",
			input: "0.0",
			want: []expectedTokenWithPos{
				{token.FLOAT, "0.0", 1, 1},
				{token.EOF, "", 1, 4},
			},
		},
		{
			name:  "trailing dot not swallowed",
			input: "5.",
			want: []expectedTokenWithPos{
				{token.INT, "5", 1, 1},
				{token.ILLEGAL, ".", 1, 2},
				{token.EOF, "", 1, 3},
			},
		},
		{
			name:  "trailing dot before Cyrillic letter not swallowed",
			input: "5.а",
			want: []expectedTokenWithPos{
				{token.INT, "5", 1, 1},
				{token.ILLEGAL, ".", 1, 2},
				{token.IDENT, "а", 1, 3},
				{token.EOF, "", 1, 4},
			},
		},
		{
			name:  "trailing dot before space and digit",
			input: "5. 6",
			want: []expectedTokenWithPos{
				{token.INT, "5", 1, 1},
				{token.ILLEGAL, ".", 1, 2},
				{token.INT, "6", 1, 4},
				{token.EOF, "", 1, 5},
			},
		},
		{
			name:  "second dot not swallowed in 1.2.3",
			input: "1.2.3",
			want: []expectedTokenWithPos{
				{token.FLOAT, "1.2", 1, 1},
				{token.ILLEGAL, ".", 1, 4},
				{token.INT, "3", 1, 5},
				{token.EOF, "", 1, 6},
			},
		},
		{
			name:  "leading dot is illegal",
			input: ".5",
			want: []expectedTokenWithPos{
				{token.ILLEGAL, ".", 1, 1},
				{token.INT, "5", 1, 2},
				{token.EOF, "", 1, 3},
			},
		},
		{
			name:  "double dot range-like syntax",
			input: "10..20",
			want: []expectedTokenWithPos{
				{token.INT, "10", 1, 1},
				{token.ILLEGAL, ".", 1, 3},
				{token.ILLEGAL, ".", 1, 4},
				{token.INT, "20", 1, 5},
				{token.EOF, "", 1, 7},
			},
		},
		{
			name:  "float immediately followed by identifier",
			input: "3.14abc",
			want: []expectedTokenWithPos{
				{token.FLOAT, "3.14", 1, 1},
				{token.IDENT, "abc", 1, 5},
				{token.EOF, "", 1, 8},
			},
		},
		{
			name:  "float arithmetic expression",
			input: "3.14+2.5;",
			want: []expectedTokenWithPos{
				{token.FLOAT, "3.14", 1, 1},
				{token.PLUS, "+", 1, 5},
				{token.FLOAT, "2.5", 1, 6},
				{token.SEMICOLON, ";", 1, 9},
				{token.EOF, "", 1, 10},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokensWithPos(t, tc.input, tc.want)
		})
	}
}

func TestCompoundAssignmentOperators(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedTokenWithPos
	}{
		{
			name:  "all compound assignment operators",
			input: "a += 1; b -= 2; c *= 3; d /= 4; e %= 5;",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.PLUS_ASSIGN, "+=", 1, 3},
				{token.INT, "1", 1, 6},
				{token.SEMICOLON, ";", 1, 7},
				{token.IDENT, "b", 1, 9},
				{token.MINUS_ASSIGN, "-=", 1, 11},
				{token.INT, "2", 1, 14},
				{token.SEMICOLON, ";", 1, 15},
				{token.IDENT, "c", 1, 17},
				{token.ASTERISK_ASSIGN, "*=", 1, 19},
				{token.INT, "3", 1, 22},
				{token.SEMICOLON, ";", 1, 23},
				{token.IDENT, "d", 1, 25},
				{token.SLASH_ASSIGN, "/=", 1, 27},
				{token.INT, "4", 1, 30},
				{token.SEMICOLON, ";", 1, 31},
				{token.IDENT, "e", 1, 33},
				{token.PERCENT_ASSIGN, "%=", 1, 35},
				{token.INT, "5", 1, 38},
				{token.SEMICOLON, ";", 1, 39},
				{token.EOF, "", 1, 40},
			},
		},
		{
			name:  "slash assign alongside line and block comments",
			input: "x /= 2; // /= comment\ny /*=*/ /= 3;",
			want: []expectedTokenWithPos{
				{token.IDENT, "x", 1, 1},
				{token.SLASH_ASSIGN, "/=", 1, 3},
				{token.INT, "2", 1, 6},
				{token.SEMICOLON, ";", 1, 7},
				{token.IDENT, "y", 2, 1},
				{token.SLASH_ASSIGN, "/=", 2, 9},
				{token.INT, "3", 2, 12},
				{token.SEMICOLON, ";", 2, 13},
				{token.EOF, "", 2, 14},
			},
		},
		{
			name:  "plus assign followed by equals",
			input: "+==",
			want: []expectedTokenWithPos{
				{token.PLUS_ASSIGN, "+=", 1, 1},
				{token.ASSIGN, "=", 1, 3},
				{token.EOF, "", 1, 4},
			},
		},
		{
			name:  "double plus and double minus remain single operators",
			input: "++ --",
			want: []expectedTokenWithPos{
				{token.PLUS, "+", 1, 1},
				{token.PLUS, "+", 1, 2},
				{token.MINUS, "-", 1, 4},
				{token.MINUS, "-", 1, 5},
				{token.EOF, "", 1, 6},
			},
		},
		{
			name:  "space between operator and equals splits tokens",
			input: "a+ =1",
			want: []expectedTokenWithPos{
				{token.IDENT, "a", 1, 1},
				{token.PLUS, "+", 1, 2},
				{token.ASSIGN, "=", 1, 4},
				{token.INT, "1", 1, 5},
				{token.EOF, "", 1, 6},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokensWithPos(t, tc.input, tc.want)
		})
	}
}

func TestLoopControlKeywords(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []expectedTokenWithPos
	}{
		{
			name:  "break continue and for keywords",
			input: "токтот улант үчүн",
			want: []expectedTokenWithPos{
				{token.BREAK, "токтот", 1, 1},
				{token.CONTINUE, "улант", 1, 8},
				{token.FOR, "үчүн", 1, 14},
				{token.EOF, "", 1, 18},
			},
		},
		{
			name:  "non-keyword identifiers with similar spelling or case",
			input: "үчүнчү токтот1 улант_2 Үчүн ТОКТОТ Улант",
			want: []expectedTokenWithPos{
				{token.IDENT, "үчүнчү", 1, 1},
				{token.IDENT, "токтот1", 1, 8},
				{token.IDENT, "улант_2", 1, 16},
				{token.IDENT, "Үчүн", 1, 24},
				{token.IDENT, "ТОКТОТ", 1, 29},
				{token.IDENT, "Улант", 1, 36},
				{token.EOF, "", 1, 41},
			},
		},
		{
			name: "combined for loop snippet with positions",
			input: "үчүн (сакта i = 0; i < 10; i += 1) {\n" +
				"\tэгер (i == 2) { улант; }\n" +
				"\tэгер (i == 8) { токтот; }\n" +
				"}",
			want: []expectedTokenWithPos{
				{token.FOR, "үчүн", 1, 1},
				{token.LPAREN, "(", 1, 6},
				{token.LET, "сакта", 1, 7},
				{token.IDENT, "i", 1, 13},
				{token.ASSIGN, "=", 1, 15},
				{token.INT, "0", 1, 17},
				{token.SEMICOLON, ";", 1, 18},
				{token.IDENT, "i", 1, 20},
				{token.LT, "<", 1, 22},
				{token.INT, "10", 1, 24},
				{token.SEMICOLON, ";", 1, 26},
				{token.IDENT, "i", 1, 28},
				{token.PLUS_ASSIGN, "+=", 1, 30},
				{token.INT, "1", 1, 33},
				{token.RPAREN, ")", 1, 34},
				{token.LBRACE, "{", 1, 36},
				{token.IF, "эгер", 2, 2},
				{token.LPAREN, "(", 2, 7},
				{token.IDENT, "i", 2, 8},
				{token.EQ, "==", 2, 10},
				{token.INT, "2", 2, 13},
				{token.RPAREN, ")", 2, 14},
				{token.LBRACE, "{", 2, 16},
				{token.CONTINUE, "улант", 2, 18},
				{token.SEMICOLON, ";", 2, 23},
				{token.RBRACE, "}", 2, 25},
				{token.IF, "эгер", 3, 2},
				{token.LPAREN, "(", 3, 7},
				{token.IDENT, "i", 3, 8},
				{token.EQ, "==", 3, 10},
				{token.INT, "8", 3, 13},
				{token.RPAREN, ")", 3, 14},
				{token.LBRACE, "{", 3, 16},
				{token.BREAK, "токтот", 3, 18},
				{token.SEMICOLON, ";", 3, 24},
				{token.RBRACE, "}", 3, 26},
				{token.RBRACE, "}", 4, 1},
				{token.EOF, "", 4, 2},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokensWithPos(t, tc.input, tc.want)
		})
	}
}
