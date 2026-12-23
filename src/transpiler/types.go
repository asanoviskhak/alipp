package transpiler

import "github.com/asanoviskhak/alipp/src/ast"

type exprKind uint8

const (
	kindUnknown exprKind = iota
	kindInt
	kindFloat
	kindString
	kindArray
	kindHash
	kindBool
)

type varInfo struct {
	kind  exprKind
	depth int
}

var builtinReturnKinds = map[string]exprKind{
	"узундук":   kindInt,
	"сан":       kindInt,
	"тегеректе": kindInt,
	"бөлчөк":    kindFloat,
	"даража":    kindFloat,
	"тамыр":     kindFloat,
	"түрү":      kindString,
	"сап":       kindString,
	"бириктир":  kindString,
	"алмаштыр":  kindString,
	"чоң":       kindString,
	"кичине":    kindString,
	"тазала":    kindString,
	"логика":    kindBool,
	"камтыйт":   kindBool,
	"кош":       kindArray,
	"бөл":       kindArray,
	"ачкычтар":  kindArray,
	"маанилер":  kindArray,
	"диапазон":  kindArray,
}

func (t *transpiler) inferKind(expr ast.Expression) exprKind {
	if expr == nil {
		return kindUnknown
	}
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return kindInt
	case *ast.FloatLiteral:
		return kindFloat
	case *ast.StringLiteral:
		return kindString
	case *ast.Boolean:
		return kindBool
	case *ast.ArrayLiteral:
		return kindArray
	case *ast.HashLiteral:
		return kindHash
	case *ast.NullLiteral:
		return kindUnknown
	case *ast.Identifier:
		return t.lookupKind(e.Value)
	case *ast.PrefixExpression:
		switch e.Operator {
		case "!":
			return kindBool
		case "-":
			rk := t.inferKind(e.Right)
			if rk == kindInt || rk == kindFloat {
				return rk
			}
			return kindUnknown
		default:
			return kindUnknown
		}
	case *ast.InfixExpression:
		return t.inferInfixKind(e.Operator, e.Left, e.Right)
	case *ast.CallExpression:
		return t.inferBuiltinReturnKind(e)
	case *ast.IfExpression:
		if e.Consequence == nil || e.Alternative == nil {
			return kindUnknown
		}
		ck := t.inferBlockKind(e.Consequence)
		ak := t.inferBlockKind(e.Alternative)
		if ck != kindUnknown && ck == ak {
			return ck
		}
		return kindUnknown
	case *ast.AssignExpression:
		return t.inferKind(e.Value)
	case *ast.CompoundAssignExpression:
		return t.inferCompoundAssignKind(e.Target, e.Operator, e.Value)
	default:
		return kindUnknown
	}
}

func (t *transpiler) inferInfixKind(op string, left, right ast.Expression) exprKind {
	switch op {
	case "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		return kindBool
	case "+", "-", "*", "/", "%":
		lk := t.inferKind(left)
		rk := t.inferKind(right)
		if op == "+" && (lk == kindString || rk == kindString) {
			if lk == kindString && rk == kindString {
				return kindString
			}
			return kindUnknown
		}
		if lk == kindFloat || rk == kindFloat {
			return kindFloat
		}
		if lk == kindInt && rk == kindInt {
			return kindInt
		}
		return kindUnknown
	default:
		return kindUnknown
	}
}

func (t *transpiler) inferCompoundAssignKind(target ast.Expression, op string, val ast.Expression) exprKind {
	switch op {
	case "+=", "-=", "*=", "/=", "%=":
		return t.inferInfixKind(op[:len(op)-1], target, val)
	default:
		return kindUnknown
	}
}

func (t *transpiler) inferBuiltinReturnKind(e *ast.CallExpression) exprKind {
	fnIdent, ok := e.Function.(*ast.Identifier)
	if !ok || t.isShadowed(fnIdent.Value) {
		return kindUnknown
	}
	if kind, ok := builtinReturnKinds[fnIdent.Value]; ok {
		return kind
	}
	switch fnIdent.Value {
	case "кес":
		if len(e.Arguments) >= 1 {
			ak := t.inferKind(e.Arguments[0])
			if ak == kindString || ak == kindArray {
				return ak
			}
		}
		return kindUnknown
	case "модуль":
		if len(e.Arguments) >= 1 {
			ak := t.inferKind(e.Arguments[0])
			if ak == kindInt || ak == kindFloat {
				return ak
			}
		}
		return kindUnknown
	case "минимум", "максимум":
		if len(e.Arguments) >= 2 {
			allInt := true
			allFloat := true
			for _, arg := range e.Arguments {
				k := t.inferKind(arg)
				if k != kindInt {
					allInt = false
				}
				if k != kindFloat {
					allFloat = false
				}
			}
			if allInt {
				return kindInt
			}
			if allFloat {
				return kindFloat
			}
		}
		return kindUnknown
	default:
		return kindUnknown
	}
}

