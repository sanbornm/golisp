package eval

import (
	"fmt"
	"strings"

	"lispgo/pkg/env"
	"lispgo/pkg/types"
)

// InteropResolver is a function that resolves interop calls (e.g., "fmt/Println").
// Set by the interop package at init time to avoid circular imports.
var InteropResolver func(name string) (types.Value, bool)

// InteropMethodCaller handles (.Method obj args...) calls.
var InteropMethodCaller func(methodName string, obj types.Value, args []types.Value) (types.Value, error)

// InteropImporter loads a Go stdlib package by import path.
// Set by the interop package at init time.
var InteropImporter func(path string) error

// FuncCaller calls a Lisp function (Func or LispFunc) with given args.
// Set by the core package to allow interop to invoke Lisp callbacks.
var FuncCaller func(fn types.Value, args []types.Value) (types.Value, error)

// Eval evaluates a Value in an environment.
func Eval(ast types.Value, e *env.Env) (types.Value, error) {
	for {
		if ast == nil {
			return types.NIL, nil
		}

		// Macro expand before evaluation
		ast = macroExpand(ast, e)

		switch node := ast.(type) {
		case types.Symbol:
			return evalSymbol(node, e)
		case *types.List:
			if node.Count() == 0 {
				return node, nil
			}
			return evalList(node, e, &ast)
		case *types.Vector:
			return evalVector(node, e)
		case *types.HashMap:
			return evalHashMap(node, e)
		default:
			// Self-evaluating: Int, Float, String, Bool, Nil, Keyword, Func, etc.
			return ast, nil
		}
	}
}

func evalSymbol(sym types.Symbol, e *env.Env) (types.Value, error) {
	// Check for interop pkg/Func syntax
	if strings.Contains(sym.Name, "/") && InteropResolver != nil {
		if val, ok := InteropResolver(sym.Name); ok {
			return val, nil
		}
	}
	return e.Get(sym.Name)
}

func evalList(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	first := list.First()
	sym, isSym := first.(types.Symbol)

	if isSym {
		switch sym.Name {
		case "def":
			return evalDef(list, e)
		case "defn":
			return evalDefn(list, e)
		case "fn":
			return evalFn(list, e)
		case "let":
			return evalLet(list, e, tcoAST)
		case "if":
			return evalIf(list, e, tcoAST)
		case "do":
			return evalDo(list, e, tcoAST)
		case "cond":
			return evalCond(list, e, tcoAST)
		case "quote":
			if list.Count() < 2 {
				return types.NIL, nil
			}
			return list.Nth(1), nil
		case "quasiquote":
			if list.Count() < 2 {
				return types.NIL, nil
			}
			expanded := quasiquote(list.Nth(1))
			*tcoAST = expanded
			return Eval(expanded, e)
		case "defmacro":
			return evalDefMacro(list, e)
		case "macroexpand":
			if list.Count() < 2 {
				return types.NIL, nil
			}
			return macroExpand(list.Nth(1), e), nil
		case "try":
			return evalTryCatch(list, e)
		case "loop":
			return evalLoop(list, e)
		case "throw":
			return evalThrow(list, e)
		case "import":
			return evalImport(list, e)
		case "float":
			return evalFloat(list, e)
		case "int":
			return evalInt(list, e)
		}

		// Method call syntax: (.Method obj args...)
		if strings.HasPrefix(sym.Name, ".") && len(sym.Name) > 1 {
			return evalMethodCall(sym.Name[1:], list, e)
		}
	}

	// Normal function call
	return evalFuncCall(list, e, tcoAST)
}

func evalDef(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 3 {
		return nil, fmt.Errorf("def requires 2 arguments")
	}
	sym, ok := list.Nth(1).(types.Symbol)
	if !ok {
		return nil, fmt.Errorf("def first argument must be a symbol")
	}
	val, err := Eval(list.Nth(2), e)
	if err != nil {
		return nil, err
	}
	e.Set(sym.Name, val)
	return val, nil
}

