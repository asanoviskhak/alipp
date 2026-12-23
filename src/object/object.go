package object

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
)

// ObjectType identifies the runtime type name of an Alipp object.
type ObjectType string

const (
	INTEGER_OBJ      = "БҮТҮН_САН"
	FLOAT_OBJ        = "БӨЛЧӨК_САН"
	BOOLEAN_OBJ      = "ЛОГИКАЛЫК"
	STRING_OBJ       = "САП"
	NULL_OBJ         = "БОШ"
	RETURN_VALUE_OBJ = "КАЙТАРУУ_МААНИСИ"
	BREAK_OBJ        = "ТОКТОТ"
	CONTINUE_OBJ     = "УЛАНТ"
	ERROR_OBJ        = "КАТАЛЫК"
	FUNCTION_OBJ     = "ФУНКЦИЯ"
	BUILTIN_OBJ      = "ОРНОТУЛГАН_ФУНКЦИЯ"
	ARRAY_OBJ        = "ТИЗМЕ"
	HASH_OBJ         = "СӨЗДҮК"
)

// Object is the interface implemented by all runtime values in Alipp.
type Object interface {
	Type() ObjectType
	Inspect() string
}

// BuiltinFunction is the signature for built-in runtime functions.
type BuiltinFunction func(env *Environment, args ...Object) Object

// HashKey uniquely identifies a hashable value within a Hash map.
type HashKey struct {
	Type  ObjectType
	Value uint64
}

// Hashable is implemented by Object types that can serve as Hash keys.
type Hashable interface {
	HashKey() HashKey
}

// Compile-time interface compliance assertions.
var (
	_ Object = (*Integer)(nil)
	_ Object = (*Float)(nil)
	_ Object = (*Boolean)(nil)
	_ Object = (*String)(nil)
	_ Object = (*Null)(nil)
	_ Object = (*ReturnValue)(nil)
	_ Object = (*BreakSignal)(nil)
	_ Object = (*ContinueSignal)(nil)
	_ Object = (*Error)(nil)
	_ Object = (*Function)(nil)
	_ Object = (*Builtin)(nil)
	_ Object = (*Array)(nil)
	_ Object = (*Hash)(nil)

	_ Hashable = (*Integer)(nil)
	_ Hashable = (*Float)(nil)
	_ Hashable = (*Boolean)(nil)
	_ Hashable = (*String)(nil)
)

// HashPair stores an original key object alongside its associated value in a Hash.
type HashPair struct {
	Key   Object
	Value Object
}

// normalizeZero canonicalizes IEEE-754 negative zero (-0.0) to positive zero (0.0).
func normalizeZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

// Integer represents a 64-bit signed integer value.
type Integer struct {
	Value int64
}

// Type returns INTEGER_OBJ.
func (i *Integer) Type() ObjectType { return INTEGER_OBJ }

// Inspect returns the base-10 string representation of the integer.
func (i *Integer) Inspect() string { return strconv.FormatInt(i.Value, 10) }

// HashKey returns the HashKey for the integer value.
func (i *Integer) HashKey() HashKey {
	return HashKey{Type: i.Type(), Value: uint64(i.Value)}
}

// Float represents a 64-bit IEEE-754 floating-point value.
type Float struct {
	Value float64
}

// Type returns FLOAT_OBJ.
func (f *Float) Type() ObjectType { return FLOAT_OBJ }

// Inspect returns the decimal string representation of the float, normalizing -0 to 0.
func (f *Float) Inspect() string {
	return strconv.FormatFloat(normalizeZero(f.Value), 'f', -1, 64)
}

// HashKey returns the HashKey for the float value, normalizing -0 to 0.
func (f *Float) HashKey() HashKey {
	return HashKey{Type: f.Type(), Value: math.Float64bits(normalizeZero(f.Value))}
}

// Boolean represents a boolean truth value ("туура" or "ката").
type Boolean struct {
	Value bool
}

// Type returns BOOLEAN_OBJ.
func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }

// Inspect returns "туура" for true and "ката" for false.
func (b *Boolean) Inspect() string {
	if b.Value {
		return "туура"
	}
	return "ката"
}

// HashKey returns the HashKey for the boolean value.
func (b *Boolean) HashKey() HashKey {
	var value uint64
	if b.Value {
		value = 1
	}
	return HashKey{Type: b.Type(), Value: value}
}

// String represents a UTF-8 string value.
type String struct {
	Value string
}

