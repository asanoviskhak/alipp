package object

import (
	"bytes"
	"math"
	"os"
	"testing"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/token"
)

func TestStringHashKey(t *testing.T) {
	salam1 := &String{Value: "Салам"}
	salam2 := &String{Value: "Салам"}
	bishkek1 := &String{Value: "Бишкек"}
	bishkek2 := &String{Value: "Бишкек"}
	empty1 := &String{Value: ""}
	empty2 := &String{Value: ""}

	if salam1.HashKey() != salam2.HashKey() {
		t.Errorf("strings with same Kyrgyz content have different hash keys")
	}
	if bishkek1.HashKey() != bishkek2.HashKey() {
		t.Errorf("strings with same Kyrgyz content have different hash keys")
	}
	if empty1.HashKey() != empty2.HashKey() {
		t.Errorf("empty strings have different hash keys")
	}
	if salam1.HashKey() == bishkek1.HashKey() {
		t.Errorf("strings with different content have same hash keys")
	}
	if salam1.HashKey() == empty1.HashKey() {
		t.Errorf("non-empty and empty string have same hash keys")
	}
	if salam1.HashKey().Type != STRING_OBJ {
		t.Errorf("expected hash key type %q, got %q", STRING_OBJ, salam1.HashKey().Type)
	}
}

func TestIntegerHashKey(t *testing.T) {
	one1 := &Integer{Value: 1}
	one2 := &Integer{Value: 1}
	two1 := &Integer{Value: 2}
	two2 := &Integer{Value: 2}
	neg1 := &Integer{Value: -42}
	neg2 := &Integer{Value: -42}

	if one1.HashKey() != one2.HashKey() {
		t.Errorf("integers with same value have different hash keys")
	}
	if two1.HashKey() != two2.HashKey() {
		t.Errorf("integers with same value have different hash keys")
	}
	if neg1.HashKey() != neg2.HashKey() {
		t.Errorf("negative integers with same value have different hash keys")
	}
	if one1.HashKey() == two1.HashKey() {
		t.Errorf("integers with different values have same hash keys")
	}
	if one1.HashKey() == neg1.HashKey() {
		t.Errorf("positive and negative integers have same hash keys")
	}
	if one1.HashKey().Type != INTEGER_OBJ {
		t.Errorf("expected hash key type %q, got %q", INTEGER_OBJ, one1.HashKey().Type)
	}
}

func TestFloatHashKey(t *testing.T) {
	pi1 := &Float{Value: 3.14}
	pi2 := &Float{Value: 3.14}
	neg1 := &Float{Value: -2.5}
	neg2 := &Float{Value: -2.5}
	posZero := &Float{Value: 0.0}
	negZero := &Float{Value: math.Copysign(0, -1)}

	if pi1.HashKey() != pi2.HashKey() {
		t.Errorf("floats with same value have different hash keys")
	}
	if neg1.HashKey() != neg2.HashKey() {
		t.Errorf("negative floats with same value have different hash keys")
	}
	if pi1.HashKey() == neg1.HashKey() {
		t.Errorf("floats with different values have same hash keys")
	}
	if posZero.HashKey() != negZero.HashKey() {
		t.Errorf("+0.0 and -0.0 must have equal hash keys: got %+v vs %+v", posZero.HashKey(), negZero.HashKey())
	}
	if got := negZero.Inspect(); got != "0" {
		t.Errorf("(-0.0).Inspect() = %q, want %q", got, "0")
	}
	if pi1.HashKey().Type != FLOAT_OBJ {
		t.Errorf("expected hash key type %q, got %q", FLOAT_OBJ, pi1.HashKey().Type)
	}

	// Type isolation vs Integer and Boolean.
	intZero := &Integer{Value: 0}
	boolFalse := &Boolean{Value: false}
	intOne := &Integer{Value: 1}
	floatOne := &Float{Value: 1.0}
	boolTrue := &Boolean{Value: true}

	if posZero.HashKey() == intZero.HashKey() {
		t.Errorf("Float(0.0) and Integer(0) must have distinct HashKeys")
	}
	if posZero.HashKey() == boolFalse.HashKey() {
		t.Errorf("Float(0.0) and Boolean(false) must have distinct HashKeys")
	}
	if floatOne.HashKey() == intOne.HashKey() {
		t.Errorf("Float(1.0) and Integer(1) must have distinct HashKeys")
	}
	if floatOne.HashKey() == boolTrue.HashKey() {
		t.Errorf("Float(1.0) and Boolean(true) must have distinct HashKeys")
	}
}

