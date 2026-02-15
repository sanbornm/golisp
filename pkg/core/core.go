package core

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"lispgo/pkg/env"
	"lispgo/pkg/eval"
	"lispgo/pkg/reader"
	"lispgo/pkg/types"
)

// PrintWriter is the output destination for println/prn.
// Defaults to stdout but can be redirected (e.g. to stderr when running as MCP server).
var PrintWriter io.Writer = os.Stdout

// LoadCore registers all built-in functions into the given environment.
func LoadCore(e *env.Env) {
	// Wire up FuncCaller so interop can call Lisp functions as Go callbacks
	eval.FuncCaller = callFn
	// Arithmetic
	e.Set("+", makeArith("+"))
	e.Set("-", makeArith("-"))
	e.Set("*", makeArith("*"))
	e.Set("/", makeArith("/"))
	e.Set("mod", &types.Func{Name: "mod", Fn: fnMod})

	// Comparison
	e.Set("=", &types.Func{Name: "=", Fn: fnEqual})
	e.Set("<", makeCmp("<"))
	e.Set(">", makeCmp(">"))
	e.Set("<=", makeCmp("<="))
	e.Set(">=", makeCmp(">="))

	// Logic
	e.Set("not", &types.Func{Name: "not", Fn: fnNot})

	// List operations
	e.Set("list", &types.Func{Name: "list", Fn: fnList})
	e.Set("cons", &types.Func{Name: "cons", Fn: fnCons})
	e.Set("first", &types.Func{Name: "first", Fn: fnFirst})
	e.Set("rest", &types.Func{Name: "rest", Fn: fnRest})
	e.Set("nth", &types.Func{Name: "nth", Fn: fnNth})
	e.Set("count", &types.Func{Name: "count", Fn: fnCount})
	e.Set("empty?", &types.Func{Name: "empty?", Fn: fnEmpty})
	e.Set("conj", &types.Func{Name: "conj", Fn: fnConj})
	e.Set("concat", &types.Func{Name: "concat", Fn: fnConcat})
	e.Set("vec", &types.Func{Name: "vec", Fn: fnVec})

	// Higher-order
	e.Set("map", &types.Func{Name: "map", Fn: fnMap})
	e.Set("filter", &types.Func{Name: "filter", Fn: fnFilter})
	e.Set("reduce", &types.Func{Name: "reduce", Fn: fnReduce})
	e.Set("apply", &types.Func{Name: "apply", Fn: fnApply})

	// Type predicates
	e.Set("nil?", makePred("nil"))
	e.Set("list?", makePred("list"))
	e.Set("vector?", makePred("vector"))
	e.Set("map?", makePred("map"))
	e.Set("keyword?", makePred("keyword"))
	e.Set("string?", makePred("string"))
	e.Set("number?", &types.Func{Name: "number?", Fn: fnIsNumber})
	e.Set("fn?", &types.Func{Name: "fn?", Fn: fnIsFn})
	e.Set("symbol?", makePred("symbol"))
	e.Set("sequential?", &types.Func{Name: "sequential?", Fn: fnIsSequential})

	// String
	e.Set("str", &types.Func{Name: "str", Fn: fnStr})
	e.Set("println", &types.Func{Name: "println", Fn: fnPrintln})
	e.Set("prn", &types.Func{Name: "prn", Fn: fnPrn})
	e.Set("read-string", &types.Func{Name: "read-string", Fn: fnReadString})
	e.Set("pr-str", &types.Func{Name: "pr-str", Fn: fnPrStr})

	// Collections
	e.Set("assoc", &types.Func{Name: "assoc", Fn: fnAssoc})
	e.Set("dissoc", &types.Func{Name: "dissoc", Fn: fnDissoc})
	e.Set("get", &types.Func{Name: "get", Fn: fnGet})
	e.Set("keys", &types.Func{Name: "keys", Fn: fnKeys})
	e.Set("vals", &types.Func{Name: "vals", Fn: fnVals})
	e.Set("contains?", &types.Func{Name: "contains?", Fn: fnContains})
	e.Set("merge", &types.Func{Name: "merge", Fn: fnMerge})
	e.Set("hash-map", &types.Func{Name: "hash-map", Fn: fnHashMap})

	// Atoms
	e.Set("atom", &types.Func{Name: "atom", Fn: fnAtom})
	e.Set("deref", &types.Func{Name: "deref", Fn: fnDeref})
	e.Set("reset!", &types.Func{Name: "reset!", Fn: fnReset})
	e.Set("swap!", &types.Func{Name: "swap!", Fn: fnSwap})

	// Misc
	e.Set("type", &types.Func{Name: "type", Fn: fnType})
	e.Set("eval", &types.Func{Name: "eval", Fn: func(args []types.Value) (types.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("eval requires an argument")
		}
		return eval.Eval(args[0], e)
	}})
	e.Set("recur", &types.Func{Name: "recur", Fn: fnRecur})
	e.Set("range", &types.Func{Name: "range", Fn: fnRange})
	e.Set("into", &types.Func{Name: "into", Fn: fnInto})
	e.Set("seq", &types.Func{Name: "seq", Fn: fnSeq})

	// Concurrency
	e.Set("go", &types.Func{Name: "go", Fn: func(args []types.Value) (types.Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("go requires 1 argument (a function)")
		}
		fn := args[0]
		go func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Fprintf(os.Stderr, "goroutine panic: %v\n", r)
				}
			}()
			callFn(fn, nil)
		}()
		return types.NIL, nil
	}})
	e.Set("sleep", &types.Func{Name: "sleep", Fn: fnSleep})
}