func (t *transpiler) inferBlockKind(block *ast.BlockStatement) exprKind {
	stmts := nonNilStatements(block)
	if len(stmts) == 0 {
		return kindUnknown
	}
	// If earlier statements declare locals or may return early, fall back to kindUnknown.
	for i := 0; i < len(stmts)-1; i++ {
		switch stmts[i].(type) {
		case *ast.LetStatement, *ast.ReturnStatement:
			return kindUnknown
		}
		if hasReturnStmt(stmts[i]) {
			return kindUnknown
		}
	}
	switch last := stmts[len(stmts)-1].(type) {
	case *ast.ExpressionStatement:
		return t.inferKind(last.Expression)
	case *ast.ReturnStatement:
		return t.inferKind(last.ReturnValue)
	default:
		return kindUnknown
	}
}

func hasReturnStmt(node ast.Node) bool {
	if node == nil {
		return false
	}
	switch n := node.(type) {
	case *ast.ReturnStatement:
		return n != nil
	case *ast.BlockStatement:
		if n == nil {
			return false
		}
		for _, s := range n.Statements {
			if hasReturnStmt(s) {
				return true
			}
		}
	case *ast.ExpressionStatement:
		if n == nil {
			return false
		}
		return hasReturnStmt(n.Expression)
	case *ast.IfExpression:
		if n == nil {
			return false
		}
		return hasReturnStmt(n.Consequence) || hasReturnStmt(n.Alternative)
	case *ast.WhileExpression:
		if n == nil {
			return false
		}
		return hasReturnStmt(n.Body)
	case *ast.ForExpression:
		if n == nil {
			return false
		}
		return hasReturnStmt(n.Body)
	}
	return false
}

func (t *transpiler) isKnownBoolean(expr ast.Expression) bool {
	return t.inferKind(expr) == kindBool
}

func (t *transpiler) recordAssignment(name string, newKind exprKind) {
	info, depth, ok := t.lookupVar(name)
	if !ok {
		return
	}
	curDepth := len(t.scopes) - 1
	if depth < curDepth {
		if info.kind != newKind {
			info.kind = kindUnknown
			t.scopes[depth][name] = info
		}
	} else {
		info.kind = newKind
		t.scopes[depth][name] = info
	}
}

func (t *transpiler) widenVar(name string) bool {
	info, depth, ok := t.lookupVar(name)
	if !ok || info.kind == kindUnknown {
		return false
	}
	info.kind = kindUnknown
	t.scopes[depth][name] = info
	return true
}

type varMutation struct {
	name     string
	operator string
	target   ast.Expression
	value    ast.Expression
	shadowed map[string]bool
}

func cloneShadowed(src map[string]bool) map[string]bool {
	dst := make(map[string]bool, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func recordMutation(target, value ast.Expression, op string, shadowed map[string]bool, out *[]varMutation) {
	collectAssignedVars(target, shadowed, out)
	collectAssignedVars(value, shadowed, out)
	if id, ok := target.(*ast.Identifier); ok && id != nil && !shadowed[id.Value] {
		*out = append(*out, varMutation{
			name:     id.Value,
			operator: op,
			target:   target,
			value:    value,
			shadowed: cloneShadowed(shadowed),
		})
	}
}

func collectAssignedVars(node ast.Node, shadowed map[string]bool, out *[]varMutation) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.BlockStatement:
		if n == nil {
			return
		}
		inner := cloneShadowed(shadowed)
		for _, st := range n.Statements {
			collectAssignedVars(st, inner, out)
			if ls, ok := st.(*ast.LetStatement); ok && ls != nil && ls.Name != nil {
				inner[ls.Name.Value] = true
			}
		}
	case *ast.LetStatement:
		if n == nil {
			return
		}
		collectAssignedVars(n.Value, shadowed, out)
	case *ast.ReturnStatement:
		if n == nil {
			return
		}
		collectAssignedVars(n.ReturnValue, shadowed, out)
	case *ast.ExpressionStatement:
		if n == nil {
			return
		}
		collectAssignedVars(n.Expression, shadowed, out)
	case *ast.PrefixExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Right, shadowed, out)
	case *ast.InfixExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Left, shadowed, out)
		collectAssignedVars(n.Right, shadowed, out)
	case *ast.IfExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Condition, shadowed, out)
		collectAssignedVars(n.Consequence, shadowed, out)
		collectAssignedVars(n.Alternative, shadowed, out)
	case *ast.WhileExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Condition, shadowed, out)
		collectAssignedVars(n.Body, shadowed, out)
	case *ast.ForExpression:
		if n == nil {
			return
		}
		inner := cloneShadowed(shadowed)
		if n.Init != nil {
			collectAssignedVars(n.Init, inner, out)
			if ls, ok := n.Init.(*ast.LetStatement); ok && ls != nil && ls.Name != nil {
				inner[ls.Name.Value] = true
			}
		}
		collectAssignedVars(n.Condition, inner, out)
		collectAssignedVars(n.Post, inner, out)
		collectAssignedVars(n.Body, inner, out)
	case *ast.FunctionLiteral:
		if n == nil {
			return
		}
		inner := cloneShadowed(shadowed)
		if n.Name != "" {
			inner[n.Name] = true
		}
		for _, p := range n.Parameters {
			if p != nil {
				inner[p.Value] = true
			}
		}
		collectAssignedVars(n.Body, inner, out)
	case *ast.CallExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Function, shadowed, out)
		for _, arg := range n.Arguments {
			collectAssignedVars(arg, shadowed, out)
		}
	case *ast.ArrayLiteral:
		if n == nil {
			return
		}
		for _, el := range n.Elements {
			collectAssignedVars(el, shadowed, out)
		}
	case *ast.IndexExpression:
		if n == nil {
			return
		}
		collectAssignedVars(n.Left, shadowed, out)
		collectAssignedVars(n.Index, shadowed, out)
	case *ast.HashLiteral:
		if n == nil {
			return
		}
		for _, p := range n.Pairs {
			collectAssignedVars(p.Key, shadowed, out)
			collectAssignedVars(p.Value, shadowed, out)
		}
	case *ast.AssignExpression:
		if n == nil {
			return
		}
		recordMutation(n.Target, n.Value, "=", shadowed, out)
	case *ast.CompoundAssignExpression:
		if n == nil {
			return
		}
		recordMutation(n.Target, n.Value, n.Operator, shadowed, out)
	}
}

