package transpiler

import (
	"math"
	"os/exec"
	"strings"
	"testing"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/parser"
)

func parseAndTranspile(t *testing.T, input string) string {
	t.Helper()
	l := lexer.New(input)
	p := parser.NewParser(l)
	prog := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parser errors for %q:\n%s", input, strings.Join(errs, "\n"))
	}
	js, err := Transpile(prog)
	if err != nil {
		t.Fatalf("Transpile(%q) unexpected error: %v", input, err)
	}
	return js
}

func runNode(t *testing.T, js string) string {
	t.Helper()
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in PATH; skipping JS execution test")
	}
	cmd := exec.Command(nodePath, "-e", js)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node execution failed: %v\n--- JS ---\n%s\n--- OUTPUT ---\n%s", err, js, string(out))
	}
	return string(out)
}

func TestTranspileNilAndEmpty(t *testing.T) {
	if _, err := Transpile(nil); err == nil {
		t.Fatalf("expected error for Transpile(nil), got nil")
	}

	js, err := Transpile(&ast.Program{})
	if err != nil {
		t.Fatalf("unexpected error for empty program: %v", err)
	}
	if js != "" {
		t.Fatalf("expected empty string for empty program, got %q", js)
	}
}

func TestTranspileGoldenHelloWorld(t *testing.T) {
	js := parseAndTranspile(t, `көрсөтүү("Салам, Дүйнө!");`)
	want := "console.log(\"Салам, Дүйнө!\");\n"
	if js != want {
		t.Fatalf("got:\n%q\nwant:\n%q", js, want)
	}
	if strings.Contains(js, "__alipp_") {
		t.Fatalf("expected zero runtime helpers for hello world, got:\n%s", js)
	}
}

func TestTranspileLetAndRescope(t *testing.T) {
	t.Run("cyrillic identifier", func(t *testing.T) {
		js := parseAndTranspile(t, `сакта облустарСаны = 7;`)
		want := "let облустарСаны = 7;\n"
		if js != want {
			t.Fatalf("got %q, want %q", js, want)
		}
	})

	t.Run("re-let in same scope emits assignment", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта х = 1;
сакта х = х + 2;
`)
		want := "let х = 1;\nх = (х + 2);\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("let in nested block creates fresh binding", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта х = 1;
эгер (туура) {
  сакта х = 2;
}
`)
		want := "let х = 1;\nif (true) {\n  let х = 2;\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspilePrimitivesAndStringEscaping(t *testing.T) {
	js := parseAndTranspile(t, `
сакта а = туура;
сакта б = ката;
сакта в = бош;
сакта г = "Салам, \"Дүйнө\"!\n<b>a & c</b>";
`)
	want := "let а = true;\nlet б = false;\nlet в = null;\nlet г = \"Салам, \\\"Дүйнө\\\"!\\n<b>a & c</b>\";\n"
	if js != want {
		t.Fatalf("got:\n%s\nwant:\n%s", js, want)
	}

	// Verify \u2028 and \u2029 are escaped in string literals.
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.ExpressionStatement{
				Expression: &ast.StringLiteral{Value: "a\u2028b\u2029c"},
			},
		},
	}
	sepJS, err := Transpile(prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantSep := "\"a\\u2028b\\u2029c\";\n"
	if sepJS != wantSep {
		t.Fatalf("got %q, want %q", sepJS, wantSep)
	}
}

func TestTranspileOperators(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      string
		hasHelper bool
	}{
		{
			name:  "strict equality and inequality",
			input: `1 == 2; 1 != 2;`,
			want:  "(1 === 2);\n(1 !== 2);\n",
		},
		{
			name:  "integer division uses Math.trunc",
			input: `7 / 2;`,
			want:  "Math.trunc(7 / 2);\n",
		},
		{
			name:  "prefix minus and boolean bang",
			input: `-5; !туура; !(1 < 2);`,
			want:  "(-5);\n(!true);\n(!(1 < 2));\n",
		},
		{
			name:      "non-boolean bang uses truthy helper",
			input:     `!0;`,
			want:      "(!__alipp_truthy(0));\n",
			hasHelper: true,
		},
		{
			name:  "boolean logical operators without helper",
			input: `(1 < 2) && (3 > 2); tuura == tuura || ката;`,
			want:  "((1 < 2) && (3 > 2));\n((tuura === tuura) || false);\n",
		},
		{
			name:      "non-boolean logical operators use truthy helper",
			input:     `5 && 10;`,
			want:      "(__alipp_truthy(5) && __alipp_truthy(10));\n",
			hasHelper: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			js := parseAndTranspile(t, tc.input)
			if tc.hasHelper {
				if !strings.Contains(js, "function __alipp_truthy") {
					t.Fatalf("expected __alipp_truthy helper in:\n%s", js)
				}
				if !strings.HasSuffix(js, "\n\n"+tc.want) {
					t.Fatalf("got:\n%s\nwant suffix:\n%s", js, tc.want)
				}
			} else {
				if strings.Contains(js, "__alipp_") {
					t.Fatalf("expected no helpers, got:\n%s", js)
				}
				if js != tc.want {
					t.Fatalf("got:\n%s\nwant:\n%s", js, tc.want)
				}
			}
		})
	}
}