// --- Arithmetic ---

func makeArith(op string) *types.Func {
	return &types.Func{Name: op, Fn: func(args []types.Value) (types.Value, error) {
		if len(args) == 0 {
			switch op {
			case "+":
				return types.Int{Val: 0}, nil
			case "*":
				return types.Int{Val: 1}, nil
			default:
				return nil, fmt.Errorf("%s requires at least 1 argument", op)
			}
		}

		// Check if any arg is float
		isFloat := false
		for _, a := range args {
			if _, ok := a.(types.Float); ok {
				isFloat = true
				break
			}
		}

		if isFloat {
			result, ok := types.ToFloat64(args[0])
			if !ok {
				return nil, fmt.Errorf("%s: expected number, got %s", op, args[0].Type())
			}
			for _, a := range args[1:] {
				v, ok := types.ToFloat64(a)
				if !ok {
					return nil, fmt.Errorf("%s: expected number, got %s", op, a.Type())
				}
				switch op {
				case "+":
					result += v
				case "-":
					result -= v
				case "*":
					result *= v
				case "/":
					if v == 0 {
						return nil, fmt.Errorf("division by zero")
					}
					result /= v
				}
			}
			return types.Float{Val: result}, nil
		}

		result, ok := types.ToInt64(args[0])
		if !ok {
			return nil, fmt.Errorf("%s: expected number, got %s", op, args[0].Type())
		}
		if len(args) == 1 && op == "-" {
			return types.Int{Val: -result}, nil
		}
		for _, a := range args[1:] {
			v, ok := types.ToInt64(a)
			if !ok {
				return nil, fmt.Errorf("%s: expected number, got %s", op, a.Type())
			}
			switch op {
			case "+":
				result += v
			case "-":
				result -= v
			case "*":
				result *= v
			case "/":
				if v == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				result /= v
			}
		}
		return types.Int{Val: result}, nil
	}}
}

func fnMod(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("mod requires 2 arguments")
	}
	a, ok := types.ToInt64(args[0])
	if !ok {
		return nil, fmt.Errorf("mod: expected integer")
	}
	b, ok := types.ToInt64(args[1])
	if !ok {
		return nil, fmt.Errorf("mod: expected integer")
	}
	if b == 0 {
		return nil, fmt.Errorf("mod: division by zero")
	}
	return types.Int{Val: a % b}, nil
}

// --- Comparison ---

func fnEqual(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("= requires at least 2 arguments")
	}
	for i := 1; i < len(args); i++ {
		if !types.Equal(args[0], args[i]) {
			return types.FALSE, nil
		}
	}
	return types.TRUE, nil
}

