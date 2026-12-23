package evaluator

import (
	"bytes"
	"math"
	"testing"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/object"
	"github.com/asanoviskhak/alipp/src/parser"
)

func testEval(t *testing.T, input string) object.Object {
	t.Helper()
	obj, _ := testEvalWithOutput(t, input)
	return obj
}

func testEvalWithOutput(t *testing.T, input string) (object.Object, string) {
	t.Helper()
	l := lexer.New(input)
	p := parser.NewParser(l)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parser had %d errors for %q: %v", len(errs), input, errs)
	}
	env := object.NewEnvironment()
	var buf bytes.Buffer
	env.SetOutput(&buf)
	return Eval(program, env), buf.String()
}

func testIntegerObject(t *testing.T, obj object.Object, expected int64) bool {
	t.Helper()
	result, ok := obj.(*object.Integer)
	if !ok {
		t.Errorf("object is not *object.Integer. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%d, want=%d", result.Value, expected)
		return false
	}
	return true
}

func testFloatObject(t *testing.T, obj object.Object, expected float64) bool {
	t.Helper()
	result, ok := obj.(*object.Float)
	if !ok {
		t.Errorf("object is not *object.Float. got=%T (%+v)", obj, obj)
		return false
	}
	if math.IsNaN(result.Value) || math.Abs(result.Value-expected) > 1e-9 {
		t.Errorf("object has wrong value. got=%g, want=%g", result.Value, expected)
		return false
	}
	return true
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) bool {
	t.Helper()
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Errorf("object is not *object.Boolean. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%t, want=%t", result.Value, expected)
		return false
	}
	return true
}

func testStringObject(t *testing.T, obj object.Object, expected string) bool {
	t.Helper()
	result, ok := obj.(*object.String)
	if !ok {
		t.Errorf("object is not *object.String. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%q, want=%q", result.Value, expected)
		return false
	}
	return true
}

func testNullObject(t *testing.T, obj object.Object) bool {
	t.Helper()
	if obj != NULL {
		t.Errorf("object is not NULL. got=%T (%+v)", obj, obj)
		return false
	}
	return true
}

func testErrorObject(t *testing.T, obj object.Object, expectedMsg string) bool {
	t.Helper()
	errObj, ok := obj.(*object.Error)
	if !ok {
		t.Errorf("expected *object.Error, got=%T (%+v)", obj, obj)
		return false
	}
	if errObj.Message != expectedMsg {
		t.Errorf("wrong error message. got=%q, want=%q", errObj.Message, expectedMsg)
		return false
	}
	return true
}

func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"-10", -10},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"20 + 2 * -10", 0},
		{"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30},
		{"3 * 3 * 3 + 10", 37},
		{"3 * (3 * 3) + 10", 37},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
		{"10 % 3", 1},
		{"17 % 5", 2},
		{"20 % 4", 0},
		{"-7 % 3", -1},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"туура", true},
		{"ката", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 < 1", false},
		{"1 > 1", false},
		{"1 <= 1", true},
		{"1 <= 2", true},
		{"2 <= 1", false},
		{"1 >= 1", true},
		{"2 >= 1", true},
		{"1 >= 2", false},
		{"1 == 1", true},
		{"1 != 1", false},
		{"1 == 2", false},
		{"1 != 2", true},
		{"туура == туура", true},
		{"ката == ката", true},
		{"туура == ката", false},
		{"туура != ката", true},
		{"ката != туура", true},
		{"бош == бош", true},
		{"бош != бош", false},
		{"бош == ката", false},
		{"бош != ката", true},
		{"1 == \"1\"", false},
		{"1 != \"1\"", true},
		{"туура == 1", false},
		{"туура != 1", true},
		{"[1, 2] == [1, 2]", false},
		{"[1, 2] != [1, 2]", true},
		{"сакта а = [1, 2]; а == а", true},
		{"сакта а = [1, 2]; а != а", false},
		{"(1 < 2) == туура", true},
		{"(1 < 2) == ката", false},
		{"(1 > 2) == туура", false},
		{"(1 > 2) == ката", true},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestBangOperatorAndTruthiness(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"!туура", false},
		{"!ката", true},
		{"!5", false},
		{"!0", false},
		{`!""`, false},
		{"!бош", true},
		{"!!туура", true},
		{"!!ката", false},
		{"!!5", true},
		{"!!0", true},
		{`!!""`, true},
		{"!!бош", false},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestLogicalShortCircuit(t *testing.T) {
	boolTests := []struct {
		input    string
		expected bool
	}{
		{"туура && туура", true},
		{"туура && ката", false},
		{"ката && туура", false},
		{"ката && ката", false},
		{"туура || туура", true},
		{"туура || ката", true},
		{"ката || туура", true},
		{"ката || ката", false},
		// Short-circuit prevents division by zero on RHS
		{"ката && (1 / 0)", false},
		{"бош && (1 / 0)", false},
		{"туура || (1 / 0)", true},
		{"1 || (1 / 0)", true},
		{"0 || (1 / 0)", true},
		{`"" || (1 / 0)`, true},
		// Strict boolean return values based on truthiness
		{"туура && 42", true},
		{"туура && 0", true},
		{"туура && бош", false},
		{"ката || 42", true},
		{"бош || \"салам\"", true},
		{"бош || ката", false},
		{"ката || бош", false},
	}

	for _, tt := range boolTests {
		evaluated := testEval(t, tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}

	// Verify RHS IS evaluated when not short-circuited
	errTests := []struct {
		input   string
		wantErr string
	}{
		{"туура && (1 / 0)", "division by zero"},
		{"ката || (1 / 0)", "division by zero"},
		{"(1 / 0) && ката", "division by zero"},
		{"(1 / 0) || туура", "division by zero"},
	}

	for _, tt := range errTests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.wantErr)
	}
}

