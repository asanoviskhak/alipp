package evaluator

import (
	"fmt"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/object"
)

// Shared singleton runtime objects for literals and loop control signals.
var (
	NULL     = &object.Null{}
	TRUE     = &object.Boolean{Value: true}
	FALSE    = &object.Boolean{Value: false}
	BREAK    = &object.BreakSignal{}
	CONTINUE = &object.ContinueSignal{}
)

// Eval evaluates an AST node within the given lexical environment.
func Eval(node ast.Node, env *object.Environment) object.Object {
	if node == nil {
		return NULL
	}
	if env == nil {
		env = object.NewEnvironment()
	}

	switch node := node.(type) {
	case *ast.Program:
		if node == nil {
			return NULL
		}
		return evalProgram(node, env)

	case *ast.BlockStatement:
		if node == nil {
			return NULL
		}
		return evalBlockStatement(node, env)

	case *ast.ExpressionStatement:
		if node == nil || node.Expression == nil {
			return NULL
		}
		val := Eval(node.Expression, env)
		if isError(val) || isLoopSignal(val) {
			return val
		}
		if fl, ok := node.Expression.(*ast.FunctionLiteral); ok && fl.Name != "" {
			env.Set(fl.Name, val)
		}
		return val

	case *ast.LetStatement:
		if node == nil || node.Name == nil {
			return newError("invalid let statement")
		}
		val := Eval(node.Value, env)
		if isError(val) || isLoopSignal(val) {
			return val
		}
		env.Set(node.Name.Value, val)
		return NULL

	case *ast.ReturnStatement:
		if node == nil || node.ReturnValue == nil {
			return &object.ReturnValue{Value: NULL}
		}
		val := Eval(node.ReturnValue, env)
		if isError(val) || isLoopSignal(val) {
			return val
		}
		return &object.ReturnValue{Value: val}

	case *ast.BreakStatement:
		return BREAK

	case *ast.ContinueStatement:
		return CONTINUE

	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}

	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}

	case *ast.Boolean:
		return nativeBoolToBooleanObject(node.Value)

	case *ast.NullLiteral:
		return NULL

	case *ast.StringLiteral:
		return &object.String{Value: node.Value}

	case *ast.Identifier:
		return evalIdentifier(node, env)

	case *ast.PrefixExpression:
		right := Eval(node.Right, env)
		if isError(right) || isLoopSignal(right) {
			return right
		}
		return evalPrefixExpression(node.Operator, right)

	case *ast.InfixExpression:
		if node.Operator == "&&" || node.Operator == "||" {
			return evalShortCircuitInfixExpression(node.Operator, node.Left, node.Right, env)
		}
		left := Eval(node.Left, env)
		if isError(left) || isLoopSignal(left) {
			return left
		}
		right := Eval(node.Right, env)
		if isError(right) || isLoopSignal(right) {
			return right
		}
		return evalInfixExpression(node.Operator, left, right)

	case *ast.IfExpression:
		return evalIfExpression(node, env)

	case *ast.WhileExpression:
		return evalWhileExpression(node, env)

	case *ast.ForExpression:
		return evalForExpression(node, env)

	case *ast.AssignExpression:
		return evalAssignExpression(node, env)

	case *ast.CompoundAssignExpression:
		return evalCompoundAssignExpression(node, env)

	case *ast.FunctionLiteral:
		return &object.Function{
			Name:       node.Name,
			Parameters: node.Parameters,
			Body:       node.Body,
			Env:        env,
		}

	case *ast.CallExpression:
		function := Eval(node.Function, env)
		if isError(function) || isLoopSignal(function) {
			return function
		}
		args := evalExpressions(node.Arguments, env)
		if len(args) == 1 && (isError(args[0]) || isLoopSignal(args[0])) {
			return args[0]
		}
		return applyFunction(function, args, env)

	case *ast.ArrayLiteral:
		elements := evalExpressions(node.Elements, env)
		if len(elements) == 1 && (isError(elements[0]) || isLoopSignal(elements[0])) {
			return elements[0]
		}
		return &object.Array{Elements: elements}

	case *ast.HashLiteral:
		return evalHashLiteral(node, env)

	case *ast.IndexExpression:
		left := Eval(node.Left, env)
		if isError(left) || isLoopSignal(left) {
			return left
		}
		index := Eval(node.Index, env)
		if isError(index) || isLoopSignal(index) {
			return index
		}
		return evalIndexExpression(left, index)

	default:
		return newError("unsupported AST node: %T", node)
	}
}