func makeCmp(op string) *types.Func {
	return &types.Func{Name: op, Fn: func(args []types.Value) (types.Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("%s requires at least 2 arguments", op)
		}
		for i := 0; i < len(args)-1; i++ {
			a, ok1 := types.ToFloat64(args[i])
			b, ok2 := types.ToFloat64(args[i+1])
			if !ok1 || !ok2 {
				return nil, fmt.Errorf("%s: expected numbers", op)
			}
			var cmp bool
			switch op {
			case "<":
				cmp = a < b
			case ">":
				cmp = a > b
			case "<=":
				cmp = a <= b
			case ">=":
				cmp = a >= b
			}
			if !cmp {
				return types.FALSE, nil
			}
		}
		return types.TRUE, nil
	}}
}

func fnNot(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("not requires 1 argument")
	}
	if types.IsTruthy(args[0]) {
		return types.FALSE, nil
	}
	return types.TRUE, nil
}

// --- List operations ---

func fnList(args []types.Value) (types.Value, error) {
	return types.NewList(args...), nil
}

func fnCons(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("cons requires 2 arguments")
	}
	items := []types.Value{args[0]}
	switch seq := args[1].(type) {
	case *types.List:
		items = append(items, seq.Items...)
	case *types.Vector:
		items = append(items, seq.Items...)
	case types.Nil:
		// cons onto nil gives a list with one element
	default:
		return nil, fmt.Errorf("cons: second argument must be a sequence, got %s", args[1].Type())
	}
	return types.NewList(items...), nil
}

func fnFirst(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("first requires 1 argument")
	}
	switch seq := args[0].(type) {
	case *types.List:
		return seq.First(), nil
	case *types.Vector:
		if len(seq.Items) == 0 {
			return types.NIL, nil
		}
		return seq.Items[0], nil
	case types.Nil:
		return types.NIL, nil
	default:
		return nil, fmt.Errorf("first: expected sequence, got %s", args[0].Type())
	}
}

func fnRest(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("rest requires 1 argument")
	}
	switch seq := args[0].(type) {
	case *types.List:
		return seq.Rest(), nil
	case *types.Vector:
		if len(seq.Items) <= 1 {
			return types.NewList(), nil
		}
		return types.NewList(seq.Items[1:]...), nil
	case types.Nil:
		return types.NewList(), nil
	default:
		return nil, fmt.Errorf("rest: expected sequence, got %s", args[0].Type())
	}
}

func fnNth(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("nth requires 2 arguments")
	}
	idx, ok := types.ToInt64(args[1])
	if !ok {
		return nil, fmt.Errorf("nth: index must be a number")
	}
	switch seq := args[0].(type) {
	case *types.List:
		if int(idx) >= len(seq.Items) || idx < 0 {
			return nil, fmt.Errorf("nth: index %d out of bounds", idx)
		}
		return seq.Items[idx], nil
	case *types.Vector:
		if int(idx) >= len(seq.Items) || idx < 0 {
			return nil, fmt.Errorf("nth: index %d out of bounds", idx)
		}
		return seq.Items[idx], nil
	default:
		return nil, fmt.Errorf("nth: expected sequence, got %s", args[0].Type())
	}
}

func fnCount(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("count requires 1 argument")
	}
	switch seq := args[0].(type) {
	case *types.List:
		return types.Int{Val: int64(seq.Count())}, nil
	case *types.Vector:
		return types.Int{Val: int64(len(seq.Items))}, nil
	case *types.HashMap:
		return types.Int{Val: int64(len(seq.Keys))}, nil
	case types.String:
		return types.Int{Val: int64(len(seq.Val))}, nil
	case types.Nil:
		return types.Int{Val: 0}, nil
	default:
		return nil, fmt.Errorf("count: expected sequence, got %s", args[0].Type())
	}
}

func fnEmpty(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("empty? requires 1 argument")
	}
	switch seq := args[0].(type) {
	case *types.List:
		return boolVal(seq.Count() == 0), nil
	case *types.Vector:
		return boolVal(len(seq.Items) == 0), nil
	case *types.HashMap:
		return boolVal(len(seq.Keys) == 0), nil
	case types.String:
		return boolVal(len(seq.Val) == 0), nil
	case types.Nil:
		return types.TRUE, nil
	default:
		return types.FALSE, nil
	}
}