// Type returns STRING_OBJ.
func (s *String) Type() ObjectType { return STRING_OBJ }

// Inspect returns the underlying string value.
func (s *String) Inspect() string { return s.Value }

// HashKey returns an FNV-1a 64-bit HashKey for the string value.
func (s *String) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(s.Value))
	return HashKey{Type: s.Type(), Value: h.Sum64()}
}

// Null represents the absence of a value ("бош").
type Null struct{}

// Type returns NULL_OBJ.
func (n *Null) Type() ObjectType { return NULL_OBJ }

// Inspect returns "бош".
func (n *Null) Inspect() string { return "бош" }

// ReturnValue wraps a value being propagated out of a function via return.
type ReturnValue struct {
	Value Object
}

// Type returns RETURN_VALUE_OBJ.
func (rv *ReturnValue) Type() ObjectType { return RETURN_VALUE_OBJ }

// Inspect returns the wrapped value's Inspect string, or empty string if nil.
func (rv *ReturnValue) Inspect() string {
	if rv.Value == nil {
		return ""
	}
	return rv.Value.Inspect()
}

// BreakSignal represents a loop break control-flow signal ("токтот").
type BreakSignal struct{}

// Type returns BREAK_OBJ.
func (b *BreakSignal) Type() ObjectType { return BREAK_OBJ }

// Inspect returns "токтот".
func (b *BreakSignal) Inspect() string { return "токтот" }

// ContinueSignal represents a loop continue control-flow signal ("улант").
type ContinueSignal struct{}

// Type returns CONTINUE_OBJ.
func (c *ContinueSignal) Type() ObjectType { return CONTINUE_OBJ }

// Inspect returns "улант".
func (c *ContinueSignal) Inspect() string { return "улант" }

// Error represents a runtime evaluation error.
type Error struct {
	Message string
}

// Type returns ERROR_OBJ.
func (e *Error) Type() ObjectType { return ERROR_OBJ }

// Inspect returns the formatted error message prefixed with "КАТАЛЫК: ".
func (e *Error) Inspect() string { return "КАТАЛЫК: " + e.Message }

// Function represents a user-defined function closure.
type Function struct {
	Name       string
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
}

// Type returns FUNCTION_OBJ.
func (f *Function) Type() ObjectType { return FUNCTION_OBJ }

// Inspect returns the Alipp source-like representation of the function.
func (f *Function) Inspect() string {
	var out bytes.Buffer

	params := make([]string, 0, len(f.Parameters))
	for _, p := range f.Parameters {
		if p != nil {
			params = append(params, p.String())
		}
	}

	out.WriteString("функция")
	if f.Name != "" {
		out.WriteString(" ")
		out.WriteString(f.Name)
	}
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") {\n")
	if f.Body != nil {
		out.WriteString(f.Body.String())
	}
	out.WriteString("\n}")

	return out.String()
}

// Builtin wraps a Go-implemented built-in function.
type Builtin struct {
	Fn BuiltinFunction
}

// Type returns BUILTIN_OBJ.
func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }

// Inspect returns "орнотулган функция".
func (b *Builtin) Inspect() string { return "орнотулган функция" }

// Array represents an ordered, mutable list of runtime objects.
type Array struct {
	Elements []Object
}

// Type returns ARRAY_OBJ.
func (ao *Array) Type() ObjectType { return ARRAY_OBJ }

// Inspect returns a bracketed, comma-separated representation of the array.
func (ao *Array) Inspect() string {
	var out bytes.Buffer

	elements := make([]string, 0, len(ao.Elements))
	for _, e := range ao.Elements {
		if e != nil {
			elements = append(elements, e.Inspect())
		} else {
			elements = append(elements, "бош")
		}
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}

// Hash represents an associative map from Hashable keys to Object values.
type Hash struct {
	Pairs map[HashKey]HashPair
}

// Type returns HASH_OBJ.
func (h *Hash) Type() ObjectType { return HASH_OBJ }

// Inspect returns a deterministically sorted brace-delimited representation of the hash.
func (h *Hash) Inspect() string {
	var out bytes.Buffer

	pairs := make([]string, 0, len(h.Pairs))
	for _, pair := range h.Pairs {
		var keyStr, valStr string
		if pair.Key != nil {
			keyStr = pair.Key.Inspect()
		}
		if pair.Value != nil {
			valStr = pair.Value.Inspect()
		}
		pairs = append(pairs, fmt.Sprintf("%s: %s", keyStr, valStr))
	}
	sort.Strings(pairs)

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}