func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object = NULL

	for _, statement := range program.Statements {
		result = Eval(statement, env)

		switch result := result.(type) {
		case *object.ReturnValue:
			if result.Value == nil {
				return NULL
			}
			return result.Value
		case *object.Error:
			return result
		case *object.BreakSignal:
			return newError("'токтот' outside of loop")
		case *object.ContinueSignal:
			return newError("'улант' outside of loop")
		}
	}

	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object = NULL

	for _, statement := range block.Statements {
		result = Eval(statement, env)
		if isControlFlow(result) {
			return result
		}
	}

	return result
}

func evalIfExpression(ie *ast.IfExpression, env *object.Environment) object.Object {
	condition := Eval(ie.Condition, env)
	if isError(condition) || isLoopSignal(condition) {
		return condition
	}

	if isTruthy(condition) {
		return Eval(ie.Consequence, env)
	}
	if ie.Alternative != nil {
		return Eval(ie.Alternative, env)
	}
	return NULL
}

func evalWhileExpression(we *ast.WhileExpression, env *object.Environment) object.Object {
	if we == nil {
		return NULL
	}
	var result object.Object = NULL

	for {
		condition := Eval(we.Condition, env)
		if isControlFlow(condition) {
			switch condition.Type() {
			case object.ERROR_OBJ, object.RETURN_VALUE_OBJ:
				return condition
			case object.BREAK_OBJ:
				return NULL
			case object.CONTINUE_OBJ:
				continue
			}
		}
		if !isTruthy(condition) {
			break
		}

		bodyVal := Eval(we.Body, env)
		if isControlFlow(bodyVal) {
			switch bodyVal.Type() {
			case object.RETURN_VALUE_OBJ, object.ERROR_OBJ:
				return bodyVal
			case object.BREAK_OBJ:
				return NULL
			case object.CONTINUE_OBJ:
				continue
			}
		}
		result = bodyVal
	}

	return result
}

func evalForExpression(fe *ast.ForExpression, env *object.Environment) object.Object {
	if fe == nil {
		return NULL
	}

	loopEnv := object.NewEnclosedEnvironment(env)

	if fe.Init != nil {
		initVal := Eval(fe.Init, loopEnv)
		if isControlFlow(initVal) {
			return initVal
		}
	}

	var result object.Object = NULL

	for {
		if fe.Condition != nil {
			condition := Eval(fe.Condition, loopEnv)
			if isControlFlow(condition) {
				switch condition.Type() {
				case object.ERROR_OBJ, object.RETURN_VALUE_OBJ:
					return condition
				case object.BREAK_OBJ:
					return NULL
				case object.CONTINUE_OBJ:
					continue
				}
			}
			if !isTruthy(condition) {
				break
			}
		}

		bodyVal := Eval(fe.Body, loopEnv)
		if isControlFlow(bodyVal) {
			switch bodyVal.Type() {
			case object.RETURN_VALUE_OBJ, object.ERROR_OBJ:
				return bodyVal
			case object.BREAK_OBJ:
				return NULL
			case object.CONTINUE_OBJ:
				// Do not overwrite result; fall through to execute Post.
			}
		} else {
			result = bodyVal
		}

		if fe.Post != nil {
			postVal := Eval(fe.Post, loopEnv)
			if isControlFlow(postVal) {
				switch postVal.Type() {
				case object.ERROR_OBJ, object.RETURN_VALUE_OBJ:
					return postVal
				case object.BREAK_OBJ:
					return NULL
				case object.CONTINUE_OBJ:
					continue
				}
			}
		}
	}

	return result
}

func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return val
	}
	if builtin, ok := builtins[node.Value]; ok {
		return builtin
	}
	return newError("identifier not found: %s", node.Value)
}