func TestStringOperations(t *testing.T) {
	concatTests := []struct {
		input    string
		expected string
	}{
		{`"Салам, дүйнө!"`, "Салам, дүйнө!"},
		{`"Салам, " + "Кыргызстан!"`, "Салам, Кыргызстан!"},
		{`"ө" + "ң" + "ү"`, "өңү"},
		{`"" + ""`, ""},
	}
	for _, tt := range concatTests {
		evaluated := testEval(t, tt.input)
		testStringObject(t, evaluated, tt.expected)
	}

	cmpTests := []struct {
		input    string
		expected bool
	}{
		{`"өңү" == "өңү"`, true},
		{`"өңү" != "өңү"`, false},
		{`"алма" == "өрүк"`, false},
		{`"алма" != "өрүк"`, true},
		{`"а" < "б"`, true},
		{`"б" < "а"`, false},
		{`"б" > "а"`, true},
		{`"а" <= "а"`, true},
		{`"а" <= "б"`, true},
		{`"б" >= "б"`, true},
		{`"б" >= "а"`, true},
		{`"а" >= "б"`, false},
	}
	for _, tt := range cmpTests {
		evaluated := testEval(t, tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{"эгер (туура) { 10 }", 10},
		{"эгер (ката) { 10 }", nil},
		{"эгер (1) { 10 }", 10},
		{"эгер (0) { 10 }", 10},
		{"эгер (бош) { 10 }", nil},
		{"эгер (1 < 2) { 10 }", 10},
		{"эгер (1 > 2) { 10 }", nil},
		{"эгер (1 > 2) { 10 } же { 20 }", 20},
		{"эгер (1 < 2) { 10 } же { 20 }", 10},
		{"эгер (1 > 2) { 10 } же эгер (2 > 3) { 20 } же { 30 }", 30},
		{"эгер (1 > 2) { 10 } же эгер (2 < 3) { 20 } же { 30 }", 20},
		{"эгер (1 > 2) { 10 } же эгер (2 > 3) { 20 }", nil},
		{"эгер (туура) { }", nil},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		default:
			testNullObject(t, evaluated)
		}
	}
}

func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{"кайтар 10;", 10},
		{"кайтар 10; 9;", 10},
		{"кайтар 2 * 5; 9;", 10},
		{"9; кайтар 2 * 5; 9;", 10},
		{"кайтар;", nil},
		{`
		эгер (10 > 1) {
			эгер (10 > 1) {
				кайтар 10;
			}
			кайтар 1;
		}
		`, 10},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		default:
			testNullObject(t, evaluated)
		}
	}
}

func TestLetAndAssignStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"сакта а = 5; а;", 5},
		{"сакта а = 5 * 5; а;", 25},
		{"сакта а = 5; сакта б = а; б;", 5},
		{"сакта а = 5; сакта б = а; сакта в = а + б + 5; в;", 15},
		{"сакта сан = 10; сан = 20; сан;", 20},
		{"сакта а = 1; сакта б = 2; а = б = 7; а + б;", 14},
		{`
		сакта сырткы = 1;
		функ өзгөрт() {
			сырткы = 99;
		}
		өзгөрт();
		сырткы;
		`, 99},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}

	// LetStatement evaluates to NULL
	testNullObject(t, testEval(t, "сакта х = 5;"))

	// Shadowing a builtin identifier
	evaluated := testEval(t, `сакта узундук = 123; узундук;`)
	testIntegerObject(t, evaluated, 123)
}

func TestWhileExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{`
		сакта i = 0;
		сакта сумма = 0;
		кайтала (i < 5) {
			сумма = сумма + i;
			i = i + 1;
		}
		сумма;
		`, 10},
		{`
		сакта i = 0;
		кайтала (i < 3) {
			i = i + 1;
		}
		`, 3},
		{`
		кайтала (ката) {
			100;
		}
		`, nil},
		{`
		функ тап() {
			сакта i = 0;
			кайтала (i < 10) {
				эгер (i == 4) {
					кайтар i * 10;
				}
				i = i + 1;
			}
			кайтар -1;
		}
		тап();
		`, 40},
		{`
		сакта i = 0;
		кайтала (i < 10) {
			эгер (i == 3) {
				кайтар 77;
			}
			i = i + 1;
		}
		999;
		`, 77},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		default:
			testNullObject(t, evaluated)
		}
	}
}

func TestFunctionsClosuresAndRecursion(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"сакта өздүк = функ(х) { х; }; өздүк(5);", 5},
		{"сакта өздүк = функция(х) { кайтар х; }; өздүк(5);", 5},
		{"сакта эки_эсе = функ(х) { х * 2; }; эки_эсе(5);", 10},
		{"сакта кошуу = функ(х, у) { х + у; }; кошуу(5 + 5, кошуу(5, 5));", 20},
		{"функ(х) { х; }(5)", 5},
		// Closure capturing outer variable
		{`
		функ кошкуч(х) {
			функ(у) { х + у };
		}
		сакта эки_кош = кошкуч(2);
		эки_кош(3);
		`, 5},
		// Standalone named recursive function (Fibonacci)
		{`
		функ фиб(n) {
			эгер (n <= 1) {
				кайтар n;
			}
			кайтар фиб(n - 1) + фиб(n - 2);
		}
		фиб(10);
		`, 55},
		// Anonymous recursive function bound via let (Factorial)
		{`
		сакта факт = функ(n) {
			эгер (n <= 1) {
				кайтар 1;
			}
			кайтар n * факт(n - 1);
		};
		факт(5);
		`, 120},
		// Named function expression IIFE recursion (not in outer env)
		{`
		(функ факт(n) {
			эгер (n <= 1) {
				кайтар 1;
			}
			кайтар n * факт(n - 1);
		})(6);
		`, 720},
		// Function with empty body returns NULL
		{`
		функ бош_ф() {}
		эгер (бош_ф() == бош) { 1 } же { 0 }
		`, 1},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestArraysAndIndexMutation(t *testing.T) {
	evaluated := testEval(t, "[1, 2 * 2, 3 + 3]")
	arr, ok := evaluated.(*object.Array)
	if !ok {
		t.Fatalf("object is not *object.Array. got=%T (%+v)", evaluated, evaluated)
	}
	if len(arr.Elements) != 3 {
		t.Fatalf("array has wrong num of elements. got=%d", len(arr.Elements))
	}
	testIntegerObject(t, arr.Elements[0], 1)
	testIntegerObject(t, arr.Elements[1], 4)
	testIntegerObject(t, arr.Elements[2], 6)

	tests := []struct {
		input    string
		expected any
	}{
		{"[1, 2, 3][0]", 1},
		{"[1, 2, 3][1]", 2},
		{"[1, 2, 3][2]", 3},
		{"сакта i = 0; [1][i];", 1},
		{"[1, 2, 3][1 + 1];", 3},
		{"сакта тизме = [1, 2, 3]; тизме[2];", 3},
		{"[1, 2, 3][3]", nil},
		{"[1, 2, 3][-1]", nil},
		{"сакта а = [10, 20, 30]; а[1] = 99; а[1];", 99},
		{"сакта а = [10, 20, 30]; сакта м = (а[0] = 5); м + а[0];", 10},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		default:
			testNullObject(t, evaluated)
		}
	}
}

