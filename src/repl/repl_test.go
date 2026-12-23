package repl

import (
	"bytes"
	"strings"
	"testing"
)

func runREPLInput(input string) string {
	var out bytes.Buffer
	Start(strings.NewReader(input), &out)
	return out.String()
}

func TestPersistenceAcrossLines(t *testing.T) {
	got := runREPLInput("сакта x = 10;\nx + 5;\nчыгуу\n")
	want := PROMPT + PROMPT + "15\n" + PROMPT
	if got != want {
		t.Fatalf("unexpected REPL output:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestPrintBuiltinDoesNotPrintNull(t *testing.T) {
	got := runREPLInput("көрсөтүү(\"Салам\");\nчыгуу\n")
	if !strings.Contains(got, "Салам\n") {
		t.Fatalf("expected output to contain Салам, got %q", got)
	}
	if strings.Contains(got, "бош") {
		t.Fatalf("expected output not to contain бош, got %q", got)
	}
}

func TestLetPrintsNoResultLine(t *testing.T) {
	got := runREPLInput("сакта x = 7;\nчыгуу\n")
	want := PROMPT + PROMPT
	if got != want {
		t.Fatalf("expected no result line for сакта:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestParseErrorRecoversAndContinues(t *testing.T) {
	got := runREPLInput("сакта = ;\n2 + 3;\nчыгуу\n")
	if !strings.Contains(got, "Синтаксис каталары:\n") {
		t.Fatalf("expected Kyrgyz parse error header, got %q", got)
	}
	if !strings.Contains(got, "\t- ") {
		t.Fatalf("expected indented parse error detail, got %q", got)
	}
	if !strings.Contains(got, "5\n") {
		t.Fatalf("expected subsequent valid line to evaluate to 5, got %q", got)
	}
}

func TestRuntimeErrorRecoversAndContinues(t *testing.T) {
	got := runREPLInput("белгисиз_өзгөрмө;\n4 * 5;\nчыгуу\n")
	if !strings.Contains(got, "КАТАЛЫК:") {
		t.Fatalf("expected runtime error starting with КАТАЛЫК:, got %q", got)
	}
	if !strings.Contains(got, "20\n") {
		t.Fatalf("expected subsequent valid line to evaluate to 20, got %q", got)
	}
}

func TestTokenCommandDoesNotMutateEnv(t *testing.T) {
	got := runREPLInput(":токен сакта x = 5;\nx;\nчыгуу\n")
	if !strings.Contains(got, "Type:САКТА Literal:сакта") {
		t.Fatalf("expected token output for сакта, got %q", got)
	}
	if !strings.Contains(got, "Type:БҮТҮН_САН Literal:5") {
		t.Fatalf("expected token output for 5, got %q", got)
	}
	if !strings.Contains(got, "КАТАЛЫК:") {
		t.Fatalf("expected x to remain unbound after :токен, got %q", got)
	}
}

func TestJSCommandOutputsTranspiledJS(t *testing.T) {
	got := runREPLInput(":js көрсөтүү(\"Салам\");\nчыгуу\n")
	if !strings.Contains(got, `console.log("Салам");`) {
		t.Fatalf("expected transpiled JS console.log(\"Салам\");, got %q", got)
	}
}

func TestJSCommandParseError(t *testing.T) {
	got := runREPLInput(":js сакта = ;\n1 + 1;\nчыгуу\n")
	if !strings.Contains(got, "Синтаксис каталары:\n") {
		t.Fatalf("expected Kyrgyz parse error header for :js, got %q", got)
	}
	if !strings.Contains(got, "2\n") {
		t.Fatalf("expected REPL to continue after :js parse error, got %q", got)
	}
}

func TestTokenAndJSUsageHints(t *testing.T) {
	got := runREPLInput(":токен\n:токен   \n:js\n:js   \nчыгуу\n")
	if strings.Count(got, "Колдонуу: :токен <код>\n") != 2 {
		t.Fatalf("expected two :токен usage hints, got %q", got)
	}
	if strings.Count(got, "Колдонуу: :js <код>\n") != 2 {
		t.Fatalf("expected two :js usage hints, got %q", got)
	}
}

func TestHelpCommand(t *testing.T) {
	wantHelp := "Командалар:\n" +
		"  :жардам         - Бул жардамды көрсөтүү (:help)\n" +
		"  :токен <код>    - Кодду токендерге бөлүп көрсөтүү\n" +
		"  :js <код>       - Кодду JavaScript'ке которуп көрсөтүү\n" +
		"  :аст <код>      - Коддун AST түзүлүшүн көрсөтүү\n" +
		"  :тазала         - Эс тутумдагы өзгөрмөлөрдү тазалоо\n" +
		"  чыгуу           - REPL'ден чыгуу\n"

	for _, cmd := range []string{":жардам", ":help"} {
		got := runREPLInput(cmd + "\nчыгуу\n")
		want := PROMPT + wantHelp + PROMPT
		if got != want {
			t.Errorf("command %q output mismatch:\ngot:  %q\nwant: %q", cmd, got, want)
		}
	}
}

func TestPrintParserErrors(t *testing.T) {
	var out bytes.Buffer
	PrintParserErrors(&out, []string{"err 1", "err 2"})
	want := "Синтаксис каталары:\n\t- err 1\n\t- err 2\n"
	if out.String() != want {
		t.Fatalf("PrintParserErrors mismatch:\ngot:  %q\nwant: %q", out.String(), want)
	}
}

func TestEOFWithoutExitExitsCleanly(t *testing.T) {
	got := runREPLInput("1 + 2;\n")
	want := PROMPT + "3\n" + PROMPT
	if got != want {
		t.Fatalf("unexpected output on EOF:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestBlankLinesIgnored(t *testing.T) {
	got := runREPLInput("\n   \n7 + 8;\nчыгуу\n")
	want := PROMPT + PROMPT + PROMPT + "15\n" + PROMPT
	if got != want {
		t.Fatalf("unexpected output with blank lines:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestIsIncomplete(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want bool
	}{
		{name: "empty", src: "", want: false},
		{name: "simple expr", src: "1 + 2;", want: false},
		{name: "open brace", src: "функ f() {", want: true},
		{name: "closed brace", src: "функ f() {\n  кайтар 1;\n}", want: false},
		{name: "open bracket", src: "сакта a = [1, 2,", want: true},
		{name: "closed bracket", src: "сакта a = [1, 2,\n3];", want: false},
		{name: "open paren", src: "кош(1,", want: true},
		{name: "closed paren", src: "кош(1,\n2);", want: false},
		{name: "stray closing brace", src: "}", want: false},
		{name: "extra closing brace", src: "{ }}", want: false},
		{name: "stray closing bracket", src: "]", want: false},
		{name: "stray closing paren", src: ")", want: false},
		{name: "string with delimiters", src: `"{ [ ("`, want: false},
		{name: "string with escaped quote and brace", src: `"hello \" {"`, want: false},
		{name: "string with escaped backslash before close", src: `"hello \\"`, want: false},
		{name: "string with escaped backslash then open brace", src: `"hello \\" + {`, want: true},
		{name: "string with comment markers", src: `"// /* not comments"`, want: false},
		{name: "unclosed string does not trap", src: `"unclosed`, want: false},
		{name: "line comment with open brace", src: "// {", want: false},
		{name: "line comment then open brace on next line", src: "// {\n{", want: true},
		{name: "unclosed block comment", src: "/* comment", want: true},
		{name: "slash star slash is unclosed", src: "/*/", want: true},
		{name: "closed block comment", src: "/* comment */", want: false},
		{name: "block comment with brace inside", src: "/* { */", want: false},
		{name: "cyrillic with nested delimiters", src: "эгер (туура) {\n  көрсөтүү(\"Салам\");", want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isIncomplete(tc.src); got != tc.want {
				t.Errorf("isIncomplete(%q) = %v, want %v", tc.src, got, tc.want)
			}
		})
	}
}

func TestMultiLineFunctionWithContPrompt(t *testing.T) {
	input := "функ кош(a, b) {\n    кайтар a + b;\n}\nкош(3, 4);\nчыгуу\n"
	got := runREPLInput(input)
	if !strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected continuation prompt %q in output, got %q", CONT_PROMPT, got)
	}
	if strings.Count(got, CONT_PROMPT) != 2 {
		t.Fatalf("expected 2 continuation prompts, got %d in %q", strings.Count(got, CONT_PROMPT), got)
	}
	if !strings.Contains(got, "7\n") {
		t.Fatalf("expected кош(3, 4) to evaluate to 7, got %q", got)
	}
}

func TestMultiLineIfElse(t *testing.T) {
	input := "сакта x = 5;\nэгер (x > 10) {\n    100;\n} же {\n    200;\n}\nчыгуу\n"
	got := runREPLInput(input)
	if !strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected continuation prompt in multi-line if/else, got %q", got)
	}
	if !strings.Contains(got, "200\n") {
		t.Fatalf("expected multi-line if/else to evaluate to 200, got %q", got)
	}
}

func TestStringsDoNotTriggerContPrompt(t *testing.T) {
	lines := []string{
		`"{ [ (";`,
		`"quote \" { [ (";`,
		`"backslash \\";`,
		`"// line comment inside string";`,
		`"/* block comment inside string";`,
	}
	input := strings.Join(lines, "\n") + "\nчыгуу\n"
	got := runREPLInput(input)
	if strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected strings with delimiters/comments not to trigger %q, got %q", CONT_PROMPT, got)
	}
}

func TestLineCommentBraceDoesNotTriggerContPrompt(t *testing.T) {
	got := runREPLInput("// {\n1 + 2;\nчыгуу\n")
	if strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected // { not to trigger %q, got %q", CONT_PROMPT, got)
	}
	if !strings.Contains(got, "3\n") {
		t.Fatalf("expected 1 + 2 to evaluate to 3, got %q", got)
	}
}

func TestBlockCommentTriggersContPromptUntilClosed(t *testing.T) {
	input := "/* комментарий\nуланууда */\n4 + 5;\nчыгуу\n"
	got := runREPLInput(input)
	if strings.Count(got, CONT_PROMPT) != 1 {
		t.Fatalf("expected 1 continuation prompt for 2-line block comment, got %d in %q", strings.Count(got, CONT_PROMPT), got)
	}
	if !strings.Contains(got, "9\n") {
		t.Fatalf("expected 4 + 5 to evaluate to 9 after block comment, got %q", got)
	}
}

func TestStrayClosingBraceDoesNotTrapREPL(t *testing.T) {
	got := runREPLInput("}\n2 + 2;\nчыгуу\n")
	if strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected stray '}' not to trigger %q, got %q", CONT_PROMPT, got)
	}
	if !strings.Contains(got, "Синтаксис каталары:\n") {
		t.Fatalf("expected parse error for stray '}', got %q", got)
	}
	if !strings.Contains(got, "4\n") {
		t.Fatalf("expected REPL to continue and evaluate 2 + 2 to 4, got %q", got)
	}
}

func TestExitKeywordInsideIncompleteBlockVsEmptyBuffer(t *testing.T) {
	// Inside an incomplete block, чыгуу is treated as part of the block, not exit.
	input := "функ f() {\nчыгуу\n}\n3 + 4;\nчыгуу\n5 + 6;\n"
	got := runREPLInput(input)
	if !strings.Contains(got, "7\n") {
		t.Fatalf("expected REPL not to exit when чыгуу appeared inside incomplete block, got %q", got)
	}
	if strings.Contains(got, "11\n") {
		t.Fatalf("expected REPL to exit on чыгуу at empty buffer before 5 + 6, got %q", got)
	}
}

func TestClearCommandResetsEnvAndPreservesOutput(t *testing.T) {
	input := "сакта x = 42;\nx;\n:тазала\nкөрсөтүү(\"Салам\");\nx;\nчыгуу\n"
	got := runREPLInput(input)
	if !strings.Contains(got, "42\n") {
		t.Fatalf("expected x to be 42 before :тазала, got %q", got)
	}
	if !strings.Contains(got, "Эс тутум тазаланды.\n") {
		t.Fatalf("expected clear confirmation message, got %q", got)
	}
	if !strings.Contains(got, "Салам\n") {
		t.Fatalf("expected көрсөтүү to still write to REPL output after :тазала, got %q", got)
	}
	if !strings.Contains(got, "КАТАЛЫК:") {
		t.Fatalf("expected x to be unbound after :тазала, got %q", got)
	}
}

func TestASTCommand(t *testing.T) {
	input := ":аст сакта x = 1 + 2;\n:аст\n:аст   \n:аст сакта = ;\n3 * 4;\nчыгуу\n"
	got := runREPLInput(input)
	if !strings.Contains(got, "сакта x = (1 + 2);\n") {
		t.Fatalf("expected AST output for сакта x = 1 + 2;, got %q", got)
	}
	if strings.Count(got, "Колдонуу: :аст <код>\n") != 2 {
		t.Fatalf("expected two :аст usage hints, got %q", got)
	}
	if !strings.Contains(got, "Синтаксис каталары:\n") {
		t.Fatalf("expected parse error for invalid :аст input, got %q", got)
	}
	if !strings.Contains(got, "12\n") {
		t.Fatalf("expected REPL to recover after :аст parse error, got %q", got)
	}
}

func TestEOFMidBlockReportsParseErrorsCleanly(t *testing.T) {
	got := runREPLInput("функ f() {\n    сакта x = 1;\n")
	if !strings.Contains(got, CONT_PROMPT) {
		t.Fatalf("expected continuation prompt on incomplete block, got %q", got)
	}
	if !strings.Contains(got, "Синтаксис каталары:\n") {
		t.Fatalf("expected parse errors reported on EOF mid-block, got %q", got)
	}
}
