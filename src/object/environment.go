package object

import (
	"io"
	"os"
)

// Environment stores lexically scoped variable bindings and an output writer.
type Environment struct {
	store  map[string]Object
	outer  *Environment
	output io.Writer
}

// NewEnvironment creates a top-level Environment writing to os.Stdout.
func NewEnvironment() *Environment {
	return &Environment{
		store:  make(map[string]Object),
		outer:  nil,
		output: os.Stdout,
	}
}

// NewEnclosedEnvironment creates a child Environment enclosed by outer.
func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{
		store: make(map[string]Object),
		outer: outer,
	}
}

// Get looks up name in the current scope, falling back to enclosing scopes.
func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}
	return obj, ok
}

// Set binds name to val in the current scope and returns val.
func (e *Environment) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}

// Update reassigns an existing binding for name in the nearest enclosing scope.
// It returns false if name is not defined in any accessible scope.
func (e *Environment) Update(name string, val Object) bool {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return true
	}
	if e.outer != nil {
		return e.outer.Update(name, val)
	}
	return false
}

// Output returns the configured output writer, inheriting from enclosing scopes
// and defaulting to os.Stdout.
func (e *Environment) Output() io.Writer {
	if e.output != nil {
		return e.output
	}
	if e.outer != nil {
		return e.outer.Output()
	}
	return os.Stdout
}

// SetOutput sets the output writer for this environment scope.
func (e *Environment) SetOutput(w io.Writer) {
	e.output = w
}