func TestBooleanHashKey(t *testing.T) {
	true1 := &Boolean{Value: true}
	true2 := &Boolean{Value: true}
	false1 := &Boolean{Value: false}
	false2 := &Boolean{Value: false}

	if true1.HashKey() != true2.HashKey() {
		t.Errorf("trues do not have same hash key")
	}
	if false1.HashKey() != false2.HashKey() {
		t.Errorf("falses do not have same hash key")
	}
	if true1.HashKey() == false1.HashKey() {
		t.Errorf("true has same hash key as false")
	}
	if true1.HashKey().Type != BOOLEAN_OBJ {
		t.Errorf("expected hash key type %q, got %q", BOOLEAN_OBJ, true1.HashKey().Type)
	}
	if true1.HashKey().Value != 1 {
		t.Errorf("expected true hash key value 1, got %d", true1.HashKey().Value)
	}
	if false1.HashKey().Value != 0 {
		t.Errorf("expected false hash key value 0, got %d", false1.HashKey().Value)
	}
}

func TestHashKeyTypeIsolation(t *testing.T) {
	intOne := &Integer{Value: 1}
	boolTrue := &Boolean{Value: true}
	intZero := &Integer{Value: 0}
	boolFalse := &Boolean{Value: false}

	if intOne.HashKey() == boolTrue.HashKey() {
		t.Errorf("Integer(1) and Boolean(true) must have distinct HashKeys")
	}
	if intZero.HashKey() == boolFalse.HashKey() {
		t.Errorf("Integer(0) and Boolean(false) must have distinct HashKeys")
	}
}

func TestHashInspectDeterministic(t *testing.T) {
	k1 := &String{Value: "шаар"}
	v1 := &String{Value: "Бишкек"}
	k2 := &String{Value: "аты"}
	v2 := &String{Value: "Алипп"}
	k3 := &Integer{Value: 1}
	v3 := &Boolean{Value: true}

	h := &Hash{
		Pairs: map[HashKey]HashPair{
			k1.HashKey(): {Key: k1, Value: v1},
			k2.HashKey(): {Key: k2, Value: v2},
			k3.HashKey(): {Key: k3, Value: v3},
		},
	}

	expected := "{1: туура, аты: Алипп, шаар: Бишкек}"
	for i := 0; i < 50; i++ {
		if got := h.Inspect(); got != expected {
			t.Fatalf("iteration %d: expected %q, got %q", i, expected, got)
		}
	}
}

