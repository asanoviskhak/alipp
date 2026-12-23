package evaluator

import (
	"fmt"
	"math"
	"sort"
	"unicode/utf8"

	"github.com/asanoviskhak/alipp/src/object"
)

func sortedHashPairs(h *object.Hash) []object.HashPair {
	if h == nil || len(h.Pairs) == 0 {
		return nil
	}
	pairs := make([]object.HashPair, 0, len(h.Pairs))
	for _, pair := range h.Pairs {
		pairs = append(pairs, pair)
	}
	sort.Slice(pairs, func(i, j int) bool {
		var ki, kj string
		var ti, tj string
		if pairs[i].Key != nil {
			ki = pairs[i].Key.Inspect()
			ti = string(pairs[i].Key.Type())
		}
		if pairs[j].Key != nil {
			kj = pairs[j].Key.Inspect()
			tj = string(pairs[j].Key.Type())
		}
		if ki != kj {
			return ki < kj
		}
		return ti < tj
	})
	return pairs
}

func clampIndex(i, length int64) int64 {
	if i < 0 {
		return 0
	}
	if i > length {
		return length
	}
	return i
}

func resolveSliceBounds(args []object.Object, length int64) (int64, int64, *object.Error) {
	startObj, errObj := expectIntArg("кес", "second", args[1])
	if errObj != nil {
		return 0, 0, errObj
	}
	endVal := length
	if len(args) == 3 {
		endObj, errObj := expectIntArg("кес", "third", args[2])
		if errObj != nil {
			return 0, 0, errObj
		}
		endVal = endObj.Value
	}
	return clampIndex(startObj.Value, length), clampIndex(endVal, length), nil
}

func builtinLen(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	switch arg := args[0].(type) {
	case *object.String:
		return &object.Integer{Value: int64(utf8.RuneCountInString(arg.Value))}
	case *object.Array:
		return &object.Integer{Value: int64(len(arg.Elements))}
	case *object.Hash:
		return &object.Integer{Value: int64(len(arg.Pairs))}
	default:
		return newError("argument to `узундук` not supported, got %s", args[0].Type())
	}
}

func builtinFirst(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	arr, errObj := expectArrayArg("биринчи", "", args[0])
	if errObj != nil {
		return errObj
	}
	if len(arr.Elements) > 0 {
		return arr.Elements[0]
	}
	return NULL
}

func builtinLast(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	arr, errObj := expectArrayArg("акыркы", "", args[0])
	if errObj != nil {
		return errObj
	}
	if len(arr.Elements) > 0 {
		return arr.Elements[len(arr.Elements)-1]
	}
	return NULL
}

func builtinRest(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	arr, errObj := expectArrayArg("калган", "", args[0])
	if errObj != nil {
		return errObj
	}
	length := len(arr.Elements)
	if length > 0 {
		newElements := make([]object.Object, length-1)
		copy(newElements, arr.Elements[1:])
		return &object.Array{Elements: newElements}
	}
	return NULL
}

func builtinPush(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	arr, errObj := expectArrayArg("кош", "", args[0])
	if errObj != nil {
		return errObj
	}
	length := len(arr.Elements)
	newElements := make([]object.Object, length+1)
	copy(newElements, arr.Elements)
	newElements[length] = args[1]
	return &object.Array{Elements: newElements}
}

func builtinSlice(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgRange(args, 2, 3); errObj != nil {
		return errObj
	}
	switch target := args[0].(type) {
	case *object.Array:
		start, end, errObj := resolveSliceBounds(args, int64(len(target.Elements)))
		if errObj != nil {
			return errObj
		}
		if start >= end {
			return &object.Array{Elements: []object.Object{}}
		}
		sliced := make([]object.Object, end-start)
		copy(sliced, target.Elements[start:end])
		return &object.Array{Elements: sliced}
	case *object.String:
		runes := []rune(target.Value)
		start, end, errObj := resolveSliceBounds(args, int64(len(runes)))
		if errObj != nil {
			return errObj
		}
		if start >= end {
			return &object.String{Value: ""}
		}
		return &object.String{Value: string(runes[start:end])}
	default:
		return newError("first argument to `кес` must be %s or %s, got %s", object.ARRAY_OBJ, object.STRING_OBJ, args[0].Type())
	}
}

func builtinKeys(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	h, errObj := expectHashArg("ачкычтар", "", args[0])
	if errObj != nil {
		return errObj
	}
	pairs := sortedHashPairs(h)
	keys := make([]object.Object, len(pairs))
	for i, pair := range pairs {
		keys[i] = pair.Key
	}
	return &object.Array{Elements: keys}
}

func builtinValues(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	h, errObj := expectHashArg("маанилер", "", args[0])
	if errObj != nil {
		return errObj
	}
	pairs := sortedHashPairs(h)
	values := make([]object.Object, len(pairs))
	for i, pair := range pairs {
		values[i] = pair.Value
	}
	return &object.Array{Elements: values}
}

func builtinRange(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgRange(args, 1, 3); errObj != nil {
		return errObj
	}
	intArgs := make([]int64, len(args))
	for i, arg := range args {
		intObj, errObj := expectIntArg("диапазон", fmt.Sprintf("argument %d", i+1), arg)
		if errObj != nil {
			return errObj
		}
		intArgs[i] = intObj.Value
	}
	var start, stop, step int64
	switch len(intArgs) {
	case 1:
		start, stop, step = 0, intArgs[0], 1
	case 2:
		start, stop, step = intArgs[0], intArgs[1], 1
	case 3:
		start, stop, step = intArgs[0], intArgs[1], intArgs[2]
	}
	if step == 0 {
		return newError("step argument to `диапазон` must not be zero")
	}
	elements := make([]object.Object, 0)
	if step > 0 {
		for i := start; i < stop; {
			elements = append(elements, &object.Integer{Value: i})
			if i > math.MaxInt64-step {
				break
			}
			i += step
		}
	} else {
		for i := start; i > stop; {
			elements = append(elements, &object.Integer{Value: i})
			if i < math.MinInt64-step {
				break
			}
			i += step
		}
	}
	return &object.Array{Elements: elements}
}