func evalExpressions(exps []ast.Expression, env *object.Environment) []object.Object {
	result := make([]object.Object, 0, len(exps))

	for _, e := range exps {
		evaluated := Eval(e, env)
		if isError(evaluated) || isLoopSignal(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}

	return result
}

func applyFunction(fn object.Object, args []object.Object, callEnv *object.Environment) object.Object {
	switch fn := fn.(type) {
	case *object.Function:
		if len(args) != len(fn.Parameters) {
			return newError("wrong number of arguments: want=%d, got=%d", len(fn.Parameters), len(args))
		}
		extendedEnv := extendFunctionEnv(fn, args)
		evaluated := Eval(fn.Body, extendedEnv)
		switch evaluated.(type) {
		case *object.BreakSignal:
			return newError("'токтот' outside of loop")
		case *object.ContinueSignal:
			return newError("'улант' outside of loop")
		}
		return unwrapReturnValue(evaluated)

	case *object.Builtin:
		return fn.Fn(callEnv, args...)

	default:
		return newError("not a function: %s", fn.Type())
	}
}

func extendFunctionEnv(fn *object.Function, args []object.Object) *object.Environment {
	env := object.NewEnclosedEnvironment(fn.Env)
	if fn.Name != "" {
		if _, exists := fn.Env.Get(fn.Name); !exists {
			env.Set(fn.Name, fn)
		}
	}
	for paramIdx, param := range fn.Parameters {
		env.Set(param.Value, args[paramIdx])
	}
	return env
}

func unwrapReturnValue(obj object.Object) object.Object {
	if obj == nil {
		return NULL
	}
	if returnValue, ok := obj.(*object.ReturnValue); ok {
		if returnValue.Value == nil {
			return NULL
		}
		return returnValue.Value
	}
	return obj
}

func evalHashLiteral(node *ast.HashLiteral, env *object.Environment) object.Object {
	pairs := make(map[object.HashKey]object.HashPair, len(node.Pairs))

	for _, pair := range node.Pairs {
		key := Eval(pair.Key, env)
		if isError(key) || isLoopSignal(key) {
			return key
		}
		hashKey, errObj := requireHashKey(key)
		if errObj != nil {
			return errObj
		}

		value := Eval(pair.Value, env)
		if isError(value) || isLoopSignal(value) {
			return value
		}

		pairs[hashKey] = object.HashPair{Key: key, Value: value}
	}

	return &object.Hash{Pairs: pairs}
}

func evalIndexExpression(left, index object.Object) object.Object {
	switch {
	case left.Type() == object.ARRAY_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalArrayIndexExpression(left, index)
	case left.Type() == object.STRING_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalStringIndexExpression(left, index)
	case left.Type() == object.HASH_OBJ:
		return evalHashIndexExpression(left, index)
	default:
		return newError("index operator not supported: %s[%s]", left.Type(), index.Type())
	}
}

func evalArrayIndexExpression(array, index object.Object) object.Object {
	arrayObject := array.(*object.Array)
	idx := index.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(arrayObject.Elements)) {
		return NULL
	}
	return arrayObject.Elements[idx]
}

func evalStringIndexExpression(str, index object.Object) object.Object {
	idx := index.(*object.Integer).Value
	if idx < 0 {
		return NULL
	}
	var i int64
	for _, r := range str.(*object.String).Value {
		if i == idx {
			return &object.String{Value: string(r)}
		}
		i++
	}
	return NULL
}

func evalHashIndexExpression(hash, index object.Object) object.Object {
	hashObject := hash.(*object.Hash)

	hashKey, errObj := requireHashKey(index)
	if errObj != nil {
		return errObj
	}

	pair, ok := hashObject.Pairs[hashKey]
	if !ok {
		return NULL
	}

	return pair.Value
}

func isError(obj object.Object) bool {
	if obj != nil {
		return obj.Type() == object.ERROR_OBJ
	}
	return false
}

func isLoopSignal(obj object.Object) bool {
	if obj != nil {
		t := obj.Type()
		return t == object.BREAK_OBJ || t == object.CONTINUE_OBJ
	}
	return false
}

func isControlFlow(obj object.Object) bool {
	if obj == nil {
		return false
	}
	switch obj.Type() {
	case object.RETURN_VALUE_OBJ, object.ERROR_OBJ, object.BREAK_OBJ, object.CONTINUE_OBJ:
		return true
	default:
		return false
	}
}

func newError(format string, a ...any) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, a...)}
}