func TestTranspileFunctions(t *testing.T) {
	t.Run("named function with implicit return", func(t *testing.T) {
		js := parseAndTranspile(t, `
функция кошуу(а, б) {
  а + б
}
`)
		want := "function кошуу(а, б) {\n  return (а + б);\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("anonymous function in let and IIFE call", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта экиЭсе = функция(х) { кайтар х * 2; };
функция(а) { а + 1 }(5);
`)
		want := "let экиЭсе = function(х) {\n  return (х * 2);\n};\n(function(а) {\n  return (а + 1);\n})(5);\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("empty return statement", func(t *testing.T) {
		js := parseAndTranspile(t, `функция токто() { кайтар; }`)
		want := "function токто() {\n  return;\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspileIfAndWhileContexts(t *testing.T) {
	t.Run("if / else if / else statement context", func(t *testing.T) {
		js := parseAndTranspile(t, `
эгер (х > 0) {
  көрсөтүү("оң");
} же эгер (х < 0) {
  көрсөтүү("терс");
} же {
  көрсөтүү("нөл");
}
`)
		want := `if ((х > 0)) {
  console.log("оң");
} else if ((х < 0)) {
  console.log("терс");
} else {
  console.log("нөл");
}
`
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("if expression context uses IIFE", func(t *testing.T) {
		js := parseAndTranspile(t, `сакта жыйынтык = эгер (х > 0) { 1 } же { 2 };`)
		want := `let жыйынтык = (() => {
  if ((х > 0)) {
    return 1;
  } else {
    return 2;
  }
})();
`
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("if tail-return without else appends return null", func(t *testing.T) {
		js := parseAndTranspile(t, `
функция текшер(х) {
  эгер (х > 0) {
    х
  }
}
`)
		want := `function текшер(х) {
  if ((х > 0)) {
    return х;
  }
  return null;
}
`
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("while statement vs expression context", func(t *testing.T) {
		jsStmt := parseAndTranspile(t, `
сакта и = 0;
кайтала (и < 3) {
  и = и + 1;
}
`)
		wantStmt := "let и = 0;\nwhile ((и < 3)) {\n  и = (и + 1);\n}\n"
		if jsStmt != wantStmt {
			t.Fatalf("got:\n%s\nwant:\n%s", jsStmt, wantStmt)
		}

		jsExpr := parseAndTranspile(t, `сакта н = кайтала (ката) { 1 };`)
		wantExpr := "let н = (() => {\n  while (false) {\n    1;\n  }\n  return null;\n})();\n"
		if jsExpr != wantExpr {
			t.Fatalf("got:\n%s\nwant:\n%s", jsExpr, wantExpr)
		}
	})
}

func TestTranspileArraysHashesAndIndexing(t *testing.T) {
	t.Run("arrays and index read vs index assign", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта тизме = [1, 2, 3];
сакта биринчиЭлемент = тизме[0];
тизме[0] = 5;
`)
		want := "let тизме = [1, 2, 3];\nlet биринчиЭлемент = (тизме[0] ?? null);\nтизме[0] = 5;\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("hashes preserve pair order and emit computed keys", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта ачкыч = "шаар";
сакта сөздүк = {"аты": "Алипп", 1: "бир", ачкыч: "Бишкек", туура: 10};
`)
		want := "let ачкыч = \"шаар\";\nlet сөздүк = {\"аты\": \"Алипп\", 1: \"бир\", [ачкыч]: \"Бишкек\", [true]: 10};\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspileSelectiveHelpersAndShadowing(t *testing.T) {
	t.Run("emits only referenced helpers in deterministic order", func(t *testing.T) {
		js := parseAndTranspile(t, `
көрсөтүү(сап(узундук("өңү")));
`)
		lenIdx := strings.Index(js, "function __alipp_len")
		strIdx := strings.Index(js, "function __alipp_str")
		if lenIdx == -1 || strIdx == -1 {
			t.Fatalf("expected both __alipp_len and __alipp_str in:\n%s", js)
		}
		if lenIdx >= strIdx {
			t.Fatalf("expected __alipp_len before __alipp_str according to helperOrder:\n%s", js)
		}
		for _, unused := range []string{"__alipp_truthy", "__alipp_first", "__alipp_last", "__alipp_rest", "__alipp_push", "__alipp_type"} {
			if strings.Contains(js, unused) {
				t.Fatalf("unexpected unused helper %s emitted in:\n%s", unused, js)
			}
		}
	})

	t.Run("shadowed builtin variable is not rewritten", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта узундук = 5;
көрсөтүү(узундук);
`)
		want := "let узундук = 5;\nconsole.log(узундук);\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
		if strings.Contains(js, "__alipp_len") {
			t.Fatalf("shadowed узундук must not emit __alipp_len:\n%s", js)
		}
	})

	t.Run("shadowed builtin parameter is not rewritten", func(t *testing.T) {
		js := parseAndTranspile(t, `
функция сыноо(узундук) {
  узундук + 1
}
`)
		want := "function сыноо(узундук) {\n  return (узундук + 1);\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestNodeExecutionEndToEnd(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{
			name: "hello world",
			code: `көрсөтүү("Салам, Дүйнө!");`,
			want: "Салам, Дүйнө!\n",
		},
		{
			name: "arithmetic integer division modulo and truthiness",
			code: `
көрсөтүү(7 / 2);
көрсөтүү(-7 / 2);
көрсөтүү(7 % 3);
көрсөтүү((2 + 3) * 4);
көрсөтүү(сап(!0));
көрсөтүү(сап(!бош));
көрсөтүү(сап(5 && 10));
көрсөтүү(сап(бош || 0));
`,
			want: "3\n-3\n1\n20\nката\nтуура\nтуура\nтуура\n",
		},
		{
			name: "recursive fibonacci",
			code: `
функция фиб(н) {
  эгер (н < 2) {
    н
  } же {
    фиб(н - 1) + фиб(н - 2)
  }
}
көрсөтүү(фиб(10));
`,
			want: "55\n",
		},
		{
			name: "closures",
			code: `
функция кошуучуЖаса(база) {
  функция(х) { база + х }
}
сакта бешКош = кошуучуЖаса(5);
көрсөтүү(бешКош(7));
`,
			want: "12\n",
		},
		{
			name: "while loop and reassignment",
			code: `
сакта сумма = 0;
сакта и = 1;
кайтала (и <= 10) {
  сумма = сумма + и;
  и = и + 1;
}
көрсөтүү(сумма);
сакта циклНатыйжа = кайтала (ката) { 1 };
көрсөтүү(сап(циклНатыйжа == бош));
`,
			want: "55\nтуура\n",
		},
		{
			name: "if else-if expression",
			code: `
функция баа(балл) {
  сакта жыйынтык = эгер (балл >= 90) {
    "А"
  } же эгер (балл >= 75) {
    "Б"
  } же {
    "В"
  };
  жыйынтык
}
көрсөтүү(баа(95));
көрсөтүү(баа(80));
көрсөтүү(баа(50));
сакта бошНатыйжа = эгер (ката) { 123 };
көрсөтүү(сап(бошНатыйжа == бош));
`,
			want: "А\nБ\nВ\nтуура\n",
		},
		{
			name: "arrays and all 8 builtins including Unicode rune len",
			code: `
сакта тизме = [10, 20, 30];
көрсөтүү(узундук("өңү"));
көрсөтүү(узундук(тизме));
көрсөтүү(узундук({"а": 1, "б": 2}));
көрсөтүү(биринчи(тизме));
көрсөтүү(акыркы(тизме));
көрсөтүү(сап(калган(тизме)));
сакта жаңыТизме = кош(тизме, 40);
көрсөтүү(сап(тизме));
көрсөтүү(сап(жаңыТизме));
көрсөтүү(сап(биринчи([])));
көрсөтүү(түрү(42));
көрсөтүү(түрү(туура));
көрсөтүү(түрү("салам"));
көрсөтүү(түрү(бош));
көрсөтүү(түрү(функция() { 1 }));
көрсөтүү(түрү(тизме));
көрсөтүү(түрү({"а": 1}));
көрсөтүү(сап([туура, ката, бош, 7]));
`,
			want: strings.Join([]string{
				"3",
				"3",
				"2",
				"10",
				"30",
				"[20, 30]",
				"[10, 20, 30]",
				"[10, 20, 30, 40]",
				"бош",
				"БҮТҮН_САН",
				"ЛОГИКАЛЫК",
				"САП",
				"БОШ",
				"ФУНКЦИЯ",
				"ТИЗМЕ",
				"СӨЗДҮК",
				"[туура, ката, бош, 7]",
			}, "\n") + "\n",
		},
		{
			name: "hashes missing key null and index assignment",
			code: `
сакта ачкыч = "борбор";
сакта өлкө = {"аты": "Кыргызстан", ачкыч: "Бишкек"};
көрсөтүү(өлкө["аты"]);
көрсөтүү(өлкө["борбор"]);
көрсөтүү(сап(өлкө["жок"] == бош));
өлкө["облус"] = 7;
көрсөтүү(өлкө["облус"]);
сакта сандар = [1, 2, 3];
сандар[1] = 99;
көрсөтүү(сап(сандар));
көрсөтүү(сап(сандар[10] == бош));
`,
			want: "Кыргызстан\nБишкек\nтуура\n7\n[1, 99, 3]\nтуура\n",
		},
		{
			name: "re-let in same scope and shadowed builtin",
			code: `
сакта узундук = 10;
сакта узундук = узундук + 5;
көрсөтүү(узундук);
функция өзгөрт(а) {
  сакта а = а * 3;
  а
}
көрсөтүү(өзгөрт(4));
`,
			want: "15\n12\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			js := parseAndTranspile(t, tc.code)
			got := runNode(t, js)
			if got != tc.want {
				t.Fatalf("stdout mismatch:\ngot:\n%q\nwant:\n%q\n--- JS ---\n%s", got, tc.want, js)
			}
		})
	}
}