func evalDefn(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 4 {
		return nil, fmt.Errorf("defn requires a name, params, and body")
	}
	sym, ok := list.Nth(1).(types.Symbol)
	if !ok {
		return nil, fmt.Errorf("defn first argument must be a symbol")
	}

	params, variadic, restParam, err := parseParams(list.Nth(2))
	if err != nil {
		return nil, err
	}

	body := list.Items[3:]
	fn := &types.LispFunc{
		Params:    params,
		Variadic:  variadic,
		RestParam: restParam,
		Body:      body,
		Env:       e,
		Name:      sym.Name,
	}
	e.Set(sym.Name, fn)
	return fn, nil
}

func evalFn(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 3 {
		return nil, fmt.Errorf("fn requires params and body")
	}

	params, variadic, restParam, err := parseParams(list.Nth(1))
	if err != nil {
		return nil, err
	}

	body := list.Items[2:]
	return &types.LispFunc{
		Params:    params,
		Variadic:  variadic,
		RestParam: restParam,
		Body:      body,
		Env:       e,
	}, nil
}

func parseParams(v types.Value) (params []string, variadic bool, restParam string, err error) {
	var paramVals []types.Value
	switch p := v.(type) {
	case *types.Vector:
		paramVals = p.Items
	case *types.List:
		paramVals = p.Items
	default:
		return nil, false, "", fmt.Errorf("params must be a vector or list")
	}

	for i, pv := range paramVals {
		sym, ok := pv.(types.Symbol)
		if !ok {
			return nil, false, "", fmt.Errorf("param must be a symbol, got %s", pv.Type())
		}
		if sym.Name == "&" {
			if i+1 >= len(paramVals) {
				return nil, false, "", fmt.Errorf("& must be followed by a parameter name")
			}
			restSym, ok := paramVals[i+1].(types.Symbol)
			if !ok {
				return nil, false, "", fmt.Errorf("& must be followed by a symbol")
			}
			return params, true, restSym.Name, nil
		}
		params = append(params, sym.Name)
	}
	return params, false, "", nil
}

func evalLet(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	if list.Count() < 3 {
		return nil, fmt.Errorf("let requires bindings and body")
	}

	letEnv := env.New(e)

	bindings, err := getBindings(list.Nth(1))
	if err != nil {
		return nil, err
	}

	if len(bindings)%2 != 0 {
		return nil, fmt.Errorf("let bindings must have even number of forms")
	}

	for i := 0; i < len(bindings); i += 2 {
		sym, ok := bindings[i].(types.Symbol)
		if !ok {
			return nil, fmt.Errorf("let binding name must be a symbol")
		}
		val, err := Eval(bindings[i+1], letEnv)
		if err != nil {
			return nil, err
		}
		letEnv.Set(sym.Name, val)
	}

	// Evaluate all body forms, TCO for the last one
	bodyForms := list.Items[2:]
	for i := 0; i < len(bodyForms)-1; i++ {
		_, err := Eval(bodyForms[i], letEnv)
		if err != nil {
			return nil, err
		}
	}

	// TCO: return to eval loop with last form
	*tcoAST = bodyForms[len(bodyForms)-1]
	return Eval(*tcoAST, letEnv)
}

func getBindings(v types.Value) ([]types.Value, error) {
	switch b := v.(type) {
	case *types.Vector:
		return b.Items, nil
	case *types.List:
		return b.Items, nil
	default:
		return nil, fmt.Errorf("bindings must be a vector or list")
	}
}

func evalIf(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	if list.Count() < 3 {
		return nil, fmt.Errorf("if requires at least a condition and then branch")
	}

	cond, err := Eval(list.Nth(1), e)
	if err != nil {
		return nil, err
	}

	if types.IsTruthy(cond) {
		*tcoAST = list.Nth(2)
		return Eval(*tcoAST, e)
	}

	if list.Count() >= 4 {
		*tcoAST = list.Nth(3)
		return Eval(*tcoAST, e)
	}
	return types.NIL, nil
}

func evalDo(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	if list.Count() < 2 {
		return types.NIL, nil
	}
	items := list.Items[1:]
	for i := 0; i < len(items)-1; i++ {
		_, err := Eval(items[i], e)
		if err != nil {
			return nil, err
		}
	}
	last := items[len(items)-1]
	*tcoAST = last
	return Eval(last, e)
}

