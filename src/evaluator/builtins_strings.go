package evaluator

import (
	"strings"

	"github.com/asanoviskhak/alipp/src/object"
)

func builtinSplit(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	s, errObj := expectStringArg("бөл", "first", args[0])
	if errObj != nil {
		return errObj
	}
	sep, errObj := expectStringArg("бөл", "second", args[1])
	if errObj != nil {
		return errObj
	}
	parts := strings.Split(s.Value, sep.Value)
	elements := make([]object.Object, len(parts))
	for i, p := range parts {
		elements[i] = &object.String{Value: p}
	}
	return &object.Array{Elements: elements}
}

func builtinJoin(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	arr, errObj := expectArrayArg("бириктир", "first", args[0])
	if errObj != nil {
		return errObj
	}
	sep, errObj := expectStringArg("бириктир", "second", args[1])
	if errObj != nil {
		return errObj
	}
	parts := make([]string, len(arr.Elements))
	for i, el := range arr.Elements {
		if el == nil {
			parts[i] = NULL.Inspect()
		} else {
			parts[i] = el.Inspect()
		}
	}
	return &object.String{Value: strings.Join(parts, sep.Value)}
}

func builtinContains(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 2); errObj != nil {
		return errObj
	}
	switch container := args[0].(type) {
	case *object.String:
		needle, ok := args[1].(*object.String)
		if !ok {
			return newError("second argument to `камтыйт` for %s must be %s, got %s", object.STRING_OBJ, object.STRING_OBJ, args[1].Type())
		}
		return nativeBoolToBooleanObject(strings.Contains(container.Value, needle.Value))
	case *object.Array:
		for _, el := range container.Elements {
			if valuesEqual(el, args[1]) {
				return TRUE
			}
		}
		return FALSE
	default:
		return newError("first argument to `камтыйт` must be %s or %s, got %s", object.STRING_OBJ, object.ARRAY_OBJ, args[0].Type())
	}
}

func builtinReplace(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 3); errObj != nil {
		return errObj
	}
	s, errObj := expectStringArg("алмаштыр", "first", args[0])
	if errObj != nil {
		return errObj
	}
	oldStr, errObj := expectStringArg("алмаштыр", "second", args[1])
	if errObj != nil {
		return errObj
	}
	newStr, errObj := expectStringArg("алмаштыр", "third", args[2])
	if errObj != nil {
		return errObj
	}
	return &object.String{Value: strings.ReplaceAll(s.Value, oldStr.Value, newStr.Value)}
}

func builtinUpper(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	s, errObj := expectStringArg("чоң", "", args[0])
	if errObj != nil {
		return errObj
	}
	return &object.String{Value: strings.ToUpper(s.Value)}
}

func builtinLower(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	s, errObj := expectStringArg("кичине", "", args[0])
	if errObj != nil {
		return errObj
	}
	return &object.String{Value: strings.ToLower(s.Value)}
}

func builtinTrim(_ *object.Environment, args ...object.Object) object.Object {
	if errObj := expectArgCount(args, 1); errObj != nil {
		return errObj
	}
	s, errObj := expectStringArg("тазала", "", args[0])
	if errObj != nil {
		return errObj
	}
	return &object.String{Value: strings.TrimSpace(s.Value)}
}