func TestHashesAndIndexMutation(t *testing.T) {
	input := `
	сакта эки = "эки";
	{
		"бир": 10 - 9,
		эки: 1 + 1,
		"үч": 6 / 2,
		4: 4,
		туура: 5,
		ката: 6
	}
	`
	evaluated := testEval(t, input)
	result, ok := evaluated.(*object.Hash)
	if !ok {
		t.Fatalf("Eval didn't return *object.Hash. got=%T (%+v)", evaluated, evaluated)
	}

	expected := map[object.HashKey]int64{
		(&object.String{Value: "бир"}).HashKey(): 1,
		(&object.String{Value: "эки"}).HashKey(): 2,
		(&object.String{Value: "үч"}).HashKey():  3,
		(&object.Integer{Value: 4}).HashKey():    4,
		TRUE.HashKey():                           5,
		FALSE.HashKey():                          6,
	}

	if len(result.Pairs) != len(expected) {
		t.Fatalf("Hash has wrong num of pairs. got=%d, want=%d", len(result.Pairs), len(expected))
	}

	for expectedKey, expectedVal := range expected {
		pair, ok := result.Pairs[expectedKey]
		if !ok {
			t.Errorf("no pair for given key in Pairs")
			continue
		}
		testIntegerObject(t, pair.Value, expectedVal)
	}

	indexTests := []struct {
		input    string
		expected any
	}{
		{`{"аты": "Алиппе"}["аты"]`, "Алиппе"},
		{`{"аты": 5}["жок"]`, nil},
		{`сакта ачкыч = "сан"; {"сан": 5}[ачкыч]`, 5},
		{`{}["жок"]`, nil},
		{`{5: 5}[5]`, 5},
		{`{туура: 5}[туура]`, 5},
		{`{ката: 5}[ката]`, 5},
		// Hash mutation & upsert
		{`сакта с = {"а": 1}; с["а"] = 42; с["а"]`, 42},
		{`сакта с = {}; с["жаңы"] = 7; с["жаңы"]`, 7},
		{`сакта с = {}; с[10] = 100; с[10]`, 100},
	}

	for _, tt := range indexTests {
		evaluated := testEval(t, tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case string:
			testStringObject(t, evaluated, expected)
		default:
			testNullObject(t, evaluated)
		}
	}
}