func TestObjectInspect(t *testing.T) {
	body := &ast.BlockStatement{
		Token: token.Token{Type: token.LBRACE, Literal: "{"},
		Statements: []ast.Statement{
			&ast.ReturnStatement{
				Token: token.Token{Type: token.RETURN, Literal: "кайтар"},
				ReturnValue: &ast.InfixExpression{
					Token:    token.Token{Type: token.PLUS, Literal: "+"},
					Left:     &ast.Identifier{Token: token.Token{Type: token.IDENT, Literal: "а"}, Value: "а"},
					Operator: "+",
					Right:    &ast.Identifier{Token: token.Token{Type: token.IDENT, Literal: "б"}, Value: "б"},
				},
			},
		},
	}
	params := []*ast.Identifier{
		{Token: token.Token{Type: token.IDENT, Literal: "а"}, Value: "а"},
		{Token: token.Token{Type: token.IDENT, Literal: "б"}, Value: "б"},
	}

	k := &String{Value: "тил"}
	v := &String{Value: "кыргызча"}

	tests := []struct {
		name         string
		obj          Object
		expectedType ObjectType
		expectedStr  string
	}{
		{
			name:         "Integer positive",
			obj:          &Integer{Value: 42},
			expectedType: INTEGER_OBJ,
			expectedStr:  "42",
		},
		{
			name:         "Integer negative",
			obj:          &Integer{Value: -7},
			expectedType: INTEGER_OBJ,
			expectedStr:  "-7",
		},
		{
			name:         "Float positive",
			obj:          &Float{Value: 3.14},
			expectedType: FLOAT_OBJ,
			expectedStr:  "3.14",
		},
		{
			name:         "Float negative",
			obj:          &Float{Value: -2.5},
			expectedType: FLOAT_OBJ,
			expectedStr:  "-2.5",
		},
		{
			name:         "Float whole number",
			obj:          &Float{Value: 2.0},
			expectedType: FLOAT_OBJ,
			expectedStr:  "2",
		},
		{
			name:         "Float negative zero",
			obj:          &Float{Value: math.Copysign(0, -1)},
			expectedType: FLOAT_OBJ,
			expectedStr:  "0",
		},
		{
			name:         "Float small decimal",
			obj:          &Float{Value: 0.00001},
			expectedType: FLOAT_OBJ,
			expectedStr:  "0.00001",
		},
		{
			name:         "Float large whole number",
			obj:          &Float{Value: 1000000.0},
			expectedType: FLOAT_OBJ,
			expectedStr:  "1000000",
		},
		{
			name:         "Boolean true",
			obj:          &Boolean{Value: true},
			expectedType: BOOLEAN_OBJ,
			expectedStr:  "туура",
		},
		{
			name:         "Boolean false",
			obj:          &Boolean{Value: false},
			expectedType: BOOLEAN_OBJ,
			expectedStr:  "ката",
		},
		{
			name:         "String",
			obj:          &String{Value: "Салам, дүйнө!"},
			expectedType: STRING_OBJ,
			expectedStr:  "Салам, дүйнө!",
		},
		{
			name:         "Null",
			obj:          &Null{},
			expectedType: NULL_OBJ,
			expectedStr:  "бош",
		},
		{
			name:         "ReturnValue non-nil",
			obj:          &ReturnValue{Value: &Integer{Value: 10}},
			expectedType: RETURN_VALUE_OBJ,
			expectedStr:  "10",
		},
		{
			name:         "ReturnValue nil",
			obj:          &ReturnValue{Value: nil},
			expectedType: RETURN_VALUE_OBJ,
			expectedStr:  "",
		},
		{
			name:         "BreakSignal",
			obj:          &BreakSignal{},
			expectedType: BREAK_OBJ,
			expectedStr:  "токтот",
		},
		{
			name:         "ContinueSignal",
			obj:          &ContinueSignal{},
			expectedType: CONTINUE_OBJ,
			expectedStr:  "улант",
		},
		{
			name:         "Error",
			obj:          &Error{Message: "нөлгө бөлүү мүмкүн эмес"},
			expectedType: ERROR_OBJ,
			expectedStr:  "КАТАЛЫК: нөлгө бөлүү мүмкүн эмес",
		},
		{
			name: "Anonymous Function",
			obj: &Function{
				Parameters: params,
				Body:       body,
				Env:        NewEnvironment(),
			},
			expectedType: FUNCTION_OBJ,
			expectedStr:  "функция(а, б) {\nкайтар (а + б);\n}",
		},
		{
			name: "Named Function",
			obj: &Function{
				Name:       "кош",
				Parameters: params,
				Body:       body,
				Env:        NewEnvironment(),
			},
			expectedType: FUNCTION_OBJ,
			expectedStr:  "функция кош(а, б) {\nкайтар (а + б);\n}",
		},
		{
			name: "Function with nil Body and nil Parameter element",
			obj: &Function{
				Name:       "бош_функция",
				Parameters: []*ast.Identifier{nil, {Value: "x"}},
				Body:       nil,
			},
			expectedType: FUNCTION_OBJ,
			expectedStr:  "функция бош_функция(x) {\n\n}",
		},
		{
			name:         "Builtin",
			obj:          &Builtin{Fn: func(env *Environment, args ...Object) Object { return &Null{} }},
			expectedType: BUILTIN_OBJ,
			expectedStr:  "орнотулган функция",
		},
		{
			name:         "Array",
			obj:          &Array{Elements: []Object{&Integer{Value: 1}, &String{Value: "эки"}, &Boolean{Value: true}}},
			expectedType: ARRAY_OBJ,
			expectedStr:  "[1, эки, туура]",
		},
		{
			name:         "Empty Array",
			obj:          &Array{Elements: []Object{}},
			expectedType: ARRAY_OBJ,
			expectedStr:  "[]",
		},
		{
			name: "Hash",
			obj: &Hash{
				Pairs: map[HashKey]HashPair{
					k.HashKey(): {Key: k, Value: v},
				},
			},
			expectedType: HASH_OBJ,
			expectedStr:  "{тил: кыргызча}",
		},
		{
			name:         "Empty Hash",
			obj:          &Hash{Pairs: map[HashKey]HashPair{}},
			expectedType: HASH_OBJ,
			expectedStr:  "{}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotType := tt.obj.Type(); gotType != tt.expectedType {
				t.Errorf("Type() = %q, want %q", gotType, tt.expectedType)
			}
			if gotStr := tt.obj.Inspect(); gotStr != tt.expectedStr {
				t.Errorf("Inspect() = %q, want %q", gotStr, tt.expectedStr)
			}
		})
	}
}