func fnConj(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("conj requires at least 2 arguments")
	}
	switch seq := args[0].(type) {
	case *types.List:
		// conj on list prepends
		items := make([]types.Value, 0, len(args)-1+len(seq.Items))
		for i := len(args) - 1; i >= 1; i-- {
			items = append(items, args[i])
		}
		items = append(items, seq.Items...)
		return types.NewList(items...), nil
	case *types.Vector:
		// conj on vector appends
		items := make([]types.Value, len(seq.Items))
		copy(items, seq.Items)
		items = append(items, args[1:]...)
		return types.NewVector(items...), nil
	default:
		return nil, fmt.Errorf("conj: expected list or vector, got %s", args[0].Type())
	}
}

func fnConcat(args []types.Value) (types.Value, error) {
	var items []types.Value
	for _, a := range args {
		switch seq := a.(type) {
		case *types.List:
			items = append(items, seq.Items...)
		case *types.Vector:
			items = append(items, seq.Items...)
		case types.Nil:
			// skip
		default:
			return nil, fmt.Errorf("concat: expected sequence, got %s", a.Type())
		}
	}
	return types.NewList(items...), nil
}

func fnVec(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("vec requires 1 argument")
	}
	switch seq := args[0].(type) {
	case *types.Vector:
		return seq, nil
	case *types.List:
		return types.NewVector(seq.Items...), nil
	case types.Nil:
		return types.NewVector(), nil
	default:
		return nil, fmt.Errorf("vec: expected sequence, got %s", args[0].Type())
	}
}

// --- Higher-order ---

func callFn(fn types.Value, args []types.Value) (types.Value, error) {
	switch f := fn.(type) {
	case *types.Func:
		return f.Fn(args)
	case *types.LispFunc:
		fnEnv := env.New(f.Env.(*env.Env))
		for i, p := range f.Params {
			if i < len(args) {
				fnEnv.Set(p, args[i])
			} else {
				fnEnv.Set(p, types.NIL)
			}
		}
		if f.Variadic {
			rest := make([]types.Value, 0)
			if len(f.Params) < len(args) {
				rest = args[len(f.Params):]
			}
			fnEnv.Set(f.RestParam, types.NewList(rest...))
		}
		var result types.Value
		var err error
		for _, bodyForm := range f.Body {
			result, err = eval.Eval(bodyForm, fnEnv)
			if err != nil {
				return nil, err
			}
		}
		return result, nil
	default:
		return nil, fmt.Errorf("expected function, got %s", fn.Type())
	}
}

func toSeq(v types.Value) ([]types.Value, error) {
	switch seq := v.(type) {
	case *types.List:
		return seq.Items, nil
	case *types.Vector:
		return seq.Items, nil
	case types.Nil:
		return nil, nil
	default:
		return nil, fmt.Errorf("expected sequence, got %s", v.Type())
	}
}

func fnMap(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("map requires 2 arguments")
	}
	items, err := toSeq(args[1])
	if err != nil {
		return nil, err
	}
	result := make([]types.Value, len(items))
	for i, item := range items {
		val, err := callFn(args[0], []types.Value{item})
		if err != nil {
			return nil, err
		}
		result[i] = val
	}
	return types.NewList(result...), nil
}

func fnFilter(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("filter requires 2 arguments")
	}
	items, err := toSeq(args[1])
	if err != nil {
		return nil, err
	}
	var result []types.Value
	for _, item := range items {
		val, err := callFn(args[0], []types.Value{item})
		if err != nil {
			return nil, err
		}
		if types.IsTruthy(val) {
			result = append(result, item)
		}
	}
	return types.NewList(result...), nil
}

func fnReduce(args []types.Value) (types.Value, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, fmt.Errorf("reduce requires 2 or 3 arguments")
	}
	var acc types.Value
	var items []types.Value
	var err error

	if len(args) == 3 {
		acc = args[1]
		items, err = toSeq(args[2])
	} else {
		items, err = toSeq(args[1])
		if len(items) == 0 {
			return nil, fmt.Errorf("reduce: empty collection with no initial value")
		}
		acc = items[0]
		items = items[1:]
	}
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		acc, err = callFn(args[0], []types.Value{acc, item})
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func fnApply(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("apply requires at least 2 arguments")
	}
	fn := args[0]

	// Collect all args except fn and last; the last must be a sequence
	var callArgs []types.Value
	for i := 1; i < len(args)-1; i++ {
		callArgs = append(callArgs, args[i])
	}

	lastItems, err := toSeq(args[len(args)-1])
	if err != nil {
		return nil, err
	}
	callArgs = append(callArgs, lastItems...)

	return callFn(fn, callArgs)
}

