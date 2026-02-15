package env

import (
	"fmt"

	"lispgo/pkg/types"
)

// Env is a lexical environment with parent scoping.
type Env struct {
	data   map[string]types.Value
	parent *Env
}

// New creates a new environment with an optional parent.
func New(parent *Env) *Env {
	return &Env{
		data:   make(map[string]types.Value),
		parent: parent,
	}
}

// Set binds a name to a value in this environment.
func (e *Env) Set(name string, val types.Value) {
	e.data[name] = val
}

// Find returns the environment where name is defined, or nil.
func (e *Env) Find(name string) *Env {
	if _, ok := e.data[name]; ok {
		return e
	}
	if e.parent != nil {
		return e.parent.Find(name)
	}
	return nil
}

// Get looks up a name in this environment chain.
func (e *Env) Get(name string) (types.Value, error) {
	env := e.Find(name)
	if env == nil {
		return nil, fmt.Errorf("'%s' not found", name)
	}
	return env.data[name], nil
}

// NewWithBinds creates a new environment with parameter bindings.
// Supports variadic args via & syntax.
func NewWithBinds(parent *Env, binds []string, exprs []types.Value) *Env {
	e := New(parent)
	for i, b := range binds {
		if b == "&" {
			// Rest args: bind remaining to the next parameter name
			if i+1 < len(binds) {
				rest := make([]types.Value, 0)
				if i < len(exprs) {
					rest = exprs[i:]
				}
				e.Set(binds[i+1], types.NewList(rest...))
			}
			return e
		}
		if i < len(exprs) {
			e.Set(b, exprs[i])
		} else {
			e.Set(b, types.NIL)
		}
	}
	return e
}