func TestEnvironmentScopingAndUpdate(t *testing.T) {
	root := NewEnvironment()
	val := &Integer{Value: 10}
	if ret := root.Set("сан", val); ret != val {
		t.Fatalf("Set() returned unexpected object: %v", ret)
	}

	got, ok := root.Get("сан")
	if !ok || got != val {
		t.Fatalf("Get(\"сан\") = (%v, %v), want (%v, true)", got, ok, val)
	}

	if _, ok := root.Get("жок"); ok {
		t.Fatalf("Get(\"жок\") unexpectedly succeeded")
	}

	child := NewEnclosedEnvironment(root)
	grandchild := NewEnclosedEnvironment(child)

	// Inherit from outer scope.
	got, ok = grandchild.Get("сан")
	if !ok || got != val {
		t.Fatalf("grandchild.Get(\"сан\") = (%v, %v), want (%v, true)", got, ok, val)
	}

	// Update existing outer variable from grandchild.
	updatedVal := &Integer{Value: 20}
	if !grandchild.Update("сан", updatedVal) {
		t.Fatalf("grandchild.Update(\"сан\") = false, want true")
	}
	got, ok = root.Get("сан")
	if !ok || got != updatedVal {
		t.Fatalf("root.Get(\"сан\") after grandchild.Update = (%v, %v), want (%v, true)", got, ok, updatedVal)
	}

	// Shadowing in child does not overwrite root.
	shadowVal := &Integer{Value: 99}
	child.Set("сан", shadowVal)
	if got, _ := child.Get("сан"); got != shadowVal {
		t.Fatalf("child.Get(\"сан\") = %v, want %v", got, shadowVal)
	}
	if got, _ := root.Get("сан"); got != updatedVal {
		t.Fatalf("root.Get(\"сан\") was mutated by child.Set: got %v, want %v", got, updatedVal)
	}

	// Update from grandchild updates nearest enclosing binding (child), not root.
	childUpdated := &Integer{Value: 100}
	if !grandchild.Update("сан", childUpdated) {
		t.Fatalf("grandchild.Update(\"сан\") on shadowed binding = false, want true")
	}
	if got, _ := child.Get("сан"); got != childUpdated {
		t.Fatalf("child.Get(\"сан\") = %v, want %v", got, childUpdated)
	}
	if got, _ := root.Get("сан"); got != updatedVal {
		t.Fatalf("root.Get(\"сан\") was mutated when child shadowed it: got %v, want %v", got, updatedVal)
	}

	// Update on nonexistent variable returns false and does not define it.
	if grandchild.Update("аныкталбаган", &Integer{Value: 1}) {
		t.Fatalf("Update on nonexistent variable returned true, want false")
	}
	if _, ok := grandchild.Get("аныкталбаган"); ok {
		t.Fatalf("failed Update unexpectedly created a binding")
	}
}

func TestEnvironmentOutputInheritance(t *testing.T) {
	root := NewEnvironment()
	if root.Output() != os.Stdout {
		t.Fatalf("default root Output() != os.Stdout")
	}

	child := NewEnclosedEnvironment(root)
	grandchild := NewEnclosedEnvironment(child)

	// Enclosed environments dynamically delegate to outer output.
	if grandchild.Output() != os.Stdout {
		t.Fatalf("grandchild Output() != os.Stdout before SetOutput")
	}

	var rootBuf bytes.Buffer
	root.SetOutput(&rootBuf)
	if root.Output() != &rootBuf {
		t.Fatalf("root Output() did not reflect SetOutput")
	}
	if child.Output() != &rootBuf {
		t.Fatalf("child Output() did not dynamically inherit root SetOutput")
	}
	if grandchild.Output() != &rootBuf {
		t.Fatalf("grandchild Output() did not dynamically inherit root SetOutput")
	}

	// Local override on child affects grandchild, not root.
	var childBuf bytes.Buffer
	child.SetOutput(&childBuf)
	if child.Output() != &childBuf {
		t.Fatalf("child Output() did not reflect local SetOutput")
	}
	if grandchild.Output() != &childBuf {
		t.Fatalf("grandchild Output() did not inherit child's override")
	}
	if root.Output() != &rootBuf {
		t.Fatalf("root Output() was affected by child SetOutput")
	}

	// Clearing child's output restores inheritance from root.
	child.SetOutput(nil)
	if grandchild.Output() != &rootBuf {
		t.Fatalf("grandchild Output() did not fall back to root after clearing child output")
	}

	// Enclosed environment with nil outer falls back to os.Stdout.
	orphan := NewEnclosedEnvironment(nil)
	if orphan.Output() != os.Stdout {
		t.Fatalf("orphan Output() != os.Stdout")
	}
}