func exprReferencesAny(node ast.Node, names map[string]bool) bool {
	if node == nil || len(names) == 0 {
		return false
	}
	switch n := node.(type) {
	case *ast.Identifier:
		return n != nil && names[n.Value]
	case *ast.PrefixExpression:
		return n != nil && exprReferencesAny(n.Right, names)
	case *ast.InfixExpression:
		return n != nil && (exprReferencesAny(n.Left, names) || exprReferencesAny(n.Right, names))
	case *ast.CallExpression:
		if n == nil {
			return false
		}
		if exprReferencesAny(n.Function, names) {
			return true
		}
		for _, a := range n.Arguments {
			if exprReferencesAny(a, names) {
				return true
			}
		}
	case *ast.ArrayLiteral:
		if n == nil {
			return false
		}
		for _, el := range n.Elements {
			if exprReferencesAny(el, names) {
				return true
			}
		}
	case *ast.IndexExpression:
		return n != nil && (exprReferencesAny(n.Left, names) || exprReferencesAny(n.Index, names))
	case *ast.HashLiteral:
		if n == nil {
			return false
		}
		for _, p := range n.Pairs {
			if exprReferencesAny(p.Key, names) || exprReferencesAny(p.Value, names) {
				return true
			}
		}
	case *ast.IfExpression:
		return n != nil && (exprReferencesAny(n.Condition, names) || exprReferencesAny(n.Consequence, names) || exprReferencesAny(n.Alternative, names))
	case *ast.BlockStatement:
		if n == nil {
			return false
		}
		for _, s := range n.Statements {
			if exprReferencesAny(s, names) {
				return true
			}
		}
	case *ast.ExpressionStatement:
		return n != nil && exprReferencesAny(n.Expression, names)
	case *ast.ReturnStatement:
		return n != nil && exprReferencesAny(n.ReturnValue, names)
	case *ast.AssignExpression:
		return n != nil && (exprReferencesAny(n.Target, names) || exprReferencesAny(n.Value, names))
	case *ast.CompoundAssignExpression:
		return n != nil && (exprReferencesAny(n.Target, names) || exprReferencesAny(n.Value, names))
	}
	return false
}

func (t *transpiler) widenLoopMutations(nodes ...ast.Node) {
	var muts []varMutation
	for _, node := range nodes {
		if node != nil {
			collectAssignedVars(node, nil, &muts)
		}
	}
	if len(muts) == 0 {
		return
	}
	for {
		changed := false
		for _, m := range muts {
			curKind := t.lookupKind(m.name)
			if curKind == kindUnknown {
				continue
			}
			var nextKind exprKind
			if exprReferencesAny(m.value, m.shadowed) {
				nextKind = kindUnknown
			} else if m.operator == "=" {
				nextKind = t.inferKind(m.value)
			} else {
				nextKind = t.inferCompoundAssignKind(m.target, m.operator, m.value)
			}
			if nextKind != curKind {
				if t.widenVar(m.name) {
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
}

func isTrivialExpr(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.StringLiteral, *ast.Boolean, *ast.NullLiteral:
		return true
	default:
		return false
	}
}