func evalCond(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	items := list.Items[1:]
	if len(items)%2 != 0 {
		return nil, fmt.Errorf("cond requires even number of forms")
	}
	for i := 0; i < len(items); i += 2 {
		// :else is always truthy
		cond, err := Eval(items[i], e)
		if err != nil {
			return nil, err
		}
		if types.IsTruthy(cond) {
			*tcoAST = items[i+1]
			return Eval(items[i+1], e)
		}
	}
	return types.NIL, nil
}

func evalDefMacro(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 4 {
		return nil, fmt.Errorf("defmacro requires name, params, and body")
	}
	sym, ok := list.Nth(1).(types.Symbol)
	if !ok {
		return nil, fmt.Errorf("defmacro first argument must be a symbol")
	}

	params, variadic, restParam, err := parseParams(list.Nth(2))
	if err != nil {
		return nil, err
	}

	body := list.Items[3:]
	fn := &types.LispFunc{
		Params:    params,
		Variadic:  variadic,
		RestParam: restParam,
		Body:      body,
		Env:       e,
		IsMacro:   true,
		Name:      sym.Name,
	}
	e.Set(sym.Name, fn)
	return fn, nil
}

func isMacroCall(ast types.Value, e *env.Env) (*types.LispFunc, bool) {
	list, ok := ast.(*types.List)
	if !ok || list.Count() == 0 {
		return nil, false
	}
	sym, ok := list.First().(types.Symbol)
	if !ok {
		return nil, false
	}
	val, err := e.Get(sym.Name)
	if err != nil {
		return nil, false
	}
	fn, ok := val.(*types.LispFunc)
	if !ok || !fn.IsMacro {
		return nil, false
	}
	return fn, true
}

func macroExpand(ast types.Value, e *env.Env) types.Value {
	for {
		fn, ok := isMacroCall(ast, e)
		if !ok {
			return ast
		}
		list := ast.(*types.List)
		args := list.Items[1:]

		fnEnv := bindFuncArgs(fn, args, fn.Env.(*env.Env))

		var result types.Value
		var err error
		for _, bodyForm := range fn.Body {
			result, err = Eval(bodyForm, fnEnv)
			if err != nil {
				return ast
			}
		}
		ast = result
	}
}

func bindFuncArgs(fn *types.LispFunc, args []types.Value, parentEnv *env.Env) *env.Env {
	fnEnv := env.New(parentEnv)
	for i, p := range fn.Params {
		if i < len(args) {
			fnEnv.Set(p, args[i])
		} else {
			fnEnv.Set(p, types.NIL)
		}
	}
	if fn.Variadic {
		rest := make([]types.Value, 0)
		if len(fn.Params) < len(args) {
			rest = args[len(fn.Params):]
		}
		fnEnv.Set(fn.RestParam, types.NewList(rest...))
	}
	return fnEnv
}

func evalTryCatch(list *types.List, e *env.Env) (result types.Value, retErr error) {
	if list.Count() < 2 {
		return types.NIL, nil
	}

	// Find catch clause
	var tryBody []types.Value
	var catchSym string
	var catchBody []types.Value

	for i := 1; i < list.Count(); i++ {
		item := list.Nth(i)
		if catchList, ok := item.(*types.List); ok && catchList.Count() >= 3 {
			if sym, ok := catchList.First().(types.Symbol); ok && sym.Name == "catch" {
				if errSym, ok := catchList.Nth(1).(types.Symbol); ok {
					catchSym = errSym.Name
					catchBody = catchList.Items[2:]
				}
				continue
			}
		}
		tryBody = append(tryBody, item)
	}

	// Execute try body
	defer func() {
		if r := recover(); r != nil {
			if len(catchBody) > 0 {
				catchEnv := env.New(e)
				switch err := r.(type) {
				case *types.LispError:
					catchEnv.Set(catchSym, types.String{Val: err.Message})
				case string:
					catchEnv.Set(catchSym, types.String{Val: err})
				default:
					catchEnv.Set(catchSym, types.String{Val: fmt.Sprintf("%v", err)})
				}
				for _, form := range catchBody {
					result, retErr = Eval(form, catchEnv)
					if retErr != nil {
						return
					}
				}
			} else {
				result = types.NIL
				retErr = nil
			}
		}
	}()

	for _, form := range tryBody {
		result, retErr = Eval(form, e)
		if retErr != nil {
			if len(catchBody) > 0 {
				catchEnv := env.New(e)
				catchEnv.Set(catchSym, types.String{Val: retErr.Error()})
				for _, form := range catchBody {
					result, retErr = Eval(form, catchEnv)
					if retErr != nil {
						return
					}
				}
				return result, nil
			}
			return
		}
	}
	return result, retErr
}

