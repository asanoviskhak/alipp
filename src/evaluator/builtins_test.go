package evaluator

import (
	"math"
	"testing"

	"github.com/asanoviskhak/alipp/src/object"
)

func testArrayStringElements(t *testing.T, obj object.Object, expected []string) {
	t.Helper()
	arr, ok := obj.(*object.Array)
	if !ok {
		t.Fatalf("object is not *object.Array. got=%T (%+v)", obj, obj)
	}
	if len(arr.Elements) != len(expected) {
		t.Fatalf("array length mismatch. got=%d (%v), want=%d (%v)", len(arr.Elements), arr.Inspect(), len(expected), expected)
	}
	for i, want := range expected {
		testStringObject(t, arr.Elements[i], want)
	}
}

func testArrayIntElements(t *testing.T, obj object.Object, expected []int64) {
	t.Helper()
	arr, ok := obj.(*object.Array)
	if !ok {
		t.Fatalf("object is not *object.Array. got=%T (%+v)", obj, obj)
	}
	if len(arr.Elements) != len(expected) {
		t.Fatalf("array length mismatch. got=%d (%v), want=%d (%v)", len(arr.Elements), arr.Inspect(), len(expected), expected)
	}
	for i, want := range expected {
		testIntegerObject(t, arr.Elements[i], want)
	}
}