func TestBuiltins(t *testing.T) {
	t.Run("узундук", func(t *testing.T) {
		tests := []struct {
			input    string
			expected any
		}{
			{`узундук("")`, 0},
			{`узундук("өңү")`, 3},
			{`узундук("Кыргызстан")`, 10},
			{`узундук([1, 2, 3])`, 3},
			{`узундук([])`, 0},
			{`узундук({"а": 1, "б": 2})`, 2},
			{`узундук({})`, 0},
			{`узундук(1)`, "argument to `узундук` not supported, got БҮТҮН_САН"},
			{`узундук("а", "б")`, "wrong number of arguments. got=2, want=1"},
		}
		for _, tt := range tests {
			evaluated := testEval(t, tt.input)
			switch expected := tt.expected.(type) {
			case int:
				testIntegerObject(t, evaluated, int64(expected))
			case string:
				testErrorObject(t, evaluated, expected)
			}
		}
	})

	t.Run("биринчи_акыркы", func(t *testing.T) {
		tests := []struct {
			input    string
			expected any
		}{
			{`биринчи([10, 20, 30])`, 10},
			{`биринчи([])`, nil},
			{`биринчи(1)`, "argument to `биринчи` must be ТИЗМЕ, got БҮТҮН_САН"},
			{`биринчи([1], [2])`, "wrong number of arguments. got=2, want=1"},
			{`акыркы([10, 20, 30])`, 30},
			{`акыркы([])`, nil},
			{`акыркы("салам")`, "argument to `акыркы` must be ТИЗМЕ, got САП"},
			{`акыркы()`, "wrong number of arguments. got=0, want=1"},
		}
		for _, tt := range tests {
			evaluated := testEval(t, tt.input)
			switch expected := tt.expected.(type) {
			case int:
				testIntegerObject(t, evaluated, int64(expected))
			case string:
				testErrorObject(t, evaluated, expected)
			default:
				testNullObject(t, evaluated)
			}
		}
	})

	t.Run("калган_immutability", func(t *testing.T) {
		testNullObject(t, testEval(t, `калган([])`))

		// Single element -> empty array
		evaluated := testEval(t, `узундук(калган([1]))`)
		testIntegerObject(t, evaluated, 0)

		// Immutability: mutating returned slice does not affect original
		evaluated = testEval(t, `
			сакта баштапкы = [1, 2, 3];
			сакта к = калган(баштапкы);
			к[0] = 999;
			баштапкы[1];
		`)
		testIntegerObject(t, evaluated, 2)

		testErrorObject(t, testEval(t, `калган(123)`), "argument to `калган` must be ТИЗМЕ, got БҮТҮН_САН")
		testErrorObject(t, testEval(t, `калган()`), "wrong number of arguments. got=0, want=1")
	})

	t.Run("кош_immutability", func(t *testing.T) {
		evaluated := testEval(t, `
			сакта баштапкы = [1, 2];
			сакта жаңы = кош(баштапкы, 3);
			жаңы[0] = 99;
			узундук(баштапкы) * 100 + баштапкы[0] * 10 + жаңы[2];
		`)
		// len(orig)=2 -> 200, orig[0]=1 -> 10, new[2]=3 -> 3 => 213
		testIntegerObject(t, evaluated, 213)

		testErrorObject(t, testEval(t, `кош(1, 2)`), "argument to `кош` must be ТИЗМЕ, got БҮТҮН_САН")
		testErrorObject(t, testEval(t, `кош([1])`), "wrong number of arguments. got=1, want=2")
	})

	t.Run("түрү_сап", func(t *testing.T) {
		strTests := []struct {
			input    string
			expected string
		}{
			{`түрү(42)`, object.INTEGER_OBJ},
			{`түрү(туура)`, object.BOOLEAN_OBJ},
			{`түрү("салам")`, object.STRING_OBJ},
			{`түрү(бош)`, object.NULL_OBJ},
			{`түрү([1, 2])`, object.ARRAY_OBJ},
			{`түрү({"а": 1})`, object.HASH_OBJ},
			{`түрү(функ(х) { х })`, object.FUNCTION_OBJ},
			{`түрү(көрсөтүү)`, object.BUILTIN_OBJ},
			{`сап(42)`, "42"},
			{`сап(туура)`, "туура"},
			{`сап(ката)`, "ката"},
			{`сап(бош)`, "бош"},
			{`сап("өңү")`, "өңү"},
			{`сап([1, 2, 3])`, "[1, 2, 3]"},
		}
		for _, tt := range strTests {
			evaluated := testEval(t, tt.input)
			testStringObject(t, evaluated, tt.expected)
		}

		testErrorObject(t, testEval(t, `түрү()`), "wrong number of arguments. got=0, want=1")
		testErrorObject(t, testEval(t, `сап(1, 2)`), "wrong number of arguments. got=2, want=1")
	})

	t.Run("көрсөтүү_output_capture_and_closures", func(t *testing.T) {
		obj, out := testEvalWithOutput(t, `
			көрсөтүү("Салам", 2026, туура, бош);
			көрсөтүү();
			функ жаса(аты) {
				функ() {
					көрсөтүү("Кесиптеш:", аты);
				}
			}
			сакта чакыр = жаса("Алиппе");
			чакыр();
		`)
		testNullObject(t, obj)
		want := "Салам 2026 туура бош\n\nКесиптеш: Алиппе\n"
		if out != want {
			t.Errorf("көрсөтүү output mismatch.\ngot:  %q\nwant: %q", out, want)
		}
	})
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{"5 + туура;", "type mismatch: БҮТҮН_САН + ЛОГИКАЛЫК"},
		{"5 + туура; 5;", "type mismatch: БҮТҮН_САН + ЛОГИКАЛЫК"},
		{"-туура", "unknown operator: -ЛОГИКАЛЫК"},
		{`-"салам"`, "unknown operator: -САП"},
		{"туура + ката;", "unknown operator: ЛОГИКАЛЫК + ЛОГИКАЛЫК"},
		{"5; туура + ката; 5", "unknown operator: ЛОГИКАЛЫК + ЛОГИКАЛЫК"},
		{"эгер (10 > 1) { туура + ката; }", "unknown operator: ЛОГИКАЛЫК + ЛОГИКАЛЫК"},
		{`"Салам" - "Дүйнө"`, "unknown operator: САП - САП"},
		{"10 / 0", "division by zero"},
		{"10 % 0", "modulo by zero"},
		{"белгисиз;", "identifier not found: белгисиз"},
		{"жоқ_өзгөрмө = 5;", "identifier not found: жоқ_өзгөрмө"},
		{`{"аты": "Алиппе"}[функ(х) { х }];`, "unusable as hash key: ФУНКЦИЯ"},
		{`{[1, 2]: "маани"}`, "unusable as hash key: ТИЗМЕ"},
		{`сакта с = {}; с[[1]] = 2;`, "unusable as hash key: ТИЗМЕ"},
		{`сакта а = [1, 2]; а["0"] = 3;`, "array index must be БҮТҮН_САН, got САП"},
		{`сакта а = [1, 2]; а[2] = 3;`, "array index out of bounds: 2 (length 2)"},
		{`сакта а = [1, 2]; а[-1] = 3;`, "array index out of bounds: -1 (length 2)"},
		{`сакта с = "салам"; с[0] = "к";`, "index assignment not supported: САП"},
		{`"салам"["0"]`, "index operator not supported: САП[САП]"},
		{`"салам"[1.5]`, "index operator not supported: САП[БӨЛЧӨК_САН]"},
		{`[1, 2]["а"]`, "index operator not supported: ТИЗМЕ[САП]"},
		{`[1, 2][1.5]`, "index operator not supported: ТИЗМЕ[БӨЛЧӨК_САН]"},
		{`5(1, 2)`, "not a function: БҮТҮН_САН"},
		{`функ f(а, б) { а + б }; f(1);`, "wrong number of arguments: want=2, got=1"},
		{`кайтала (1 / 0) { 1 }`, "division by zero"},
		{`сакта i = 0; кайтала (i < 3) { 1 / 0 }`, "division by zero"},
		{`[1, 1 / 0, 3]`, "division by zero"},
		{`функ f(а, б) { а }; f(1, 1 / 0)`, "division by zero"},
		{`{"а": 1 / 0}`, "division by zero"},
	}

	for _, tt := range tests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.expectedMessage)
	}
}