func evalThrow(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 2 {
		return nil, fmt.Errorf("throw requires an argument")
	}
	val, err := Eval(list.Nth(1), e)
	if err != nil {
		return nil, err
	}
	switch v := val.(type) {
	case types.String:
		panic(&types.LispError{Message: v.Val})
	default:
		panic(&types.LispError{Message: v.String()})
	}
}

func evalLoop(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 3 {
		return nil, fmt.Errorf("loop requires bindings and body")
	}

	bindings, err := getBindings(list.Nth(1))
	if err != nil {
		return nil, err
	}
	if len(bindings)%2 != 0 {
		return nil, fmt.Errorf("loop bindings must have even number of forms")
	}

	loopEnv := env.New(e)
	var bindNames []string
	for i := 0; i < len(bindings); i += 2 {
		sym, ok := bindings[i].(types.Symbol)
		if !ok {
			return nil, fmt.Errorf("loop binding name must be a symbol")
		}
		val, err := Eval(bindings[i+1], loopEnv)
		if err != nil {
			return nil, err
		}
		loopEnv.Set(sym.Name, val)
		bindNames = append(bindNames, sym.Name)
	}

	body := list.Items[2:]

	for {
		var result types.Value
		var recurArgs []types.Value

		func() {
			defer func() {
				if r := recover(); r != nil {
					if recur, ok := r.(types.RecurSignal); ok {
						recurArgs = recur.Args
					} else {
						panic(r) // re-panic non-recur panics
					}
				}
			}()

			for _, form := range body {
				result, err = Eval(form, loopEnv)
				if err != nil {
					return
				}
			}
		}()

		if err != nil {
			return nil, err
		}

		if recurArgs != nil {
			// Rebind loop variables and iterate
			for i, name := range bindNames {
				if i < len(recurArgs) {
					loopEnv.Set(name, recurArgs[i])
				}
			}
			recurArgs = nil
			continue
		}

		return result, nil
	}
}

func evalImport(list *types.List, e *env.Env) (types.Value, error) {
	if InteropImporter == nil {
		return nil, fmt.Errorf("import: interop not available")
	}
	for i := 1; i < list.Count(); i++ {
		arg, err := Eval(list.Nth(i), e)
		if err != nil {
			return nil, err
		}
		s, ok := arg.(types.String)
		if !ok {
			return nil, fmt.Errorf("import: arguments must be strings, got %s", arg.Type())
		}
		if err := InteropImporter(s.Val); err != nil {
			return nil, fmt.Errorf("import: %v", err)
		}
	}
	return types.NIL, nil
}

func evalFloat(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 2 {
		return nil, fmt.Errorf("float requires an argument")
	}
	val, err := Eval(list.Nth(1), e)
	if err != nil {
		return nil, err
	}
	f, ok := types.ToFloat64(val)
	if !ok {
		return nil, fmt.Errorf("cannot convert %s to float", val.Type())
	}
	return types.Float{Val: f}, nil
}

func evalInt(list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 2 {
		return nil, fmt.Errorf("int requires an argument")
	}
	val, err := Eval(list.Nth(1), e)
	if err != nil {
		return nil, err
	}
	i, ok := types.ToInt64(val)
	if !ok {
		return nil, fmt.Errorf("cannot convert %s to int", val.Type())
	}
	return types.Int{Val: i}, nil
}

