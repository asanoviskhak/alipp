package evaluator

import (
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/asanoviskhak/alipp/src/object"
)

const floatMaxInt64Bound = 9223372036854775808.0

var strictFloatRe = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$`)

// builtins maps built-in Alipp function names to their runtime implementations.
var builtins = map[string]*object.Builtin{
	// I/O and type conversions
	"көрсөтүү": {Fn: builtinPrint},
	"түрү":     {Fn: builtinType},
	"сап":      {Fn: builtinString},
	"сан":      {Fn: builtinInt},
	"бөлчөк":   {Fn: builtinFloat},
	"логика":   {Fn: builtinBool},

	// String operations
	"бөл":      {Fn: builtinSplit},
	"бириктир": {Fn: builtinJoin},
	"камтыйт":  {Fn: builtinContains},
	"алмаштыр": {Fn: builtinReplace},
	"чоң":      {Fn: builtinUpper},
	"кичине":   {Fn: builtinLower},
	"тазала":   {Fn: builtinTrim},

	// Collection operations
	"узундук":  {Fn: builtinLen},
	"биринчи":  {Fn: builtinFirst},
	"акыркы":   {Fn: builtinLast},
	"калган":   {Fn: builtinRest},
	"кош":      {Fn: builtinPush},
	"кес":      {Fn: builtinSlice},
	"ачкычтар": {Fn: builtinKeys},
	"маанилер": {Fn: builtinValues},
	"диапазон": {Fn: builtinRange},

	// Math operations
	"модуль":    {Fn: builtinAbs},
	"минимум":   {Fn: builtinMin},
	"максимум":  {Fn: builtinMax},
	"даража":    {Fn: builtinPow},
	"тамыр":     {Fn: builtinSqrt},
	"тегеректе": {Fn: builtinRound},
}

func expectArgCount(args []object.Object, want int) *object.Error {
	if len(args) != want {
		return newError("wrong number of arguments. got=%d, want=%d", len(args), want)
	}
	return nil
}

func expectArgRange(args []object.Object, min, max int) *object.Error {
	if len(args) >= min && len(args) <= max {
		return nil
	}
	if max == min+1 {
		return newError("wrong number of arguments. got=%d, want=%d or %d", len(args), min, max)
	}
	return newError("wrong number of arguments. got=%d, want=%d..%d", len(args), min, max)
}

func argTypeError(fnName, pos, expected string, got object.ObjectType) *object.Error {
	if pos == "" {
		return newError("argument to `%s` must be %s, got %s", fnName, expected, got)
	}
	if strings.HasPrefix(pos, "argument ") {
		return newError("%s to `%s` must be %s, got %s", pos, fnName, expected, got)
	}
	return newError("%s argument to `%s` must be %s, got %s", pos, fnName, expected, got)
}

func expectStringArg(fnName, pos string, arg object.Object) (*object.String, *object.Error) {
	s, ok := arg.(*object.String)
	if !ok {
		return nil, argTypeError(fnName, pos, string(object.STRING_OBJ), arg.Type())
	}
	return s, nil
}

func expectIntArg(fnName, pos string, arg object.Object) (*object.Integer, *object.Error) {
	n, ok := arg.(*object.Integer)
	if !ok {
		return nil, argTypeError(fnName, pos, string(object.INTEGER_OBJ), arg.Type())
	}
	return n, nil
}

func expectArrayArg(fnName, pos string, arg object.Object) (*object.Array, *object.Error) {
	arr, ok := arg.(*object.Array)
	if !ok {
		return nil, argTypeError(fnName, pos, string(object.ARRAY_OBJ), arg.Type())
	}
	return arr, nil
}

func expectHashArg(fnName, pos string, arg object.Object) (*object.Hash, *object.Error) {
	h, ok := arg.(*object.Hash)
	if !ok {
		return nil, argTypeError(fnName, pos, string(object.HASH_OBJ), arg.Type())
	}
	return h, nil
}

func expectNumericArg(fnName, pos string, arg object.Object) (float64, *object.Error) {
	v, ok := toFloat(arg)
	if !ok {
		return 0, argTypeError(fnName, pos, "numeric", arg.Type())
	}
	return v, nil
}

func toFloat(obj object.Object) (float64, bool) {
	switch v := obj.(type) {
	case *object.Integer:
		return float64(v.Value), true
	case *object.Float:
		return v.Value, true
	default:
		return 0, false
	}
}

func floatFitsInt64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v < floatMaxInt64Bound && v >= -floatMaxInt64Bound
}

func valuesEqual(a, b object.Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	switch av := a.(type) {
	case *object.Null:
		_, ok := b.(*object.Null)
		return ok
	case *object.Boolean:
		bv, ok := b.(*object.Boolean)
		return ok && av.Value == bv.Value
	case *object.String:
		bv, ok := b.(*object.String)
		return ok && av.Value == bv.Value
	case *object.Integer:
		switch bv := b.(type) {
		case *object.Integer:
			return av.Value == bv.Value
		case *object.Float:
			return float64(av.Value) == bv.Value
		default:
			return false
		}
	case *object.Float:
		switch bv := b.(type) {
		case *object.Float:
			return av.Value == bv.Value
		case *object.Integer:
			return av.Value == float64(bv.Value)
		default:
			return false
		}
	default:
		return a == b
	}
}

func builtinPrint(env *object.Environment, args ...object.Object) object.Object {
	var out io.Writer = os.Stdout
	if env != nil {
		out = env.Output()
	}
	parts := make([]string, len(args))
	for i, arg := range args {
		if arg == nil {
			parts[i] = NULL.Inspect()
		} else {
			parts[i] = arg.Inspect()
		}
	}
	_, _ = io.WriteString(out, strings.Join(parts, " ")+"\n")
	return NULL
}

func builtinType(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	return &object.String{Value: string(args[0].Type())}
}

func builtinString(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	return &object.String{Value: args[0].Inspect()}
}

func builtinInt(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	switch arg := args[0].(type) {
	case *object.Integer:
		return arg
	case *object.Float:
		v := arg.Value
		if !floatFitsInt64(v) {
			return newError("cannot convert %g to %s", v, object.INTEGER_OBJ)
		}
		return &object.Integer{Value: int64(math.Trunc(v))}
	case *object.Boolean:
		if arg.Value {
			return &object.Integer{Value: 1}
		}
		return &object.Integer{Value: 0}
	case *object.String:
		n, err := strconv.ParseInt(strings.TrimSpace(arg.Value), 10, 64)
		if err != nil {
			return newError("cannot convert %q to %s", arg.Value, object.INTEGER_OBJ)
		}
		return &object.Integer{Value: n}
	default:
		return newError("argument to `сан` not supported, got %s", args[0].Type())
	}
}

func builtinFloat(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	switch arg := args[0].(type) {
	case *object.Float:
		return arg
	case *object.Integer:
		return &object.Float{Value: float64(arg.Value)}
	case *object.Boolean:
		if arg.Value {
			return &object.Float{Value: 1.0}
		}
		return &object.Float{Value: 0.0}
	case *object.String:
		s := strings.TrimSpace(arg.Value)
		if !strictFloatRe.MatchString(s) {
			return newError("cannot convert %q to %s", arg.Value, object.FLOAT_OBJ)
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return newError("cannot convert %q to %s", arg.Value, object.FLOAT_OBJ)
		}
		if f == 0 {
			f = 0
		}
		return &object.Float{Value: f}
	default:
		return newError("argument to `бөлчөк` not supported, got %s", args[0].Type())
	}
}

func builtinBool(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	return nativeBoolToBooleanObject(isTruthy(args[0]))
}