// --- Type predicates ---

func makePred(typeName string) *types.Func {
	return &types.Func{Name: typeName + "?", Fn: func(args []types.Value) (types.Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("%s? requires 1 argument", typeName)
		}
		return boolVal(args[0].Type() == typeName), nil
	}}
}

func fnIsNumber(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("number? requires 1 argument")
	}
	t := args[0].Type()
	return boolVal(t == "int" || t == "float"), nil
}

func fnIsFn(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("fn? requires 1 argument")
	}
	t := args[0].Type()
	return boolVal(t == "function"), nil
}

func fnIsSequential(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("sequential? requires 1 argument")
	}
	t := args[0].Type()
	return boolVal(t == "list" || t == "vector"), nil
}

// --- String ---

func fnStr(args []types.Value) (types.Value, error) {
	var parts []string
	for _, a := range args {
		switch v := a.(type) {
		case types.String:
			parts = append(parts, v.Val) // raw string, no quotes
		case types.Nil:
			// str skips nil
		default:
			parts = append(parts, v.String())
		}
	}
	return types.String{Val: strings.Join(parts, "")}, nil
}

func fnPrintln(args []types.Value) (types.Value, error) {
	parts := make([]string, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case types.String:
			parts[i] = v.Val
		default:
			parts[i] = v.String()
		}
	}
	fmt.Fprintln(PrintWriter, strings.Join(parts, " "))
	return types.NIL, nil
}

func fnPrn(args []types.Value) (types.Value, error) {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	fmt.Fprintln(PrintWriter, strings.Join(parts, " "))
	return types.NIL, nil
}

func fnPrStr(args []types.Value) (types.Value, error) {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	return types.String{Val: strings.Join(parts, " ")}, nil
}

func fnReadString(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("read-string requires 1 argument")
	}
	s, ok := args[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("read-string: expected string")
	}
	return reader.ReadStr(s.Val)
}

// --- Collections ---

func fnAssoc(args []types.Value) (types.Value, error) {
	if len(args) < 3 || len(args)%2 != 1 {
		return nil, fmt.Errorf("assoc requires a map and key-value pairs")
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("assoc: first argument must be a map")
	}
	result := &types.HashMap{
		Keys: make([]types.Value, len(m.Keys)),
		Vals: make([]types.Value, len(m.Vals)),
	}
	copy(result.Keys, m.Keys)
	copy(result.Vals, m.Vals)
	for i := 1; i < len(args); i += 2 {
		result = result.Set(args[i], args[i+1])
	}
	return result, nil
}

func fnDissoc(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("dissoc requires at least 2 arguments")
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("dissoc: first argument must be a map")
	}
	result := m
	for _, key := range args[1:] {
		result = result.Remove(key)
	}
	return result, nil
}

func fnGet(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("get requires 2 arguments")
	}
	if _, ok := args[0].(types.Nil); ok {
		return types.NIL, nil
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("get: first argument must be a map, got %s", args[0].Type())
	}
	return m.Get(args[1]), nil
}

func fnKeys(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("keys requires 1 argument")
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("keys: expected map")
	}
	items := make([]types.Value, len(m.Keys))
	copy(items, m.Keys)
	return types.NewList(items...), nil
}

func fnVals(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("vals requires 1 argument")
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("vals: expected map")
	}
	items := make([]types.Value, len(m.Vals))
	copy(items, m.Vals)
	return types.NewList(items...), nil
}

func fnContains(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("contains? requires 2 arguments")
	}
	m, ok := args[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("contains?: expected map")
	}
	return boolVal(m.Contains(args[1])), nil
}

func fnMerge(args []types.Value) (types.Value, error) {
	result := types.NewHashMap()
	for _, a := range args {
		m, ok := a.(*types.HashMap)
		if !ok {
			return nil, fmt.Errorf("merge: expected maps")
		}
		for i := range m.Keys {
			result = result.Set(m.Keys[i], m.Vals[i])
		}
	}
	return result, nil
}

func fnHashMap(args []types.Value) (types.Value, error) {
	if len(args)%2 != 0 {
		return nil, fmt.Errorf("hash-map requires even number of arguments")
	}
	m := types.NewHashMap()
	for i := 0; i < len(args); i += 2 {
		m = m.Set(args[i], args[i+1])
	}
	return m, nil
}