func evalMethodCall(methodName string, list *types.List, e *env.Env) (types.Value, error) {
	if list.Count() < 2 {
		return nil, fmt.Errorf("method call requires an object")
	}
	obj, err := Eval(list.Nth(1), e)
	if err != nil {
		return nil, err
	}

	var args []types.Value
	for i := 2; i < list.Count(); i++ {
		arg, err := Eval(list.Nth(i), e)
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}

	if InteropMethodCaller != nil {
		return InteropMethodCaller(methodName, obj, args)
	}
	return nil, fmt.Errorf("interop not available")
}

func evalFuncCall(list *types.List, e *env.Env, tcoAST *types.Value) (types.Value, error) {
	// Evaluate all elements
	evaledItems := make([]types.Value, list.Count())
	for i := 0; i < list.Count(); i++ {
		val, err := Eval(list.Nth(i), e)
		if err != nil {
			return nil, err
		}
		evaledItems[i] = val
	}

	fn := evaledItems[0]
	args := evaledItems[1:]

	switch f := fn.(type) {
	case *types.Func:
		return f.Fn(args)
	case *types.LispFunc:
		fnEnv := bindFuncArgs(f, args, f.Env.(*env.Env))
		// Evaluate all but last body form
		for i := 0; i < len(f.Body)-1; i++ {
			_, err := Eval(f.Body[i], fnEnv)
			if err != nil {
				return nil, err
			}
		}
		// TCO for last body form
		last := f.Body[len(f.Body)-1]
		return Eval(last, fnEnv)
	case *types.HashMap:
		// Maps as functions: ({:a 1} :a) => 1
		if len(args) >= 1 {
			return f.Get(args[0]), nil
		}
		return types.NIL, nil
	case types.Keyword:
		// Keywords as functions: (:a {:a 1}) => 1
		if len(args) >= 1 {
			if m, ok := args[0].(*types.HashMap); ok {
				return m.Get(f), nil
			}
		}
		return types.NIL, nil
	default:
		return nil, fmt.Errorf("'%s' is not callable (type: %s)", fn.String(), fn.Type())
	}
}

// quasiquote processes quasiquoted forms.
func quasiquote(ast types.Value) types.Value {
	switch node := ast.(type) {
	case *types.List:
		if node.Count() == 2 {
			if sym, ok := node.First().(types.Symbol); ok && sym.Name == "unquote" {
				return node.Nth(1)
			}
		}
		return quasiquoteList(node.Items)
	case *types.Vector:
		return types.NewList(
			types.Symbol{Name: "vec"},
			quasiquoteList(node.Items),
		)
	case types.Symbol, *types.HashMap:
		return types.NewList(types.Symbol{Name: "quote"}, ast)
	default:
		return ast
	}
}

func quasiquoteList(items []types.Value) types.Value {
	result := types.NewList()
	for i := len(items) - 1; i >= 0; i-- {
		elt := items[i]
		if list, ok := elt.(*types.List); ok && list.Count() == 2 {
			if sym, ok := list.First().(types.Symbol); ok && sym.Name == "splice-unquote" {
				result = types.NewList(
					types.Symbol{Name: "concat"},
					list.Nth(1),
					result,
				)
				continue
			}
		}
		result = types.NewList(
			types.Symbol{Name: "cons"},
			quasiquote(elt),
			result,
		)
	}
	return result
}

func evalVector(vec *types.Vector, e *env.Env) (types.Value, error) {
	items := make([]types.Value, len(vec.Items))
	for i, v := range vec.Items {
		val, err := Eval(v, e)
		if err != nil {
			return nil, err
		}
		items[i] = val
	}
	return types.NewVector(items...), nil
}

func evalHashMap(hm *types.HashMap, e *env.Env) (types.Value, error) {
	result := types.NewHashMap()
	for i := range hm.Keys {
		key, err := Eval(hm.Keys[i], e)
		if err != nil {
			return nil, err
		}
		val, err := Eval(hm.Vals[i], e)
		if err != nil {
			return nil, err
		}
		result = result.Set(key, val)
	}
	return result, nil
}
