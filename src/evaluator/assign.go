package evaluator

import (
	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/object"
)

func evalAssignExpression(ae *ast.AssignExpression, env *object.Environment) object.Object {
	if ae == nil {
		return newError("invalid assignment target")
	}

	switch target := ae.Target.(type) {
	case *ast.Identifier:
		val := Eval(ae.Value, env)
		if isError(val) || isLoopSignal(val) {
			return val
		}
		if !env.Update(target.Value, val) {
			return newError("identifier not found: %s", target.Value)
		}
		return val

	case *ast.IndexExpression:
		leftObj := Eval(target.Left, env)
		if isError(leftObj) || isLoopSignal(leftObj) {
			return leftObj
		}
		idxObj := Eval(target.Index, env)
		if isError(idxObj) || isLoopSignal(idxObj) {
			return idxObj
		}
		val := Eval(ae.Value, env)
		if isError(val) || isLoopSignal(val) {
			return val
		}

		switch container := leftObj.(type) {
		case *object.Array:
			idx, errObj := validateArrayIndex(container, idxObj)
			if errObj != nil {
				return errObj
			}
			container.Elements[idx] = val
			return val

		case *object.Hash:
			hk, errObj := requireHashKey(idxObj)
			if errObj != nil {
				return errObj
			}
			setHashPair(container, hk, idxObj, val)
			return val

		default:
			return newError("index assignment not supported: %s", leftObj.Type())
		}

	default:
		return newError("invalid assignment target")
	}
}

func evalCompoundAssignExpression(cae *ast.CompoundAssignExpression, env *object.Environment) object.Object {
	if cae == nil {
		return newError("invalid assignment target")
	}

	binOp, ok := compoundBinaryOp(cae.Operator)
	if !ok {
		return newError("unknown operator: %s", cae.Operator)
	}

	switch target := cae.Target.(type) {
	case *ast.Identifier:
		cur, ok := env.Get(target.Value)
		if !ok {
			return newError("identifier not found: %s", target.Value)
		}
		rhs := Eval(cae.Value, env)
		if isError(rhs) || isLoopSignal(rhs) {
			return rhs
		}
		newVal := evalInfixExpression(binOp, cur, rhs)
		if isError(newVal) {
			return newVal
		}
		env.Update(target.Value, newVal)
		return newVal

	case *ast.IndexExpression:
		leftObj := Eval(target.Left, env)
		if isError(leftObj) || isLoopSignal(leftObj) {
			return leftObj
		}
		idxObj := Eval(target.Index, env)
		if isError(idxObj) || isLoopSignal(idxObj) {
			return idxObj
		}

		switch container := leftObj.(type) {
		case *object.Array:
			idx, errObj := validateArrayIndex(container, idxObj)
			if errObj != nil {
				return errObj
			}
			rhs := Eval(cae.Value, env)
			if isError(rhs) || isLoopSignal(rhs) {
				return rhs
			}
			newVal := evalInfixExpression(binOp, container.Elements[idx], rhs)
			if isError(newVal) {
				return newVal
			}
			container.Elements[idx] = newVal
			return newVal

		case *object.Hash:
			hk, errObj := requireHashKey(idxObj)
			if errObj != nil {
				return errObj
			}
			var cur object.Object = NULL
			if pair, exists := container.Pairs[hk]; exists {
				cur = pair.Value
			}
			rhs := Eval(cae.Value, env)
			if isError(rhs) || isLoopSignal(rhs) {
				return rhs
			}
			newVal := evalInfixExpression(binOp, cur, rhs)
			if isError(newVal) {
				return newVal
			}
			setHashPair(container, hk, idxObj, newVal)
			return newVal

		default:
			return newError("index assignment not supported: %s", leftObj.Type())
		}

	default:
		return newError("invalid assignment target")
	}
}

func validateArrayIndex(arr *object.Array, idxObj object.Object) (int64, *object.Error) {
	if idxObj.Type() != object.INTEGER_OBJ {
		return 0, newError("array index must be %s, got %s", object.INTEGER_OBJ, idxObj.Type())
	}
	idx := idxObj.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(arr.Elements)) {
		return 0, newError("array index out of bounds: %d (length %d)", idx, len(arr.Elements))
	}
	return idx, nil
}

func requireHashKey(keyObj object.Object) (object.HashKey, *object.Error) {
	hashKey, ok := keyObj.(object.Hashable)
	if !ok {
		return object.HashKey{}, newError("unusable as hash key: %s", keyObj.Type())
	}
	return hashKey.HashKey(), nil
}

func setHashPair(h *object.Hash, hk object.HashKey, key, val object.Object) {
	if h.Pairs == nil {
		h.Pairs = make(map[object.HashKey]object.HashPair)
	}
	h.Pairs[hk] = object.HashPair{Key: key, Value: val}
}

func compoundBinaryOp(op string) (string, bool) {
	switch op {
	case "+=":
		return "+", true
	case "-=":
		return "-", true
	case "*=":
		return "*", true
	case "/=":
		return "/", true
	case "%=":
		return "%", true
	default:
		return "", false
	}
}
