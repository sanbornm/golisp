package types

import (
	"fmt"
	"reflect"
	"strings"
)

// Value is the core interface for all Lisp values.
type Value interface {
	String() string
	Type() string
}

// Nil represents the nil value.
type Nil struct{}

func (n Nil) String() string { return "nil" }
func (n Nil) Type() string   { return "nil" }

var NIL = Nil{}

// Bool represents a boolean value.
type Bool struct{ Val bool }

func (b Bool) String() string {
	if b.Val {
		return "true"
	}
	return "false"
}
func (b Bool) Type() string { return "bool" }

var TRUE = Bool{true}
var FALSE = Bool{false}

// Int represents an integer value.
type Int struct{ Val int64 }

func (i Int) String() string { return fmt.Sprintf("%d", i.Val) }
func (i Int) Type() string   { return "int" }

// Float represents a floating-point value.
type Float struct{ Val float64 }

func (f Float) String() string {
	s := fmt.Sprintf("%g", f.Val)
	return s
}
func (f Float) Type() string { return "float" }

// String represents a string value.
type String struct{ Val string }

func (s String) String() string { return fmt.Sprintf("%q", s.Val) }
func (s String) Type() string   { return "string" }

// Symbol represents a symbol (identifier).
type Symbol struct{ Name string }

func (s Symbol) String() string { return s.Name }
func (s Symbol) Type() string   { return "symbol" }

// Keyword represents a keyword (like :foo).
type Keyword struct{ Name string }

func (k Keyword) String() string { return ":" + k.Name }
func (k Keyword) Type() string   { return "keyword" }

// List is a singly-linked list.
type List struct {
	Items []Value
}

func NewList(items ...Value) *List {
	return &List{Items: items}
}

func (l *List) String() string {
	parts := make([]string, len(l.Items))
	for i, v := range l.Items {
		parts[i] = v.String()
	}
	return "(" + strings.Join(parts, " ") + ")"
}
func (l *List) Type() string { return "list" }

func (l *List) Count() int {
	return len(l.Items)
}

func (l *List) First() Value {
	if len(l.Items) == 0 {
		return NIL
	}
	return l.Items[0]
}

func (l *List) Rest() *List {
	if len(l.Items) <= 1 {
		return NewList()
	}
	return &List{Items: l.Items[1:]}
}

func (l *List) Nth(n int) Value {
	if n < 0 || n >= len(l.Items) {
		return NIL
	}
	return l.Items[n]
}

// Vector is a slice-backed sequence (Clojure-style [a b c]).
type Vector struct {
	Items []Value
}

func NewVector(items ...Value) *Vector {
	return &Vector{Items: items}
}

func (v *Vector) String() string {
	parts := make([]string, len(v.Items))
	for i, val := range v.Items {
		parts[i] = val.String()
	}
	return "[" + strings.Join(parts, " ") + "]"
}
func (v *Vector) Type() string { return "vector" }

func (v *Vector) Count() int {
	return len(v.Items)
}

// HashMap is a Clojure-style {:key val} map.
type HashMap struct {
	Keys []Value
	Vals []Value
}

func NewHashMap() *HashMap {
	return &HashMap{}
}

func (m *HashMap) String() string {
	parts := make([]string, len(m.Keys))
	for i := range m.Keys {
		parts[i] = m.Keys[i].String() + " " + m.Vals[i].String()
	}
	return "{" + strings.Join(parts, " ") + "}"
}
func (m *HashMap) Type() string { return "map" }

func (m *HashMap) Get(key Value) Value {
	keyStr := key.String()
	for i, k := range m.Keys {
		if k.String() == keyStr {
			return m.Vals[i]
		}
	}
	return NIL
}

func (m *HashMap) Set(key, val Value) *HashMap {
	newMap := &HashMap{
		Keys: make([]Value, len(m.Keys)),
		Vals: make([]Value, len(m.Vals)),
	}
	copy(newMap.Keys, m.Keys)
	copy(newMap.Vals, m.Vals)

	keyStr := key.String()
	for i, k := range newMap.Keys {
		if k.String() == keyStr {
			newMap.Vals[i] = val
			return newMap
		}
	}
	newMap.Keys = append(newMap.Keys, key)
	newMap.Vals = append(newMap.Vals, val)
	return newMap
}

func (m *HashMap) Remove(key Value) *HashMap {
	keyStr := key.String()
	newMap := NewHashMap()
	for i, k := range m.Keys {
		if k.String() != keyStr {
			newMap.Keys = append(newMap.Keys, k)
			newMap.Vals = append(newMap.Vals, m.Vals[i])
		}
	}
	return newMap
}