func TestEvalFloatAndMixedNumeric(t *testing.T) {
	floatTests := []struct {
		input    string
		expected float64
	}{
		{"3.14", 3.14},
		{"0.0", 0.0},
		{"-3.14", -3.14},
		{"-0.0", 0.0},
		{"1.5 + 2.5", 4.0},
		{"5.5 - 2.0", 3.5},
		{"2.5 * 4.0", 10.0},
		{"5.0 / 2.0", 2.5},
		{"5.5 % 2.0", 1.5},
		{"-5.5 % 2.0", -1.5},
		// Mixed int / float arithmetic promotes to float
		{"1 + 2.5", 3.5},
		{"2.5 + 1", 3.5},
		{"5 - 1.5", 3.5},
		{"5.5 - 2", 3.5},
		{"2 * 3.5", 7.0},
		{"3.5 * 2", 7.0},
		{"5.0 / 2", 2.5},
		{"5 / 2.0", 2.5},
		{"5.5 % 2", 1.5},
		{"5 % 2.0", 1.0},
	}

	for _, tt := range floatTests {
		evaluated := testEval(t, tt.input)
		testFloatObject(t, evaluated, tt.expected)
	}

	// Int / Int remains truncating integer division
	testIntegerObject(t, testEval(t, "5 / 2"), 2)
	testIntegerObject(t, testEval(t, "-5 / 2"), -2)

	boolTests := []struct {
		input    string
		expected bool
	}{
		{"2 == 2.0", true},
		{"2.0 == 2", true},
		{"2 != 2.0", false},
		{"2.0 != 2", false},
		{"2 == 2.5", false},
		{"2 != 2.5", true},
		{"0.0 == -0.0", true},
		{"0 == -0.0", true},
		{"0.0 != -0.0", false},
		{`2.0 == "2.0"`, false},
		{`2.0 != "2.0"`, true},
		{"1.5 < 2", true},
		{"2 < 2.5", true},
		{"2.5 > 2", true},
		{"2 > 2.5", false},
		{"2 <= 2.0", true},
		{"2 >= 2.0", true},
		{"3.14 > 3.13", true},
		{"3.14 < 3.13", false},
		{"3.14 <= 3.14", true},
		{"3.14 >= 3.14", true},
		{"!0.0", false},
		{"!3.14", false},
		{"!!0.0", true},
	}

	for _, tt := range boolTests {
		evaluated := testEval(t, tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}

	// Builtins & hash keys with floats
	testStringObject(t, testEval(t, `түрү(3.14)`), object.FLOAT_OBJ)
	testStringObject(t, testEval(t, `сап(3.14)`), "3.14")
	testStringObject(t, testEval(t, `сап(-0.0)`), "0")
	testStringObject(t, testEval(t, `{3.14: "пи"}[3.14]`), "пи")
	testStringObject(t, testEval(t, `{-0.0: "нөл"}[0.0]`), "нөл")

	errTests := []struct {
		input   string
		wantErr string
	}{
		{"5.0 / 0", "division by zero"},
		{"5 / 0.0", "division by zero"},
		{"5.0 / 0.0", "division by zero"},
		{"5.0 / -0.0", "division by zero"},
		{"5.0 % 0", "modulo by zero"},
		{"5 % 0.0", "modulo by zero"},
		{"5.0 % 0.0", "modulo by zero"},
		{"5.0 % -0.0", "modulo by zero"},
		{`3.14 + "а"`, "type mismatch: БӨЛЧӨК_САН + САП"},
		{"3.14 + туура", "type mismatch: БӨЛЧӨК_САН + ЛОГИКАЛЫК"},
	}

	for _, tt := range errTests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.wantErr)
	}
}

func TestForExpressions(t *testing.T) {
	intTests := []struct {
		input    string
		expected int64
	}{
		// Standard sum loop
		{`
		сакта сумма = 0;
		үчүн (сакта i = 1; i <= 5; i += 1) {
			сумма += i;
		}
		сумма;
		`, 15},
		// For-loop evaluates to last body expression
		{`
		үчүн (сакта i = 0; i < 3; i += 1) {
			i * 10;
		}
		`, 20},
		// Init shadows outer variable without mutating it
		{`
		сакта i = 99;
		сакта сумма = 0;
		үчүн (сакта i = 0; i < 4; i += 1) {
			сумма += i;
		}
		i * 100 + сумма;
		`, 9906},
		// Omitted init
		{`
		сакта i = 0;
		сакта сумма = 0;
		үчүн (; i < 4; i += 1) {
			сумма += i;
		}
		сумма * 10 + i;
		`, 64},
		// Omitted condition (infinite until break)
		{`
		сакта сумма = 0;
		үчүн (сакта i = 0; ; i += 1) {
			эгер (i == 4) {
				токтот;
			}
			сумма += i;
		}
		сумма;
		`, 6},
		// Omitted post
		{`
		сакта сумма = 0;
		үчүн (сакта i = 0; i < 4; ) {
			сумма += i;
			i += 1;
		}
		сумма;
		`, 6},
		// All three clauses omitted
		{`
		сакта к = 0;
		үчүн (; ; ) {
			к += 1;
			эгер (к == 3) {
				токтот;
			}
		}
		к;
		`, 3},
		// Expression init (assigning existing variable)
		{`
		сакта i = 100;
		сакта сумма = 0;
		үчүн (i = 1; i <= 3; i += 1) {
			сумма += i;
		}
		сумма * 10 + i;
		`, 64},
		// Return inside for-loop inside function skips Post
		{`
		сакта пост_сан = 0;
		функ тап() {
			үчүн (сакта i = 0; i < 10; пост_сан += 1) {
				эгер (i == 2) {
					кайтар i * 10;
				}
				i += 1;
			}
			кайтар -1;
		}
		сакта ж = тап();
		ж * 10 + пост_сан;
		`, 202},
		// Top-level return inside for-loop
		{`
		үчүн (сакта i = 0; i < 10; i += 1) {
			эгер (i == 4) {
				кайтар 77;
			}
		}
		999;
		`, 77},
	}

	for _, tt := range intTests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}

	// Zero iterations returns NULL
	testNullObject(t, testEval(t, `үчүн (сакта i = 0; i < 0; i += 1) { 42; }`))

	// Scoping & error propagation
	errTests := []struct {
		input   string
		wantErr string
	}{
		// Loop init variable must not leak into outer scope
		{`үчүн (сакта жашыруун = 0; жашыруун < 2; жашыруун += 1) { }; жашыруун;`, "identifier not found: жашыруун"},
		// Errors in Init, Condition, Body, Post
		{`үчүн (сакта i = 1 / 0; i < 2; i += 1) { }`, "division by zero"},
		{`үчүн (сакта i = 0; 1 / 0; i += 1) { }`, "division by zero"},
		{`үчүн (сакта i = 0; i < 2; i += 1) { 1 / 0 }`, "division by zero"},
		{`үчүн (сакта i = 0; i < 2; i = 1 / 0) { }`, "division by zero"},
	}

	for _, tt := range errTests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.wantErr)
	}
}