func TestBuiltinConversions(t *testing.T) {
	t.Run("сан", func(t *testing.T) {
		intTests := []struct {
			input    string
			expected int64
		}{
			{`сан(42)`, 42},
			{`сан(-7)`, -7},
			{`сан(3.9)`, 3},
			{`сан(-3.9)`, -3},
			{`сан(0.0)`, 0},
			{`сан(-0.0)`, 0},
			{`сан(туура)`, 1},
			{`сан(ката)`, 0},
			{`сан("42")`, 42},
			{`сан("  -123 \t\n")`, -123},
			{`сан("+99")`, 99},
		}
		for _, tt := range intTests {
			testIntegerObject(t, testEval(t, tt.input), tt.expected)
		}

		// Boundary float values via direct builtin invocation
		fn := builtins["сан"].Fn
		testIntegerObject(t, fn(nil, &object.Float{Value: -floatMaxInt64Bound}), math.MinInt64)
		for _, bad := range []float64{
			math.NaN(),
			math.Inf(1),
			math.Inf(-1),
			floatMaxInt64Bound,
			math.Nextafter(-floatMaxInt64Bound, math.Inf(-1)),
		} {
			if res := fn(nil, &object.Float{Value: bad}); !isError(res) {
				t.Errorf("сан(%g) expected error, got %T (%v)", bad, res, res)
			}
		}

		errInputs := []string{
			`сан()`,
			`сан(1, 2)`,
			`сан("3.14")`,
			`сан("")`,
			`сан("өңү")`,
			`сан("99999999999999999999999")`,
			`сан(бош)`,
			`сан([1])`,
			`сан({})`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("бөлчөк", func(t *testing.T) {
		floatTests := []struct {
			input    string
			expected float64
		}{
			{`бөлчөк(3.14)`, 3.14},
			{`бөлчөк(42)`, 42.0},
			{`бөлчөк(-7)`, -7.0},
			{`бөлчөк(туура)`, 1.0},
			{`бөлчөк(ката)`, 0.0},
			{`бөлчөк("3.14")`, 3.14},
			{`бөлчөк("  -2.5 \n")`, -2.5},
			{`бөлчөк("+42")`, 42.0},
			{`бөлчөк(".5")`, 0.5},
			{`бөлчөк("5.")`, 5.0},
			{`бөлчөк("1.5e-2")`, 0.015},
			{`бөлчөк("2E+3")`, 2000.0},
		}
		for _, tt := range floatTests {
			testFloatObject(t, testEval(t, tt.input), tt.expected)
		}

		// "-0.0" normalizes to +0.0 (no negative signbit)
		negZeroRes := testEval(t, `бөлчөк("-0.0")`)
		fObj, ok := negZeroRes.(*object.Float)
		if !ok {
			t.Fatalf("expected *object.Float, got %T (%v)", negZeroRes, negZeroRes)
		}
		if fObj.Value != 0 || math.Signbit(fObj.Value) {
			t.Errorf("бөлчөк(\"-0.0\") expected +0.0 without signbit, got %g (signbit=%v)", fObj.Value, math.Signbit(fObj.Value))
		}

		errInputs := []string{
			`бөлчөк()`,
			`бөлчөк(1, 2)`,
			`бөлчөк("")`,
			`бөлчөк("   ")`,
			`бөлчөк("NaN")`,
			`бөлчөк("Inf")`,
			`бөлчөк("-Inf")`,
			`бөлчөк("+Infinity")`,
			`бөлчөк("1_000.5")`,
			`бөлчөк("0x1p2")`,
			`бөлчөк("1e309")`,
			`бөлчөк(".")`,
			`бөлчөк("өңү")`,
			`бөлчөк(бош)`,
			`бөлчөк([])`,
			`бөлчөк({})`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("логика", func(t *testing.T) {
		boolTests := []struct {
			input    string
			expected bool
		}{
			{`логика(туура)`, true},
			{`логика(ката)`, false},
			{`логика(бош)`, false},
			{`логика(0)`, true},
			{`логика(1)`, true},
			{`логика(0.0)`, true},
			{`логика("")`, true},
			{`логика("өңү")`, true},
			{`логика([])`, true},
			{`логика({})`, true},
		}
		for _, tt := range boolTests {
			testBooleanObject(t, testEval(t, tt.input), tt.expected)
		}

		testErrorObject(t, testEval(t, `логика()`), "wrong number of arguments. got=0, want=1")
		testErrorObject(t, testEval(t, `логика(1, 2)`), "wrong number of arguments. got=2, want=1")
	})
}

func TestBuiltinStrings(t *testing.T) {
	t.Run("бөл", func(t *testing.T) {
		testArrayStringElements(t, testEval(t, `бөл("алма,өрүк,алмурут", ",")`), []string{"алма", "өрүк", "алмурут"})
		testArrayStringElements(t, testEval(t, `бөл("өңү", "")`), []string{"ө", "ң", "ү"})
		testArrayStringElements(t, testEval(t, `бөл("", "")`), []string{})
		testArrayStringElements(t, testEval(t, `бөл("", ",")`), []string{""})
		testArrayStringElements(t, testEval(t, `бөл("Бишкек", "-")`), []string{"Бишкек"})
		testArrayStringElements(t, testEval(t, `бөл("а::б::в", "::")`), []string{"а", "б", "в"})

		errInputs := []string{
			`бөл("а")`,
			`бөл("а", ",", "x")`,
			`бөл(123, ",")`,
			`бөл("а,б", 1)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("бириктир", func(t *testing.T) {
		strTests := []struct {
			input    string
			expected string
		}{
			{`бириктир(["ө", "ң", "ү"], "")`, "өңү"},
			{`бириктир(["ө", "ң", "ү"], "-")`, "ө-ң-ү"},
			{`бириктир([1, 2.5, туура, бош, "өңү"], ", ")`, "1, 2.5, туура, бош, өңү"},
			{`бириктир([], ",")`, ""},
		}
		for _, tt := range strTests {
			testStringObject(t, testEval(t, tt.input), tt.expected)
		}

		// Direct call with nil element inside Array
		res := builtins["бириктир"].Fn(nil, &object.Array{Elements: []object.Object{&object.String{Value: "а"}, nil, &object.Integer{Value: 2}}}, &object.String{Value: "|"})
		testStringObject(t, res, "а|бош|2")

		errInputs := []string{
			`бириктир([])`,
			`бириктир([], ",", "extra")`,
			`бириктир("өңү", ",")`,
			`бириктир(["а"], 1)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("камтыйт", func(t *testing.T) {
		boolTests := []struct {
			input    string
			expected bool
		}{
			{`камтыйт("Кыргызстан", "гыз")`, true},
			{`камтыйт("өңү", "ң")`, true},
			{`камтыйт("өңү", "")`, true},
			{`камтыйт("өңү", "а")`, false},
			{`камтыйт([1, 2, 3], 2)`, true},
			{`камтыйт([1, 2, 3], 4)`, false},
			{`камтыйт([1, 2, 3], 2.0)`, true},
			{`камтыйт([1.0, 2.5], 1)`, true},
			{`камтыйт([1.0, 2.5], 2)`, false},
			{`камтыйт([бош, ката, "өңү"], бош)`, true},
			{`камтыйт([бош, ката, "өңү"], ката)`, true},
			{`камтыйт([бош, ката, "өңү"], туура)`, false},
			{`камтыйт([бош, ката, "өңү"], "өңү")`, true},
			{`камтыйт([[1, 2]], [1, 2])`, false},
			{`сакта а = [1, 2]; камтыйт([а], а)`, true},
			{`камтыйт([], 1)`, false},
		}
		for _, tt := range boolTests {
			testBooleanObject(t, testEval(t, tt.input), tt.expected)
		}

		// NaN != NaN in array membership
		nan := &object.Float{Value: math.NaN()}
		testBooleanObject(t, builtins["камтыйт"].Fn(nil, &object.Array{Elements: []object.Object{nan}}, &object.Float{Value: math.NaN()}), false)
		// valuesEqual nil checks
		if !valuesEqual(nil, nil) || valuesEqual(nil, NULL) || valuesEqual(NULL, nil) {
			t.Errorf("valuesEqual nil handling unexpected")
		}

		errInputs := []string{
			`камтыйт("а")`,
			`камтыйт("а", "б", "в")`,
			`камтыйт("өңү", 1)`,
			`камтыйт(123, 1)`,
			`камтыйт({"а": 1}, "а")`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("алмаштыр", func(t *testing.T) {
		strTests := []struct {
			input    string
			expected string
		}{
			{`алмаштыр("салам дүйнө, салам", "салам", "кош")`, "кош дүйнө, кош"},
			{`алмаштыр("өңү өңү", "ң", "Ң")`, "өҢү өҢү"},
			{`алмаштыр("Бишкек", "Ош", "Нарын")`, "Бишкек"},
			{`алмаштыр("аб", "", "-")`, "-а-б-"},
		}
		for _, tt := range strTests {
			testStringObject(t, testEval(t, tt.input), tt.expected)
		}

		errInputs := []string{
			`алмаштыр("а", "б")`,
			`алмаштыр("а", "б", "в", "г")`,
			`алмаштыр(1, "б", "в")`,
			`алмаштыр("а", 1, "в")`,
			`алмаштыр("а", "б", 1)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("чоң_кичине_тазала", func(t *testing.T) {
		strTests := []struct {
			input    string
			expected string
		}{
			{`чоң("өңү кыргызстан")`, "ӨҢҮ КЫРГЫЗСТАН"},
			{`чоң("abc 123")`, "ABC 123"},
			{`чоң("")`, ""},
			{`кичине("ӨҢҮ КЫРГЫЗСТАН")`, "өңү кыргызстан"},
			{`кичине("ABC 123")`, "abc 123"},
			{`кичине("")`, ""},
			{`тазала("  \t\nөңү Бишкек \r\n ")`, "өңү Бишкек"},
			{`тазала("   ")`, ""},
			{`тазала("өңү")`, "өңү"},
		}
		for _, tt := range strTests {
			testStringObject(t, testEval(t, tt.input), tt.expected)
		}

		errInputs := []string{
			`чоң()`,
			`чоң("а", "б")`,
			`чоң(123)`,
			`кичине()`,
			`кичине("а", "б")`,
			`кичине(туура)`,
			`тазала()`,
			`тазала("а", "б")`,
			`тазала([])`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})
}

func TestBuiltinCollections(t *testing.T) {
	t.Run("кес", func(t *testing.T) {
		// Array slicing
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30, 40], 1, 3)`), []int64{20, 30})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30, 40], 2)`), []int64{30, 40})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], -5, 2)`), []int64{10, 20})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], 1, 99)`), []int64{20, 30})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], 3, 1)`), []int64{})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], 2, 2)`), []int64{})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], -5, -1)`), []int64{})
		testArrayIntElements(t, testEval(t, `кес([10, 20, 30], 10)`), []int64{})

		// Immutability of sliced array
		evaluated := testEval(t, `
			сакта баштапкы = [1, 2, 3, 4];
			сакта бөлүк = кес(баштапкы, 1, 3);
			бөлүк[0] = 999;
			баштапкы[1] * 1000 + бөлүк[0];
		`)
		testIntegerObject(t, evaluated, 2999)

		// UTF-8 String slicing (by runes)
		strTests := []struct {
			input    string
			expected string
		}{
			{`кес("Бишкек", 1, 4)`, "ишк"},
			{`кес("өңү", 1, 3)`, "ңү"},
			{`кес("өңү🚀!", 1, 4)`, "ңү🚀"},
			{`кес("өңү", 1)`, "ңү"},
			{`кес("өңү", -10, 2)`, "өң"},
			{`кес("өңү", 0, 100)`, "өңү"},
			{`кес("өңү", 2, 1)`, ""},
			{`кес("өңү", 5, 10)`, ""},
			{`кес("", 0, 1)`, ""},
		}
		for _, tt := range strTests {
			testStringObject(t, testEval(t, tt.input), tt.expected)
		}

		errInputs := []string{
			`кес([1, 2])`,
			`кес([1, 2], 0, 1, 2)`,
			`кес(123, 0, 1)`,
			`кес([1, 2], "0")`,
			`кес([1, 2], 0, 1.5)`,
			`кес("өңү", "0")`,
			`кес("өңү", 0, "1")`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("ачкычтар_маанилер", func(t *testing.T) {
		testArrayStringElements(t, testEval(t, `ачкычтар({})`), []string{})
		testArrayStringElements(t, testEval(t, `маанилер({})`), []string{})

		// Deterministic ascending order by Key.Inspect()
		testArrayStringElements(t, testEval(t, `ачкычтар({"үч": 3, "бир": 1, "эки": 2})`), []string{"бир", "эки", "үч"})
		testArrayIntElements(t, testEval(t, `маанилер({"үч": 3, "бир": 1, "эки": 2})`), []int64{1, 2, 3})

		// Tie-breaking by string(Key.Type()) when Key.Inspect() is identical ("1"):
		// "БӨЛЧӨК_САН" < "БҮТҮН_САН" < "САП" (in UTF-8 / Unicode code points: Ө=U+04E8, Ү=U+04AE -> wait, let's check alignment!)
		keysObj := testEval(t, `ачкычтар({"1": "сап", 1: "бүтүн", 1.0: "бөлчөк"})`)
		valsObj := testEval(t, `маанилер({"1": "сап", 1: "бүтүн", 1.0: "бөлчөк"})`)
		keysArr, ok := keysObj.(*object.Array)
		if !ok {
			t.Fatalf("expected *object.Array for keys, got %T", keysObj)
		}
		valsArr, ok := valsObj.(*object.Array)
		if !ok {
			t.Fatalf("expected *object.Array for values, got %T", valsObj)
		}
		if len(keysArr.Elements) != 3 || len(valsArr.Elements) != 3 {
			t.Fatalf("expected 3 keys and 3 values, got %d and %d", len(keysArr.Elements), len(valsArr.Elements))
		}
		// Verify keys are sorted by string(Type()) and values align with keys
		for i := 0; i < 2; i++ {
			if string(keysArr.Elements[i].Type()) >= string(keysArr.Elements[i+1].Type()) {
				t.Errorf("keys not tie-broken by Type(): %q >= %q", keysArr.Elements[i].Type(), keysArr.Elements[i+1].Type())
			}
		}
		for i := 0; i < 3; i++ {
			switch keysArr.Elements[i].Type() {
			case object.FLOAT_OBJ:
				testStringObject(t, valsArr.Elements[i], "бөлчөк")
			case object.INTEGER_OBJ:
				testStringObject(t, valsArr.Elements[i], "бүтүн")
			case object.STRING_OBJ:
				testStringObject(t, valsArr.Elements[i], "сап")
			default:
				t.Errorf("unexpected key type %s", keysArr.Elements[i].Type())
			}
		}

		// nil hash safety in helper
		if pairs := sortedHashPairs(nil); len(pairs) != 0 {
			t.Errorf("sortedHashPairs(nil) expected empty, got %d", len(pairs))
		}

		errInputs := []string{
			`ачкычтар()`,
			`ачкычтар({}, {})`,
			`ачкычтар([1, 2])`,
			`маанилер()`,
			`маанилер({}, {})`,
			`маанилер("өңү")`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("диапазон", func(t *testing.T) {
		testArrayIntElements(t, testEval(t, `диапазон(5)`), []int64{0, 1, 2, 3, 4})
		testArrayIntElements(t, testEval(t, `диапазон(0)`), []int64{})
		testArrayIntElements(t, testEval(t, `диапазон(-3)`), []int64{})
		testArrayIntElements(t, testEval(t, `диапазон(2, 6)`), []int64{2, 3, 4, 5})
		testArrayIntElements(t, testEval(t, `диапазон(6, 2)`), []int64{})
		testArrayIntElements(t, testEval(t, `диапазон(0, 10, 3)`), []int64{0, 3, 6, 9})
		testArrayIntElements(t, testEval(t, `диапазон(5, 0, -2)`), []int64{5, 3, 1})
		testArrayIntElements(t, testEval(t, `диапазон(0, 5, -1)`), []int64{})
		testArrayIntElements(t, testEval(t, `диапазон(5, 0, 1)`), []int64{})

		// int64 overflow guards (positive and negative steps, including MinInt64 step)
		fn := builtins["диапазон"].Fn
		testArrayIntElements(t, fn(nil, &object.Integer{Value: math.MaxInt64 - 2}, &object.Integer{Value: math.MaxInt64}, &object.Integer{Value: 5}), []int64{math.MaxInt64 - 2})
		testArrayIntElements(t, fn(nil, &object.Integer{Value: math.MinInt64 + 2}, &object.Integer{Value: math.MinInt64}, &object.Integer{Value: -5}), []int64{math.MinInt64 + 2})
		testArrayIntElements(t, fn(nil, &object.Integer{Value: 5}, &object.Integer{Value: math.MinInt64}, &object.Integer{Value: math.MinInt64}), []int64{5, math.MinInt64 + 5})

		errInputs := []string{
			`диапазон()`,
			`диапазон(1, 2, 3, 4)`,
			`диапазон(0, 5, 0)`,
			`диапазон(1.5)`,
			`диапазон(0, "5")`,
			`диапазон(0, 5, 1.0)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})
}

func TestBuiltinMath(t *testing.T) {
	t.Run("модуль", func(t *testing.T) {
		testIntegerObject(t, testEval(t, `модуль(-5)`), 5)
		testIntegerObject(t, testEval(t, `модуль(5)`), 5)
		testIntegerObject(t, testEval(t, `модуль(0)`), 0)
		testFloatObject(t, testEval(t, `модуль(-3.5)`), 3.5)
		testFloatObject(t, testEval(t, `модуль(3.5)`), 3.5)
		testFloatObject(t, testEval(t, `модуль(-0.0)`), 0.0)

		// math.MinInt64 overflow error
		if res := builtins["модуль"].Fn(nil, &object.Integer{Value: math.MinInt64}); !isError(res) {
			t.Errorf("модуль(MinInt64) expected error, got %T (%v)", res, res)
		}

		errInputs := []string{
			`модуль()`,
			`модуль(1, 2)`,
			`модуль("5")`,
			`модуль(туура)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("минимум_максимум", func(t *testing.T) {
		// Both Integer -> Integer
		testIntegerObject(t, testEval(t, `минимум(3, 7)`), 3)
		testIntegerObject(t, testEval(t, `минимум(7, -2)`), -2)
		testIntegerObject(t, testEval(t, `минимум(4, 4)`), 4)
		testIntegerObject(t, testEval(t, `максимум(3, 7)`), 7)
		testIntegerObject(t, testEval(t, `максимум(7, -2)`), 7)
		testIntegerObject(t, testEval(t, `максимум(-5, -1)`), -1)

		// Mixed or Float -> Float
		testFloatObject(t, testEval(t, `минимум(3, 2.5)`), 2.5)
		testFloatObject(t, testEval(t, `минимум(3.5, 2)`), 2.0)
		testFloatObject(t, testEval(t, `минимум(-1.5, -2.5)`), -2.5)
		testFloatObject(t, testEval(t, `максимум(3, 2.5)`), 3.0)
		testFloatObject(t, testEval(t, `максимум(3.5, 2)`), 3.5)
		testFloatObject(t, testEval(t, `максимум(-1.5, -2.5)`), -1.5)

		errInputs := []string{
			`минимум(1)`,
			`минимум(1, 2, 3)`,
			`минимум("1", 2)`,
			`минимум(1, "2")`,
			`максимум(1)`,
			`максимум(1, 2, 3)`,
			`максимум("1", 2)`,
			`максимум(1, бош)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("даража", func(t *testing.T) {
		testFloatObject(t, testEval(t, `даража(2, 10)`), 1024.0)
		testFloatObject(t, testEval(t, `даража(9, 0.5)`), 3.0)
		testFloatObject(t, testEval(t, `даража(2.5, 2)`), 6.25)
		testFloatObject(t, testEval(t, `даража(5, 0)`), 1.0)

		errInputs := []string{
			`даража(2)`,
			`даража(2, 3, 4)`,
			`даража("2", 3)`,
			`даража(2, "3")`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("тамыр", func(t *testing.T) {
		testFloatObject(t, testEval(t, `тамыр(9)`), 3.0)
		testFloatObject(t, testEval(t, `тамыр(2.25)`), 1.5)
		testFloatObject(t, testEval(t, `тамыр(0)`), 0.0)

		errInputs := []string{
			`тамыр()`,
			`тамыр(4, 9)`,
			`тамыр(-1)`,
			`тамыр(-0.01)`,
			`тамыр("9")`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})

	t.Run("тегеректе", func(t *testing.T) {
		intTests := []struct {
			input    string
			expected int64
		}{
			{`тегеректе(5)`, 5},
			{`тегеректе(-5)`, -5},
			{`тегеректе(2.4)`, 2},
			{`тегеректе(2.5)`, 3},
			{`тегеректе(2.6)`, 3},
			{`тегеректе(-2.4)`, -2},
			{`тегеректе(-2.5)`, -3},
			{`тегеректе(-0.0)`, 0},
		}
		for _, tt := range intTests {
			testIntegerObject(t, testEval(t, tt.input), tt.expected)
		}

		// Boundary floats via direct invocation
		fn := builtins["тегеректе"].Fn
		testIntegerObject(t, fn(nil, &object.Float{Value: -floatMaxInt64Bound}), math.MinInt64)
		for _, bad := range []float64{
			math.NaN(),
			math.Inf(1),
			math.Inf(-1),
			floatMaxInt64Bound,
			math.Nextafter(-floatMaxInt64Bound, math.Inf(-1)),
		} {
			if res := fn(nil, &object.Float{Value: bad}); !isError(res) {
				t.Errorf("тегеректе(%g) expected error, got %T (%v)", bad, res, res)
			}
		}

		errInputs := []string{
			`тегеректе()`,
			`тегеректе(1.2, 3.4)`,
			`тегеректе("2.5")`,
			`тегеректе(бош)`,
		}
		for _, input := range errInputs {
			if res := testEval(t, input); !isError(res) {
				t.Errorf("%s expected error, got %T (%v)", input, res, res)
			}
		}
	})
}