func (m *HashMap) Contains(key Value) bool {
	keyStr := key.String()
	for _, k := range m.Keys {
		if k.String() == keyStr {
			return true
		}
	}
	return false
}

// Func is a Go-native callable function.
type Func struct {
	Name string
	Fn   func(args []Value) (Value, error)
}

func (f *Func) String() string { return fmt.Sprintf("#<function %s>", f.Name) }
func (f *Func) Type() string   { return "function" }

// LispFunc is a closure with params, body, and captured environment.
type LispFunc struct {
	Params  []string
	Variadic bool   // true if last param captures rest args
	RestParam string // name of variadic param
	Body    []Value
	Env     interface{} // *env.Env — use interface to avoid circular import
	IsMacro bool
	Name    string
}

func (f *LispFunc) String() string {
	if f.Name != "" {
		return fmt.Sprintf("#<function %s>", f.Name)
	}
	return "#<function>"
}
func (f *LispFunc) Type() string {
	if f.IsMacro {
		return "macro"
	}
	return "function"
}

// GoValue wraps an arbitrary Go value for interop.
type GoValue struct {
	Val  interface{}
	RVal reflect.Value
}

func NewGoValue(v interface{}) *GoValue {
	return &GoValue{
		Val:  v,
		RVal: reflect.ValueOf(v),
	}
}

func (g *GoValue) String() string {
	return fmt.Sprintf("%v", g.Val)
}
func (g *GoValue) Type() string { return "go-value" }

// Atom is a mutable reference (Clojure-style atom).
type Atom struct {
	Val Value
}

func (a *Atom) String() string { return fmt.Sprintf("(atom %s)", a.Val.String()) }
func (a *Atom) Type() string   { return "atom" }

// RecurSignal is used internally to implement loop/recur via panic/recover.
type RecurSignal struct {
	Args []Value
}

func (r RecurSignal) String() string { return "#<recur>" }
func (r RecurSignal) Type() string   { return "recur" }

// LispError represents a Lisp-level error for try/catch.
type LispError struct {
	Message string
}

func (e *LispError) String() string { return fmt.Sprintf("Error: %s", e.Message) }
func (e *LispError) Type() string   { return "error" }
func (e *LispError) Error() string  { return e.Message }

// Helper: IsTruthy returns whether a value is truthy (not nil and not false).
func IsTruthy(v Value) bool {
	switch val := v.(type) {
	case Nil:
		return false
	case Bool:
		return val.Val
	default:
		return true
	}
}

// Helper: Equal checks structural equality of two values.
func Equal(a, b Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	switch av := a.(type) {
	case Nil:
		_, ok := b.(Nil)
		return ok
	case Bool:
		bv, ok := b.(Bool)
		return ok && av.Val == bv.Val
	case Int:
		switch bv := b.(type) {
		case Int:
			return av.Val == bv.Val
		case Float:
			return float64(av.Val) == bv.Val
		}
		return false
	case Float:
		switch bv := b.(type) {
		case Float:
			return av.Val == bv.Val
		case Int:
			return av.Val == float64(bv.Val)
		}
		return false
	case String:
		bv, ok := b.(String)
		return ok && av.Val == bv.Val
	case Symbol:
		bv, ok := b.(Symbol)
		return ok && av.Name == bv.Name
	case Keyword:
		bv, ok := b.(Keyword)
		return ok && av.Name == bv.Name
	case *List:
		bv, ok := b.(*List)
		if !ok || len(av.Items) != len(bv.Items) {
			return false
		}
		for i := range av.Items {
			if !Equal(av.Items[i], bv.Items[i]) {
				return false
			}
		}
		return true
	case *Vector:
		bv, ok := b.(*Vector)
		if !ok || len(av.Items) != len(bv.Items) {
			return false
		}
		for i := range av.Items {
			if !Equal(av.Items[i], bv.Items[i]) {
				return false
			}
		}
		return true
	case *HashMap:
		bv, ok := b.(*HashMap)
		if !ok || len(av.Keys) != len(bv.Keys) {
			return false
		}
		for i, k := range av.Keys {
			bVal := bv.Get(k)
			if !Equal(av.Vals[i], bVal) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

// ToFloat64 extracts a float64 from numeric types.
func ToFloat64(v Value) (float64, bool) {
	switch val := v.(type) {
	case Int:
		return float64(val.Val), true
	case Float:
		return val.Val, true
	default:
		return 0, false
	}
}

// ToInt64 extracts an int64 from numeric types.
func ToInt64(v Value) (int64, bool) {
	switch val := v.(type) {
	case Int:
		return val.Val, true
	case Float:
		return int64(val.Val), true
	default:
		return 0, false
	}
}