func TestBreakAndContinue(t *testing.T) {
	// Break in while returns NULL and exits early
	testNullObject(t, testEval(t, `
	сакта i = 0;
	кайтала (i < 10) {
		эгер (i == 3) {
			токтот;
		}
		i += 1;
	}
	`))

	// Break in for returns NULL and skips Post
	testNullObject(t, testEval(t, `
	үчүн (сакта i = 0; i < 10; i += 1) {
		эгер (i == 3) {
			токтот;
		}
		i;
	}
	`))

	intTests := []struct {
		input    string
		expected int64
	}{
		// Break in while stops early
		{`
		сакта i = 0;
		сакта сумма = 0;
		кайтала (i < 10) {
			эгер (i == 5) {
				токтот;
			}
			сумма += i;
			i += 1;
		}
		сумма;
		`, 10},
		// Continue in while skips rest of body
		{`
		сакта i = 0;
		сакта сумма = 0;
		кайтала (i < 6) {
			i += 1;
			эгер (i % 2 == 0) {
				улант;
			}
			сумма += i;
		}
		сумма;
		`, 9},
		// Continue in while does NOT overwrite previous iteration's result
		{`
		сакта i = 0;
		кайтала (i < 3) {
			i += 1;
			эгер (i == 3) {
				улант;
			}
			i * 10;
		}
		`, 20},
		// Continue in for MUST execute Post and NOT overwrite previous result
		{`
		сакта сумма = 0;
		үчүн (сакта i = 0; i < 6; i += 1) {
			эгер (i % 2 == 0) {
				улант;
			}
			сумма += i;
		}
		сумма;
		`, 9},
		{`
		үчүн (сакта i = 1; i <= 3; i += 1) {
			эгер (i == 3) {
				улант;
			}
			i * 100;
		}
		`, 200},
		// Break in for skips Post
		{`
		сакта пост_сан = 0;
		үчүн (сакта i = 0; i < 5; пост_сан += 1) {
			эгер (i == 2) {
				токтот;
			}
			i += 1;
		}
		пост_сан;
		`, 2},
		// Nested for loops: break only exits inner loop
		{`
		сакта жыйынтык = 0;
		үчүн (сакта i = 0; i < 4; i += 1) {
			үчүн (сакта j = 0; j < 4; j += 1) {
				эгер (j == 2) {
					токтот;
				}
				жыйынтык += 1;
			}
		}
		жыйынтык;
		`, 8},
		// Nested for loops: continue only continues inner loop
		{`
		сакта жыйынтык = 0;
		үчүн (сакта i = 0; i < 3; i += 1) {
			үчүн (сакта j = 0; j < 4; j += 1) {
				эгер (j == 1) {
					улант;
				}
				жыйынтык += 1;
			}
		}
		жыйынтык;
		`, 9},
		// Nested mixed while inside for
		{`
		сакта жыйынтык = 0;
		үчүн (сакта i = 0; i < 3; i += 1) {
			сакта j = 0;
			кайтала (j < 5) {
				j += 1;
				эгер (j == 2) {
					улант;
				}
				эгер (j == 4) {
					токтот;
				}
				жыйынтык += 1;
			}
		}
		жыйынтык;
		`, 6},
		// Break inside let/return expression inside loop propagates cleanly without binding
		{`
		сакта к = 0;
		үчүн (сакта i = 0; i < 5; i += 1) {
			к = i;
			сакта х = эгер (i == 2) { токтот; } же { 1 };
		}
		к;
		`, 2},
		{`
		функ тест() {
			сакта к = 0;
			үчүн (сакта i = 0; i < 5; i += 1) {
				к = i;
				эгер (i == 2) {
					кайтар эгер (туура) { токтот; };
				}
			}
			кайтар к;
		}
		тест();
		`, 2},
	}

	for _, tt := range intTests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}

	// Continue on every iteration leaves result as NULL
	testNullObject(t, testEval(t, `
	үчүн (сакта i = 0; i < 3; i += 1) {
		улант;
		99;
	}
	`))

	// Boundary error cases: top-level and function boundary
	errTests := []struct {
		input   string
		wantErr string
	}{
		{"токтот;", "'токтот' outside of loop"},
		{"улант;", "'улант' outside of loop"},
		{"эгер (туура) { токтот; }", "'токтот' outside of loop"},
		{"эгер (туура) { улант; }", "'улант' outside of loop"},
		{"сакта х = эгер (туура) { токтот; };", "'токтот' outside of loop"},
		{"кайтар эгер (туура) { улант; };", "'улант' outside of loop"},
		// Calling a function with break/continue from inside a loop must error, NOT break/continue caller's loop
		{`
		функ үзүү() {
			токтот;
		}
		үчүн (сакта i = 0; i < 3; i += 1) {
			үзүү();
		}
		`, "'токтот' outside of loop"},
		{`
		функ өткөр() {
			улант;
		}
		сакта i = 0;
		кайтала (i < 3) {
			өткөр();
			i += 1;
		}
		`, "'улант' outside of loop"},
	}

	for _, tt := range errTests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.wantErr)
	}
}