// --- Atoms ---

func fnAtom(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("atom requires 1 argument")
	}
	return &types.Atom{Val: args[0]}, nil
}

func fnDeref(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("deref requires 1 argument")
	}
	a, ok := args[0].(*types.Atom)
	if !ok {
		return nil, fmt.Errorf("deref: expected atom")
	}
	return a.Val, nil
}

func fnReset(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("reset! requires 2 arguments")
	}
	a, ok := args[0].(*types.Atom)
	if !ok {
		return nil, fmt.Errorf("reset!: expected atom")
	}
	a.Val = args[1]
	return args[1], nil
}

func fnSwap(args []types.Value) (types.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("swap! requires at least 2 arguments")
	}
	a, ok := args[0].(*types.Atom)
	if !ok {
		return nil, fmt.Errorf("swap!: expected atom")
	}
	fnArgs := []types.Value{a.Val}
	fnArgs = append(fnArgs, args[2:]...)
	result, err := callFn(args[1], fnArgs)
	if err != nil {
		return nil, err
	}
	a.Val = result
	return result, nil
}

// --- Misc ---

func fnType(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("type requires 1 argument")
	}
	return types.String{Val: args[0].Type()}, nil
}

func fnRecur(args []types.Value) (types.Value, error) {
	panic(types.RecurSignal{Args: args})
}

func fnRange(args []types.Value) (types.Value, error) {
	var start, end, step int64
	switch len(args) {
	case 1:
		e, ok := types.ToInt64(args[0])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		start, end, step = 0, e, 1
	case 2:
		s, ok := types.ToInt64(args[0])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		e, ok := types.ToInt64(args[1])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		start, end, step = s, e, 1
	case 3:
		s, ok := types.ToInt64(args[0])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		e, ok := types.ToInt64(args[1])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		st, ok := types.ToInt64(args[2])
		if !ok {
			return nil, fmt.Errorf("range: expected number")
		}
		start, end, step = s, e, st
	default:
		return nil, fmt.Errorf("range requires 1-3 arguments")
	}
	if step == 0 {
		return nil, fmt.Errorf("range: step cannot be zero")
	}
	var items []types.Value
	if step > 0 {
		for i := start; i < end; i += step {
			items = append(items, types.Int{Val: i})
		}
	} else {
		for i := start; i > end; i += step {
			items = append(items, types.Int{Val: i})
		}
	}
	return types.NewList(items...), nil
}

func fnInto(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("into requires 2 arguments")
	}
	items, err := toSeq(args[1])
	if err != nil {
		return nil, err
	}
	switch target := args[0].(type) {
	case *types.Vector:
		newItems := make([]types.Value, len(target.Items))
		copy(newItems, target.Items)
		newItems = append(newItems, items...)
		return types.NewVector(newItems...), nil
	case *types.List:
		newItems := make([]types.Value, len(target.Items))
		copy(newItems, target.Items)
		newItems = append(newItems, items...)
		return types.NewList(newItems...), nil
	default:
		return nil, fmt.Errorf("into: first arg must be a collection")
	}
}

func fnSeq(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("seq requires 1 argument")
	}
	switch v := args[0].(type) {
	case *types.List:
		if len(v.Items) == 0 {
			return types.NIL, nil
		}
		return v, nil
	case *types.Vector:
		if len(v.Items) == 0 {
			return types.NIL, nil
		}
		return types.NewList(v.Items...), nil
	case types.String:
		if len(v.Val) == 0 {
			return types.NIL, nil
		}
		items := make([]types.Value, len(v.Val))
		for i, ch := range v.Val {
			items[i] = types.String{Val: string(ch)}
		}
		return types.NewList(items...), nil
	case types.Nil:
		return types.NIL, nil
	default:
		return nil, fmt.Errorf("seq: expected sequence, got %s", args[0].Type())
	}
}

func fnSleep(args []types.Value) (types.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("sleep requires 1 argument (milliseconds)")
	}
	ms, ok := types.ToInt64(args[0])
	if !ok {
		return nil, fmt.Errorf("sleep: expected number of milliseconds")
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
	return types.NIL, nil
}

func boolVal(b bool) types.Value {
	if b {
		return types.TRUE
	}
	return types.FALSE
}
