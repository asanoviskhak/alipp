package evaluator

import (
	"math"

	"github.com/asanoviskhak/alipp/src/object"
)

func evalMinMax(
	name string,
	args []object.Object,
	pickInt func(int64, int64) int64,
	pickFloat func(float64, float64) float64,
) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	if ai, okA := args[0].(*object.Integer); okA {
		if bi, okB := args[1].(*object.Integer); okB {
			return &object.Integer{Value: pickInt(ai.Value, bi.Value)}
		}
	}
	af, errObj := expectNumericArg(name, "first", args[0])
	if errObj != nil {
		return errObj
	}
	bf, errObj := expectNumericArg(name, "second", args[1])
	if errObj != nil {
		return errObj
	}
	return &object.Float{Value: pickFloat(af, bf)}
}

func builtinAbs(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	switch arg := args[0].(type) {
	case *object.Integer:
		if arg.Value == math.MinInt64 {
			return newError("integer overflow in `модуль`: %d", arg.Value)
		}
		if arg.Value < 0 {
			return &object.Integer{Value: -arg.Value}
		}
		return &object.Integer{Value: arg.Value}
	case *object.Float:
		return &object.Float{Value: math.Abs(arg.Value)}
	default:
		return argTypeError("модуль", "", "numeric", args[0].Type())
	}
}

func builtinMin(_ *object.Environment, args ...object.Object) object.Object {
	return evalMinMax(
		"минимум",
		args,
		func(a, b int64) int64 {
			if a < b {
				return a
			}
			return b
		},
		math.Min,
	)
}

func builtinMax(_ *object.Environment, args ...object.Object) object.Object {
	return evalMinMax(
		"максимум",
		args,
		func(a, b int64) int64 {
			if a > b {
				return a
			}
			return b
		},
		math.Max,
	)
}

func builtinPow(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	af, errObj := expectNumericArg("даража", "first", args[0])
	if errObj != nil {
		return errObj
	}
	bf, errObj := expectNumericArg("даража", "second", args[1])
	if errObj != nil {
		return errObj
	}
	return &object.Float{Value: math.Pow(af, bf)}
}

func builtinSqrt(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	v, errObj := expectNumericArg("тамыр", "", args[0])
	if errObj != nil {
		return errObj
	}
	if v < 0 {
		return newError("argument to `тамыр` must be non-negative, got %g", v)
	}
	return &object.Float{Value: math.Sqrt(v)}
}

func builtinRound(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	switch arg := args[0].(type) {
	case *object.Integer:
		return arg
	case *object.Float:
		v := arg.Value
		if !floatFitsInt64(v) {
			return newError("cannot round %g to %s", v, object.INTEGER_OBJ)
		}
		return &object.Integer{Value: int64(math.Round(v))}
	default:
		return argTypeError("тегеректе", "", "numeric", args[0].Type())
	}
}