func runNodeExpectError(t *testing.T, js string) {
	t.Helper()
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in PATH; skipping JS execution test")
	}
	cmd := exec.Command(nodePath, "-e", js)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected node execution error, but succeeded with output %q\n--- JS ---\n%s", string(out), js)
	}
}

func TestHelperRegistryConsistency(t *testing.T) {
	if len(helperOrder) != len(helperDefs) {
		t.Fatalf("helperOrder len (%d) != helperDefs len (%d)", len(helperOrder), len(helperDefs))
	}
	seen := make(map[string]bool, len(helperOrder))
	for _, name := range helperOrder {
		if seen[name] {
			t.Fatalf("duplicate helper %q in helperOrder", name)
		}
		seen[name] = true
		if _, ok := helperDefs[name]; !ok {
			t.Fatalf("helper %q in helperOrder missing from helperDefs", name)
		}
	}
	for builtin, helper := range builtinHelpers {
		if _, ok := helperDefs[helper]; !ok {
			t.Fatalf("builtin %q maps to missing helper %q", builtin, helper)
		}
	}
}

func TestTranspilePhase2GoldenFloatsAndHybridDivision(t *testing.T) {
	t.Run("float literals and float hash keys", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта а = 3.14;
сакта б = 2.0;
сакта в = 0.0;
сакта с = {1.5: "бир жарым", 2.0: "эки"};
`)
		want := "let а = 3.14;\nlet б = 2.0;\nlet в = 0.0;\nlet с = {1.5: \"бир жарым\", 2.0: \"эки\"};\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
		if strings.Contains(js, "__alipp_") {
			t.Fatalf("expected no helpers, got:\n%s", js)
		}
	})

	t.Run("special float values NaN and Inf", func(t *testing.T) {
		prog := &ast.Program{
			Statements: []ast.Statement{
				&ast.ExpressionStatement{Expression: &ast.FloatLiteral{Value: math.NaN()}},
				&ast.ExpressionStatement{Expression: &ast.FloatLiteral{Value: math.Inf(1)}},
				&ast.ExpressionStatement{Expression: &ast.FloatLiteral{Value: math.Inf(-1)}},
			},
		}
		js, err := Transpile(prog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "NaN;\nInfinity;\n-Infinity;\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("hybrid division int vs float vs unknown", func(t *testing.T) {
		jsFloat := parseAndTranspile(t, `
сакта а = 7;
сакта б = 2.0;
а / б;
7.5 / 2;
7 / 2;
`)
		wantFloat := "let а = 7;\nlet б = 2.0;\n(а / б);\n(7.5 / 2);\nMath.trunc(7 / 2);\n"
		if jsFloat != wantFloat {
			t.Fatalf("got:\n%s\nwant:\n%s", jsFloat, wantFloat)
		}
		if strings.Contains(jsFloat, "__alipp_div") {
			t.Fatalf("expected zero helpers for statically known int/float division:\n%s", jsFloat)
		}

		jsUnknown := parseAndTranspile(t, `
функция бөлүү(а, б) {
  а / б
}
`)
		if !strings.Contains(jsUnknown, "function __alipp_div") {
			t.Fatalf("expected __alipp_div helper for unknown parameter division:\n%s", jsUnknown)
		}
		wantSuffix := "function бөлүү(а, б) {\n  return __alipp_div(а, б);\n}\n"
		if !strings.HasSuffix(jsUnknown, "\n\n"+wantSuffix) {
			t.Fatalf("got:\n%s\nwant suffix:\n%s", jsUnknown, wantSuffix)
		}
	})

	t.Run("cross-scope reassignment widens kind to unknown", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта х = 10;
эгер (туура) {
  х = 2.5;
}
х / 2;
`)
		if !strings.Contains(js, "function __alipp_div") {
			t.Fatalf("expected __alipp_div after cross-scope float reassignment:\n%s", js)
		}
		if !strings.Contains(js, "__alipp_div(х, 2);") {
			t.Fatalf("expected __alipp_div(х, 2), got:\n%s", js)
		}
	})

	t.Run("loop body mutation widening vs int-preserving loop", func(t *testing.T) {
		jsWidened := parseAndTranspile(t, `
сакта х = 10;
кайтала (х > 1) {
  көрсөтүү(х / 2);
  х = 2.5;
}
`)
		if !strings.Contains(jsWidened, "__alipp_div(х, 2)") {
			t.Fatalf("expected __alipp_div(х, 2) inside loop when х changes kind in body:\n%s", jsWidened)
		}

		jsIntLoop := parseAndTranspile(t, `
үчүн (сакта и = 0; и < 5; и += 1) {
  көрсөтүү(и / 2);
}
`)
		if strings.Contains(jsIntLoop, "__alipp_div") {
			t.Fatalf("expected Math.trunc(и / 2) without __alipp_div for int loop counter:\n%s", jsIntLoop)
		}
		if !strings.Contains(jsIntLoop, "Math.trunc(и / 2)") {
			t.Fatalf("expected Math.trunc(и / 2), got:\n%s", jsIntLoop)
		}
	})

	t.Run("direct type builtin on known float emits constant string", func(t *testing.T) {
		js := parseAndTranspile(t, `
көрсөтүү(түрү(2.0));
көрсөтүү(түрү(бөлчөк(5)));
көрсөтүү(түрү(даража(2, 3)));
көрсөтүү(түрү(тамыр(4)));
`)
		want := "console.log(\"БӨЛЧӨК_САН\");\nconsole.log(\"БӨЛЧӨК_САН\");\nconsole.log(\"БӨЛЧӨК_САН\");\nconsole.log(\"БӨЛЧӨК_САН\");\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspilePhase2GoldenLoopsAndControlFlow(t *testing.T) {
	t.Run("for loop scoping and full header", func(t *testing.T) {
		js := parseAndTranspile(t, `
үчүн (сакта и = 0; и < 3; и += 1) {
  көрсөтүү(и);
}
сакта и = 100;
`)
		want := "for (let и = 0; (и < 3); и += 1) {\n  console.log(и);\n}\nlet и = 100;\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("for loop omitted clauses and break continue", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта и = 0;
үчүн (; ;) {
  и += 1;
  эгер (и == 2) {
    улант;
  }
  эгер (и > 4) {
    токтот;
  }
}
`)
		want := `let и = 0;
for (;;) {
  и += 1;
  if ((и === 2)) {
    continue;
  }
  if ((и > 4)) {
    break;
  }
}
`
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("for loop tail-return and expression IIFE contexts", func(t *testing.T) {
		jsTail := parseAndTranspile(t, `
функция айлан() {
  үчүн (сакта и = 0; и < 2; и += 1) {
    көрсөтүү(и);
  }
}
`)
		wantTail := "function айлан() {\n  for (let и = 0; (и < 2); и += 1) {\n    console.log(и);\n  }\n  return null;\n}\n"
		if jsTail != wantTail {
			t.Fatalf("got:\n%s\nwant:\n%s", jsTail, wantTail)
		}

		jsExpr := parseAndTranspile(t, `сакта н = үчүн (; ката;) { 1 };`)
		wantExpr := "let н = (() => {\n  for (; false;) {\n    1;\n  }\n  return null;\n})();\n"
		if jsExpr != wantExpr {
			t.Fatalf("got:\n%s\nwant:\n%s", jsExpr, wantExpr)
		}
	})

	t.Run("break and continue in tail-return block emit no dead return null", func(t *testing.T) {
		js := parseAndTranspile(t, `
функция сыноо(х) {
  эгер (х > 0) {
    токтот;
  } же {
    улант;
  }
}
`)
		want := "function сыноо(х) {\n  if ((х > 0)) {\n    break;\n  } else {\n    continue;\n  }\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspilePhase2GoldenCompoundAssignments(t *testing.T) {
	t.Run("identifier compound assignments and hybrid /=", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта а = 10;
а += 5;
а -= 3;
а *= 2;
а %= 7;
а /= 2;
сакта б = 10.0;
б /= 4;
`)
		want := "let а = 10;\nа += 5;\nа -= 3;\nа *= 2;\nа %= 7;\nа = Math.trunc(а / 2);\nlet б = 10.0;\nб /= 4;\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})

	t.Run("unknown identifier /= and non-trivial index /= use IIFE", func(t *testing.T) {
		js := parseAndTranspile(t, `
функция өзгөрт(х, тизме, алуу) {
  х /= 2;
  тизме[0] /= 2;
  тизме[алуу()] /= 2;
  х += 1
}
`)
		if !strings.Contains(js, "function __alipp_div") {
			t.Fatalf("expected __alipp_div helper in:\n%s", js)
		}
		if !strings.Contains(js, "х = __alipp_div(х, 2);") {
			t.Fatalf("expected х = __alipp_div(х, 2); in:\n%s", js)
		}
		if !strings.Contains(js, "тизме[0] = __alipp_div(тизме[0], 2);") {
			t.Fatalf("expected trivial index /= without IIFE in:\n%s", js)
		}
		if !strings.Contains(js, "(() => { const __t = тизме, __k = алуу(); return __t[__k] = __alipp_div(__t[__k], 2); })();") {
			t.Fatalf("expected non-trivial index /= IIFE in:\n%s", js)
		}
		if !strings.Contains(js, "return х += 1;") {
			t.Fatalf("expected tail-return compound assign in:\n%s", js)
		}
	})

	t.Run("compound assign in expression context is parenthesized", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта а = 5;
сакта б = (а += 3) + 1;
`)
		want := "let а = 5;\nlet б = ((а += 3) + 1);\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
	})
}

func TestTranspilePhase2GoldenIndexingHelperDepsAndShadowing(t *testing.T) {
	t.Run("string and unknown indexing uses __alipp_index while array and hash do not", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта с = "өңү";
сакта тамга = с[1];
сакта т = [10, 20];
сакта эл = т[0];
сакта х = {"а": 1};
сакта м = х["а"];
`)
		if !strings.Contains(js, "function __alipp_index") {
			t.Fatalf("expected __alipp_index helper in:\n%s", js)
		}
		if !strings.Contains(js, "let тамга = __alipp_index(с, 1);") {
			t.Fatalf("expected __alipp_index for string indexing:\n%s", js)
		}
		if !strings.Contains(js, "let эл = (т[0] ?? null);") {
			t.Fatalf("expected direct array indexing:\n%s", js)
		}
		if !strings.Contains(js, "let м = (х[\"а\"] ?? null);") {
			t.Fatalf("expected direct hash indexing:\n%s", js)
		}
	})

	t.Run("helperDeps emits __alipp_str before __alipp_join for бириктир", func(t *testing.T) {
		js := parseAndTranspile(t, `көрсөтүү(бириктир([1, туура], ", "));`)
		strIdx := strings.Index(js, "function __alipp_str")
		joinIdx := strings.Index(js, "function __alipp_join")
		if strIdx == -1 || joinIdx == -1 {
			t.Fatalf("expected both __alipp_str and __alipp_join in:\n%s", js)
		}
		if strIdx >= joinIdx {
			t.Fatalf("expected __alipp_str before __alipp_join:\n%s", js)
		}
	})

	t.Run("known boolean variables and builtins skip __alipp_truthy", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта бар = камтыйт("салам", "лам");
эгер (бар) {
  көрсөтүү("ооба");
}
`)
		if strings.Contains(js, "__alipp_truthy") {
			t.Fatalf("expected no __alipp_truthy for known boolean var:\n%s", js)
		}
		if !strings.Contains(js, "if (бар) {") {
			t.Fatalf("expected direct if (бар), got:\n%s", js)
		}
	})

	t.Run("shadowing new builtins prevents rewriting", func(t *testing.T) {
		js := parseAndTranspile(t, `
сакта диапазон = 10;
көрсөтүү(диапазон);
функция тест(бөл, тегеректе) {
  бөл + тегеректе
}
`)
		want := "let диапазон = 10;\nconsole.log(диапазон);\nfunction тест(бөл, тегеректе) {\n  return (бөл + тегеректе);\n}\n"
		if js != want {
			t.Fatalf("got:\n%s\nwant:\n%s", js, want)
		}
		if strings.Contains(js, "__alipp_") {
			t.Fatalf("shadowed builtins must not emit helpers:\n%s", js)
		}
	})
}

func TestNodeExecutionPhase2EndToEnd(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{
			name: "floats hybrid division and type parity",
			code: `
көрсөтүү(7 / 2);
көрсөтүү(-7 / 2);
көрсөтүү(7.0 / 2);
көрсөтүү(7 / 2.0);
көрсөтүү(3.5 + 1.5);
көрсөтүү(түрү(42));
көрсөтүү(түрү(3.14));
көрсөтүү(түрү(2.0));
көрсөтүү(түрү(бөлчөк(5)));
көрсөтүү(түрү(даража(2, 3)));
көрсөтүү(түрү(тамыр(4)));
функция бөлүү(а, б) { а / б }
көрсөтүү(бөлүү(7, 2));
көрсөтүү(бөлүү(7.5, 2));
көрсөтүү(бөлүү(-7, 2));
функция түрКөр(х) { түрү(х) }
көрсөтүү(түрКөр(10));
көрсөтүү(түрКөр(2.5));
сакта өзгөрмө = 7;
эгер (туура) {
  өзгөрмө = 7.5;
}
көрсөтүү(өзгөрмө / 2);
`,
			want: strings.Join([]string{
				"3",
				"-3",
				"3.5",
				"3.5",
				"5",
				"БҮТҮН_САН",
				"БӨЛЧӨК_САН",
				"БӨЛЧӨК_САН",
				"БӨЛЧӨК_САН",
				"БӨЛЧӨК_САН",
				"БӨЛЧӨК_САН",
				"3",
				"3.75",
				"-3",
				"БҮТҮН_САН",
				"БӨЛЧӨК_САН",
				"3.75",
			}, "\n") + "\n",
		},
		{
			name: "for loops break continue scoping and expression value",
			code: `
сакта сумма = 0;
үчүн (сакта и = 1; и <= 10; и += 1) {
  эгер (и % 2 == 0) {
    улант;
  }
  эгер (и > 7) {
    токтот;
  }
  сумма += и;
}
көрсөтүү(сумма);
сакта и = 99;
көрсөтүү(и);

сакта санак = 0;
үчүн (; ;) {
  санак += 1;
  эгер (санак == 3) {
    токтот;
  }
}
көрсөтүү(санак);

сакта циклМ = үчүн (сакта к = 0; к < 2; к += 1) { к };
көрсөтүү(сап(циклМ == бош));
`,
			want: "16\n99\n3\nтуура\n",
		},
		{
			name: "compound assignments including side-effect-once index /=",
			code: `
сакта а = 10;
а += 5;
а -= 3;
а *= 2;
а /= 5;
а %= 3;
көрсөтүү(а);

сакта б = 9.0;
б /= 2;
көрсөтүү(б);

сакта сапча = "Салам";
сапча += ", Кыргызстан!";
көрсөтүү(сапча);

сакта тизме = [7, 15, 20];
сакта чакыруу = 0;
функция индексАл() {
  чакыруу += 1;
  1
}
тизме[индексАл()] /= 2;
көрсөтүү(сап(тизме));
көрсөтүү(чакыруу);

сакта х = 4;
сакта у = (х += 6) * 2;
көрсөтүү(х);
көрсөтүү(у);

сакта сөздүк = {"упай": 10};
сөздүк["упай"] += 25;
көрсөтүү(сөздүк["упай"]);
`,
			want: strings.Join([]string{
				"1",
				"4.5",
				"Салам, Кыргызстан!",
				"[7, 7, 20]",
				"1",
				"10",
				"20",
				"35",
			}, "\n") + "\n",
		},
		{
			name: "UTF-8 string indexing and Hash str formatting",
			code: `
көрсөтүү("өңү"[0]);
көрсөтүү("өңү"[1]);
көрсөтүү("өңү"[2]);
көрсөтүү(сап("өңү"[3] == бош));
көрсөтүү(сап("өңү"[-1] == бош));
көрсөтүү(сап("өңү"[1.5] == бош));
сакта эмодзи = "А😀Ө";
көрсөтүү(эмодзи[1]);
көрсөтүү(эмодзи[2]);
функция ал(х, и) { х[и] }
көрсөтүү(ал("өңү", 1));
көрсөтүү(ал([10, 20, 30], 2));
көрсөтүү(ал({"шаар": "Ош"}, "шаар"));
көрсөтүү(сап({"б": 2, "а": [туура, бош]}));
`,
			want: strings.Join([]string{
				"ө",
				"ң",
				"ү",
				"туура",
				"туура",
				"туура",
				"😀",
				"Ө",
				"ң",
				"30",
				"Ош",
				"{а: [туура, бош], б: 2}",
			}, "\n") + "\n",
		},
		{
			name: "type conversion builtins логика сан бөлчөк",
			code: `
көрсөтүү(сап(логика(0)));
көрсөтүү(сап(логика("")));
көрсөтүү(сап(логика(ката)));
көрсөтүү(сап(логика(бош)));
көрсөтүү(сап(логика(туура)));
көрсөтүү(сан(3.9));
көрсөтүү(сан(-3.9));
көрсөтүү(сан(-0.5));
көрсөтүү(сан(туура));
көрсөтүү(сан(ката));
көрсөтүү(сан("  -42 "));
көрсөтүү(сан("+7"));
көрсөтүү(сан("-0"));
көрсөтүү(бөлчөк(5));
көрсөтүү(бөлчөк(" 3.14 "));
көрсөтүү(бөлчөк(".5"));
көрсөтүү(бөлчөк("1e-2"));
көрсөтүү(бөлчөк("-0.0"));
көрсөтүү(бөлчөк(туура));
көрсөтүү(бөлчөк(ката));
`,
			want: strings.Join([]string{
				"туура",
				"туура",
				"ката",
				"ката",
				"туура",
				"3",
				"-3",
				"0",
				"1",
				"0",
				"-42",
				"7",
				"0",
				"5",
				"3.14",
				"0.5",
				"0.01",
				"0",
				"1",
				"0",
			}, "\n") + "\n",
		},
		{
			name: "string and slice builtins бөл бириктир камтыйт алмаштыр чоң кичине тазала кес",
			code: `
көрсөтүү(сап(бөл("а,б,в", ",")));
көрсөтүү(сап(бөл("өңү", "")));
көрсөтүү(бириктир(["Бишкек", "Ош", "Нарын"], " - "));
көрсөтүү(бириктир([1, туура, ката, бош], ","));
көрсөтүү(сап(камтыйт("Кыргызстан", "гыз")));
көрсөтүү(сап(камтыйт("Кыргызстан", "жок")));
көрсөтүү(сап(камтыйт([10, 20, 30], 20)));
көрсөтүү(сап(камтыйт([10, 20, 30], 99)));
көрсөтүү(алмаштыр("а б а", "а", "$&!"));
көрсөтүү(алмаштыр("өң", "", "-"));
көрсөтүү(алмаштыр("", "", "-"));
көрсөтүү(чоң("салам өңү"));
көрсөтүү(кичине("САЛАМ ӨҢҮ"));
көрсөтүү(тазала("  \t Бишкек \n "));
көрсөтүү(кес("Кыргызстан", 0, 6));
көрсөтүү(кес("Кыргызстан", 6));
көрсөтүү(кес("өңү", -5, 2));
көрсөтүү(кес("өңү", 2, 1));
көрсөтүү(кес("өңү", 1, 99));
көрсөтүү(сап(кес([1, 2, 3, 4], 1, 3)));
көрсөтүү(сап(кес([1, 2, 3, 4], 2)));
көрсөтүү(сап(кес([1, 2, 3], 5, 10)));
көрсөтүү(сап(кес([1, 2, 3], -2, 2)));
`,
			want: strings.Join([]string{
				"[а, б, в]",
				"[ө, ң, ү]",
				"Бишкек - Ош - Нарын",
				"1,туура,ката,бош",
				"туура",
				"ката",
				"туура",
				"ката",
				"$&! б $&!",
				"-ө-ң-",
				"-",
				"САЛАМ ӨҢҮ",
				"салам өңү",
				"Бишкек",
				"Кыргыз",
				"стан",
				"өң",
				"",
				"ңү",
				"[2, 3]",
				"[3, 4]",
				"[]",
				"[1, 2]",
			}, "\n") + "\n",
		},
		{
			name: "collection and math builtins ачкычтар маанилер диапазон модуль минимум максимум даража тамыр тегеректе",
			code: `
сакта сөздүк = {"в": 3, "а": 1, "б": 2};
көрсөтүү(сап(ачкычтар(сөздүк)));
көрсөтүү(сап(маанилер(сөздүк)));
көрсөтүү(сап(диапазон(5)));
көрсөтүү(сап(диапазон(2, 5)));
көрсөтүү(сап(диапазон(0, 10, 3)));
көрсөтүү(сап(диапазон(5, 0, -2)));
көрсөтүү(сап(диапазон(5, 2)));
көрсөтүү(модуль(-7));
көрсөтүү(модуль(-3.5));
көрсөтүү(минимум(7, 3));
көрсөтүү(минимум(-2.5, 4));
көрсөтүү(максимум(7, 3));
көрсөтүү(максимум(-2.5, 4));
көрсөтүү(даража(2, 10));
көрсөтүү(тамыр(9));
көрсөтүү(тегеректе(2.5));
көрсөтүү(тегеректе(-2.5));
көрсөтүү(тегеректе(-0.4));
көрсөтүү(тегеректе(3.2));
`,
			want: strings.Join([]string{
				"[а, б, в]",
				"[1, 2, 3]",
				"[0, 1, 2, 3, 4]",
				"[2, 3, 4]",
				"[0, 3, 6, 9]",
				"[5, 3, 1]",
				"[]",
				"7",
				"3.5",
				"3",
				"-2.5",
				"7",
				"4",
				"1024",
				"3",
				"3",
				"-3",
				"0",
				"3",
			}, "\n") + "\n",
		},
		{
			name: "combined idiomatic Kyrgyz program using all Phase 2 features",
			code: `
сакта маалымат = "  бишкек:120.5 , ош:85.2 , нарын:40.8  ";
сакта бөлүктөр = бөл(тазала(маалымат), ",");
сакта жыйынтык = {};
сакта жалпы = 0.0;

үчүн (сакта и = 0; и < узундук(бөлүктөр); и += 1) {
  сакта жуп = бөл(тазала(бөлүктөр[и]), ":");
  сакта шаар = чоң(кес(жуп[0], 0, 1)) + кес(жуп[0], 1);
  сакта маани = бөлчөк(жуп[1]);
  жыйынтык[шаар] = тегеректе(маани);
  жалпы += маани;
}

сакта орточо = жалпы / узундук(ачкычтар(жыйынтык));
көрсөтүү(бириктир(ачкычтар(жыйынтык), ", "));
көрсөтүү(сап(жыйынтык));
көрсөтүү(тегеректе(орточо));
көрсөтүү(жыйынтык["Ош"]);
көрсөтүү(алмаштыр("өңү", "ң", "Н")[1]);
`,
			want: strings.Join([]string{
				"Бишкек, Нарын, Ош",
				"{Бишкек: 121, Нарын: 41, Ош: 85}",
				"82",
				"85",
				"Н",
			}, "\n") + "\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			js := parseAndTranspile(t, tc.code)
			got := runNode(t, js)
			if got != tc.want {
				t.Fatalf("stdout mismatch:\ngot:\n%q\nwant:\n%q\n--- JS ---\n%s", got, tc.want, js)
			}
		})
	}
}

func TestNodeExecutionPhase2RuntimeErrors(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{name: "сан rejects float string", code: `сан("3.14");`},
		{name: "сан rejects trailing chars", code: `сан("12abc");`},
		{name: "сан rejects hex string", code: `сан("0x10");`},
		{name: "бөлчөк rejects NaN string", code: `бөлчөк("NaN");`},
		{name: "бөлчөк rejects Infinity string", code: `бөлчөк("Infinity");`},
		{name: "диапазон rejects zero step", code: `диапазон(0, 5, 0);`},
		{name: "тамыр rejects negative input", code: `тамыр(-1);`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			js := parseAndTranspile(t, tc.code)
			runNodeExpectError(t, js)
		})
	}
}