func TestCompoundAssignments(t *testing.T) {
	// All 5 operators on identifiers (int)
	intTests := []struct {
		input    string
		expected int64
	}{
		{"сакта а = 10; а += 5; а;", 15},
		{"сакта а = 10; а -= 3; а;", 7},
		{"сакта а = 10; а *= 4; а;", 40},
		{"сакта а = 10; а /= 3; а;", 3},
		{"сакта а = 10; а %= 3; а;", 1},
		// Compound assignment expression evaluates to updated value
		{"сакта а = 5; сакта б = (а += 3); а * 10 + б;", 88},
		// Mutating outer variable from function
		{`
		сакта к = 10;
		функ кош() { к += 5; }
		кош();
		к;
		`, 15},
		// All 5 operators on array elements
		{"сакта а = [10, 20, 30, 40, 50]; а[0] += 5; а[1] -= 4; а[2] *= 2; а[3] /= 6; а[4] %= 7; а[0] + а[1] + а[2] + а[3] + а[4];", 15 + 16 + 60 + 6 + 1},
		// All 5 operators on hash values
		{`
		сакта с = {"a": 10, "b": 20, "c": 3, "d": 15, "e": 17};
		с["a"] += 5;
		с["b"] -= 4;
		с["c"] *= 7;
		с["d"] /= 4;
		с["e"] %= 5;
		с["a"] + с["b"] + с["c"] + с["d"] + с["e"];
		`, 15 + 16 + 21 + 3 + 2},
		// Single-evaluation side-effect test for array index compound assignment: getArr()[idx()] += 1
		{`
		сакта arr = [10, 20, 30];
		сакта arrCalls = 0;
		сакта idxCalls = 0;
		функ getArr() {
			arrCalls += 1;
			кайтар arr;
		}
		функ idx() {
			idxCalls += 1;
			кайтар 1;
		}
		сакта res = (getArr()[idx()] += 7);
		arrCalls * 1000 + idxCalls * 100 + arr[1] + res;
		`, 1000 + 100 + 27 + 27},
		// Single-evaluation side-effect test for hash index compound assignment
		{`
		сакта h = {"сан": 10};
		сакта hCalls = 0;
		сакта kCalls = 0;
		функ getH() {
			hCalls += 1;
			кайтар h;
		}
		функ getK() {
			kCalls += 1;
			кайтар "сан";
		}
		сакта res = (getH()[getK()] *= 3);
		hCalls * 1000 + kCalls * 100 + h["сан"] + res;
		`, 1000 + 100 + 30 + 30},
	}

	for _, tt := range intTests {
		evaluated := testEval(t, tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}

	// Float / mixed compound assignments
	testFloatObject(t, testEval(t, "сакта х = 5; х /= 2.0; х;"), 2.5)
	testFloatObject(t, testEval(t, "сакта х = 5.5; х %= 2; х;"), 1.5)
	testFloatObject(t, testEval(t, "сакта х = 1.5; х += 2; х;"), 3.5)

	// String += on identifier, array, hash
	testStringObject(t, testEval(t, `сакта с = "Салам"; с += ", Кыргызстан!"; с;`), "Салам, Кыргызстан!")
	testStringObject(t, testEval(t, `сакта а = ["ө"]; а[0] += "ңү"; а[0];`), "өңү")
	testStringObject(t, testEval(t, `сакта с = {"сөз": "Алип"}; с["сөз"] += "пе"; с["сөз"];`), "Алиппе")

	// Error leaves value unchanged (verify in shared env)
	t.Run("error_leaves_target_unchanged", func(t *testing.T) {
		evalInEnv := func(env *object.Environment, code string) object.Object {
			t.Helper()
			l := lexer.New(code)
			p := parser.NewParser(l)
			prog := p.ParseProgram()
			if errs := p.Errors(); len(errs) > 0 {
				t.Fatalf("parser errors for %q: %v", code, errs)
			}
			return Eval(prog, env)
		}

		env := object.NewEnvironment()
		evalInEnv(env, `сакта х = 10; сакта с = "салам"; сакта а = [10, 20]; сакта м = {"к": 10};`)

		testErrorObject(t, evalInEnv(env, `х /= 0;`), "division by zero")
		testIntegerObject(t, evalInEnv(env, `х;`), 10)

		testErrorObject(t, evalInEnv(env, `с += 1;`), "type mismatch: САП + БҮТҮН_САН")
		testStringObject(t, evalInEnv(env, `с;`), "салам")

		testErrorObject(t, evalInEnv(env, `а[0] /= 0;`), "division by zero")
		testIntegerObject(t, evalInEnv(env, `а[0];`), 10)

		testErrorObject(t, evalInEnv(env, `м["к"] %= 0;`), "modulo by zero")
		testIntegerObject(t, evalInEnv(env, `м["к"];`), 10)

		// Missing hash key defaults to NULL -> type mismatch, and does NOT insert key
		testErrorObject(t, evalInEnv(env, `м["жок"] += 1;`), "type mismatch: БОШ + БҮТҮН_САН")
		testIntegerObject(t, evalInEnv(env, `узундук(м);`), 1)
	})

	errTests := []struct {
		input   string
		wantErr string
	}{
		{"белгисиз += 1;", "identifier not found: белгисиз"},
		{`сакта а = [1, 2]; а["0"] += 1;`, "array index must be БҮТҮН_САН, got САП"},
		{`сакта а = [1, 2]; а[2] += 1;`, "array index out of bounds: 2 (length 2)"},
		{`сакта а = [1, 2]; а[-1] += 1;`, "array index out of bounds: -1 (length 2)"},
		{`сакта м = {}; м[[1]] += 1;`, "unusable as hash key: ТИЗМЕ"},
		{`сакта с = "салам"; с[0] += "!";`, "index assignment not supported: САП"},
	}

	for _, tt := range errTests {
		evaluated := testEval(t, tt.input)
		testErrorObject(t, evaluated, tt.wantErr)
	}
}

func TestUTF8StringIndexing(t *testing.T) {
	strTests := []struct {
		input    string
		expected string
	}{
		{`"Бишкек"[0]`, "Б"},
		{`"Бишкек"[5]`, "к"},
		{`"салам"[0]`, "с"},
		{`"өңү"[0]`, "ө"},
		{`"өңү"[1]`, "ң"},
		{`"өңү"[2]`, "ү"},
		{`"🎉🚀🌍"[0]`, "🎉"},
		{`"🎉🚀🌍"[1]`, "🚀"},
		{`"🎉🚀🌍"[2]`, "🌍"},
		{`"aө🚀"[0]`, "a"},
		{`"aө🚀"[1]`, "ө"},
		{`"aө🚀"[2]`, "🚀"},
		// Loop rebuilding string by rune indexing
		{`
		сакта с = "Өңү🚀";
		сакта ж = "";
		үчүн (сакта i = 0; i < узундук(с); i += 1) {
			ж += с[i];
		}
		ж;
		`, "Өңү🚀"},
	}

	for _, tt := range strTests {
		evaluated := testEval(t, tt.input)
		testStringObject(t, evaluated, tt.expected)
	}

	nullTests := []string{
		`"өңү"[-1]`,
		`"өңү"[3]`,
		`"Бишкек"[100]`,
		`""[0]`,
		`"🎉"[-1]`,
		`"🎉"[1]`,
	}

	for _, input := range nullTests {
		evaluated := testEval(t, input)
		testNullObject(t, evaluated)
	}
}

type dummyNode struct{}

func (d dummyNode) TokenLiteral() string { return "" }
func (d dummyNode) String() string       { return "" }

func TestDirectASTEdgeCases(t *testing.T) {
	env := object.NewEnvironment()

	testNullObject(t, Eval(nil, env))
	testNullObject(t, Eval(&ast.Program{}, env))
	testNullObject(t, Eval(&ast.BlockStatement{}, env))
	testNullObject(t, Eval(&ast.ExpressionStatement{}, env))
	testNullObject(t, Eval((*ast.ForExpression)(nil), env))
	testNullObject(t, Eval((*ast.WhileExpression)(nil), env))

	// Invalid assignment target constructed directly via AST
	assignErr := Eval(&ast.AssignExpression{
		Target: &ast.IntegerLiteral{Value: 1},
		Value:  &ast.IntegerLiteral{Value: 2},
	}, env)
	testErrorObject(t, assignErr, "invalid assignment target")

	// Compound assignment direct AST edge cases
	testErrorObject(t, Eval((*ast.CompoundAssignExpression)(nil), env), "invalid assignment target")
	testErrorObject(t, Eval(&ast.CompoundAssignExpression{
		Target:   &ast.Identifier{Value: "x"},
		Operator: "**=",
		Value:    &ast.IntegerLiteral{Value: 2},
	}, env), "unknown operator: **=")
	testErrorObject(t, Eval(&ast.CompoundAssignExpression{
		Target:   &ast.IntegerLiteral{Value: 1},
		Operator: "+=",
		Value:    &ast.IntegerLiteral{Value: 2},
	}, env), "invalid assignment target")

	// Compound assignment on a Hash with nil Pairs map
	env.Set("nilHash", &object.Hash{Pairs: nil})
	testErrorObject(t, Eval(&ast.CompoundAssignExpression{
		Target: &ast.IndexExpression{
			Left:  &ast.Identifier{Value: "nilHash"},
			Index: &ast.StringLiteral{Value: "k"},
		},
		Operator: "+=",
		Value:    &ast.IntegerLiteral{Value: 1},
	}, env), "type mismatch: БОШ + БҮТҮН_САН")

	// Unknown float infix operator constructed directly via AST
	floatOpErr := Eval(&ast.InfixExpression{
		Left:     &ast.FloatLiteral{Value: 1.5},
		Operator: "^",
		Right:    &ast.FloatLiteral{Value: 2.0},
	}, env)
	testErrorObject(t, floatOpErr, "unknown operator: БӨЛЧӨК_САН ^ БӨЛЧӨК_САН")

	// Direct AST ForExpression with BreakStatement in Init / Post
	initBreakErr := Eval(&ast.Program{
		Statements: []ast.Statement{
			&ast.ExpressionStatement{
				Expression: &ast.ForExpression{
					Init: &ast.BreakStatement{},
					Body: &ast.BlockStatement{},
				},
			},
		},
	}, env)
	testErrorObject(t, initBreakErr, "'токтот' outside of loop")

	postBreak := Eval(&ast.ForExpression{
		Post: &ast.BreakStatement{},
		Body: &ast.BlockStatement{},
	}, env)
	testNullObject(t, postBreak)

	// Unknown prefix operator constructed directly via AST
	prefixErr := Eval(&ast.PrefixExpression{
		Operator: "~",
		Right:    &ast.IntegerLiteral{Value: 1},
	}, env)
	testErrorObject(t, prefixErr, "unknown operator: ~БҮТҮН_САН")

	// Unsupported AST node
	unsupported := Eval(dummyNode{}, env)
	testErrorObject(t, unsupported, "unsupported AST node: evaluator.dummyNode")
}
