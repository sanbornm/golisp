package interop

import (
	"fmt"
	"reflect"

	"lispgo/pkg/eval"
	"lispgo/pkg/types"
)

var errorType = reflect.TypeOf((*error)(nil)).Elem()

// LispToGo converts a Lisp value to a Go value suitable for reflection calls.
func LispToGo(v types.Value, targetType reflect.Type) (reflect.Value, error) {
	switch val := v.(type) {
	case types.Int:
		return convertInt(val.Val, targetType)
	case types.Float:
		return convertFloat(val.Val, targetType)
	case types.String:
		if targetType != nil && targetType.Kind() == reflect.Slice && targetType.Elem().Kind() == reflect.Uint8 {
			return reflect.ValueOf([]byte(val.Val)), nil
		}
		return reflect.ValueOf(val.Val), nil
	case types.Bool:
		return reflect.ValueOf(val.Val), nil
	case types.Nil:
		if targetType != nil {
			return reflect.Zero(targetType), nil
		}
		return reflect.ValueOf(nil), nil
	case *types.Vector:
		return convertVector(val, targetType)
	case *types.List:
		return convertList(val, targetType)
	case *types.HashMap:
		return convertHashMap(val, targetType)
	case *types.Func:
		if targetType != nil && targetType.Kind() == reflect.Func {
			return makeFuncWrapper(val, targetType)
		}
		return reflect.ValueOf(val), nil
	case *types.LispFunc:
		if targetType != nil && targetType.Kind() == reflect.Func {
			return makeFuncWrapper(val, targetType)
		}
		return reflect.ValueOf(val), nil
	case *types.GoValue:
		return convertGoValue(val, targetType)
	default:
		if targetType != nil && targetType.Kind() == reflect.Interface {
			return reflect.ValueOf(v), nil
		}
		return reflect.ValueOf(v), nil
	}
}

func convertInt(val int64, targetType reflect.Type) (reflect.Value, error) {
	if targetType == nil {
		return reflect.ValueOf(val), nil
	}
	switch targetType.Kind() {
	case reflect.Int:
		return reflect.ValueOf(int(val)), nil
	case reflect.Int8:
		return reflect.ValueOf(int8(val)), nil
	case reflect.Int16:
		return reflect.ValueOf(int16(val)), nil
	case reflect.Int32:
		return reflect.ValueOf(int32(val)), nil
	case reflect.Int64:
		return reflect.ValueOf(val), nil
	case reflect.Uint:
		return reflect.ValueOf(uint(val)), nil
	case reflect.Uint8:
		return reflect.ValueOf(uint8(val)), nil
	case reflect.Uint16:
		return reflect.ValueOf(uint16(val)), nil
	case reflect.Uint32:
		return reflect.ValueOf(uint32(val)), nil
	case reflect.Uint64:
		return reflect.ValueOf(uint64(val)), nil
	case reflect.Float32:
		return reflect.ValueOf(float32(val)), nil
	case reflect.Float64:
		return reflect.ValueOf(float64(val)), nil
	case reflect.Interface:
		return reflect.ValueOf(val), nil
	default:
		return reflect.ValueOf(val), nil
	}
}

func convertFloat(val float64, targetType reflect.Type) (reflect.Value, error) {
	if targetType == nil {
		return reflect.ValueOf(val), nil
	}
	switch targetType.Kind() {
	case reflect.Float32:
		return reflect.ValueOf(float32(val)), nil
	case reflect.Float64:
		return reflect.ValueOf(val), nil
	case reflect.Int:
		return reflect.ValueOf(int(val)), nil
	case reflect.Int64:
		return reflect.ValueOf(int64(val)), nil
	case reflect.Interface:
		return reflect.ValueOf(val), nil
	default:
		return reflect.ValueOf(val), nil
	}
}

func convertVector(vec *types.Vector, targetType reflect.Type) (reflect.Value, error) {
	if targetType == nil || targetType.Kind() == reflect.Interface {
		// Convert to []any
		result := make([]any, len(vec.Items))
		for i, item := range vec.Items {
			v, err := LispToGo(item, nil)
			if err != nil {
				return reflect.Value{}, err
			}
			result[i] = v.Interface()
		}
		return reflect.ValueOf(result), nil
	}
	if targetType.Kind() == reflect.Slice {
		elemType := targetType.Elem()
		slice := reflect.MakeSlice(targetType, len(vec.Items), len(vec.Items))
		for i, item := range vec.Items {
			v, err := LispToGo(item, elemType)
			if err != nil {
				return reflect.Value{}, err
			}
			slice.Index(i).Set(v)
		}
		return slice, nil
	}
	return reflect.Value{}, fmt.Errorf("cannot convert vector to %s", targetType)
}

func convertList(list *types.List, targetType reflect.Type) (reflect.Value, error) {
	if targetType == nil || targetType.Kind() == reflect.Interface {
		result := make([]any, len(list.Items))
		for i, item := range list.Items {
			v, err := LispToGo(item, nil)
			if err != nil {
				return reflect.Value{}, err
			}
			result[i] = v.Interface()
		}
		return reflect.ValueOf(result), nil
	}
	if targetType.Kind() == reflect.Slice {
		elemType := targetType.Elem()
		slice := reflect.MakeSlice(targetType, len(list.Items), len(list.Items))
		for i, item := range list.Items {
			v, err := LispToGo(item, elemType)
			if err != nil {
				return reflect.Value{}, err
			}
			slice.Index(i).Set(v)
		}
		return slice, nil
	}
	return reflect.Value{}, fmt.Errorf("cannot convert list to %s", targetType)
}

func convertHashMap(hm *types.HashMap, targetType reflect.Type) (reflect.Value, error) {
	if targetType != nil && targetType.Kind() == reflect.Map {
		m := reflect.MakeMap(targetType)
		keyType := targetType.Key()
		valType := targetType.Elem()
		for i, k := range hm.Keys {
			goKey, err := LispToGo(k, keyType)
			if err != nil {
				return reflect.Value{}, err
			}
			goVal, err := LispToGo(hm.Vals[i], valType)
			if err != nil {
				return reflect.Value{}, err
			}
			m.SetMapIndex(goKey, goVal)
		}
		return m, nil
	}
	// Default: convert to map[string]any
	m := make(map[string]any)
	for i, k := range hm.Keys {
		var key string
		if s, ok := k.(types.String); ok {
			key = s.Val
		} else if kw, ok := k.(types.Keyword); ok {
			key = kw.Name
		} else {
			key = k.String()
		}
		goVal, err := LispToGo(hm.Vals[i], nil)
		if err != nil {
			return reflect.Value{}, err
		}
		m[key] = goVal.Interface()
	}
	return reflect.ValueOf(m), nil
}

func convertGoValue(val *types.GoValue, targetType reflect.Type) (reflect.Value, error) {
	rv := val.RVal
	if targetType == nil {
		return rv, nil
	}
	// Exact type match
	if rv.Type() == targetType {
		return rv, nil
	}
	// Assignable (e.g., same underlying type)
	if rv.Type().AssignableTo(targetType) {
		return rv, nil
	}
	// Convertible (e.g., type conversions)
	if rv.Type().ConvertibleTo(targetType) {
		return rv.Convert(targetType), nil
	}
	// Interface satisfaction
	if targetType.Kind() == reflect.Interface {
		if rv.Type().Implements(targetType) {
			return rv, nil
		}
		// Pointer to value might implement the interface
		if rv.Kind() != reflect.Ptr && reflect.PointerTo(rv.Type()).Implements(targetType) {
			ptr := reflect.New(rv.Type())
			ptr.Elem().Set(rv)
			return ptr, nil
		}
	}
	// Auto-dereference: target is T, value is *T
	if rv.Kind() == reflect.Ptr && !rv.IsNil() && rv.Elem().Type() == targetType {
		return rv.Elem(), nil
	}
	// Auto-address: target is *T, value is T
	if targetType.Kind() == reflect.Ptr && targetType.Elem() == rv.Type() {
		ptr := reflect.New(rv.Type())
		ptr.Elem().Set(rv)
		return ptr, nil
	}
	return rv, nil
}

// makeFuncWrapper wraps a Lisp function as a Go function matching targetType.
func makeFuncWrapper(fn types.Value, targetType reflect.Type) (reflect.Value, error) {
	if eval.FuncCaller == nil {
		return reflect.Value{}, fmt.Errorf("function callback not supported (FuncCaller not set)")
	}

	caller := eval.FuncCaller
	wrapped := reflect.MakeFunc(targetType, func(goArgs []reflect.Value) []reflect.Value {
		// Convert Go args to Lisp values
		lispArgs := make([]types.Value, len(goArgs))
		for i, a := range goArgs {
			lispArgs[i] = GoToLisp(a)
		}

		// Call the Lisp function
		result, err := caller(fn, lispArgs)

		numOut := targetType.NumOut()
		if numOut == 0 {
			return nil
		}

		outs := make([]reflect.Value, numOut)
		// Initialize with zero values
		for i := range outs {
			outs[i] = reflect.Zero(targetType.Out(i))
		}

		if err != nil {
			// If last return type is error, set it
			if numOut > 0 && targetType.Out(numOut-1).Implements(errorType) {
				outs[numOut-1] = reflect.ValueOf(err)
			}
			return outs
		}

		if result != nil && numOut > 0 {
			hasError := targetType.Out(numOut - 1).Implements(errorType)
			valueOuts := numOut
			if hasError {
				valueOuts--
			}
			if valueOuts == 1 {
				v, convErr := LispToGo(result, targetType.Out(0))
				if convErr == nil {
					outs[0] = v
				}
			}
		}

		return outs
	})

	return wrapped, nil
}

// GoToLisp converts a Go reflect.Value back to a Lisp Value.
func GoToLisp(v reflect.Value) types.Value {
	if !v.IsValid() {
		return types.NIL
	}

	// Check for nil pointers/interfaces before dereferencing
	if (v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface) && v.IsNil() {
		return types.NIL
	}

	// Dereference to determine the underlying kind, but preserve original
	// for struct/func/chan types where pointer identity matters
	original := v
	deref := v
	for deref.Kind() == reflect.Ptr || deref.Kind() == reflect.Interface {
		if deref.IsNil() {
			return types.NIL
		}
		deref = deref.Elem()
	}

	switch deref.Kind() {
	case reflect.Bool:
		if deref.Bool() {
			return types.TRUE
		}
		return types.FALSE
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return types.Int{Val: deref.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return types.Int{Val: int64(deref.Uint())}
	case reflect.Float32, reflect.Float64:
		return types.Float{Val: deref.Float()}
	case reflect.String:
		return types.String{Val: deref.String()}
	case reflect.Slice:
		if deref.Type().Elem().Kind() == reflect.Uint8 {
			// []byte -> string
			return types.String{Val: string(deref.Bytes())}
		}
		items := make([]types.Value, deref.Len())
		for i := 0; i < deref.Len(); i++ {
			items[i] = GoToLisp(deref.Index(i))
		}
		return types.NewVector(items...)
	case reflect.Array:
		items := make([]types.Value, deref.Len())
		for i := 0; i < deref.Len(); i++ {
			items[i] = GoToLisp(deref.Index(i))
		}
		return types.NewVector(items...)
	case reflect.Map:
		// Named map types with methods (like http.Header) should be kept as
		// GoValue so method calls (.Set, .Get, etc.) work on them.
		if deref.Type().NumMethod() > 0 {
			if deref.CanInterface() {
				return types.NewGoValue(deref.Interface())
			}
		}
		hm := types.NewHashMap()
		iter := deref.MapRange()
		for iter.Next() {
			k := GoToLisp(iter.Key())
			val := GoToLisp(iter.Value())
			hm = hm.Set(k, val)
		}
		return hm
	default:
		// Preserve pointer for structs, funcs, chans, etc.
		// Unwrap interfaces but keep pointers so method calls work on the original.
		orig := original
		for orig.Kind() == reflect.Interface {
			if orig.IsNil() {
				return types.NIL
			}
			orig = orig.Elem()
		}
		if orig.CanInterface() {
			return types.NewGoValue(orig.Interface())
		}
		return types.NewGoValue(deref)
	}
}

// CallFunction calls a Go function via reflection with Lisp args.
func CallFunction(fn reflect.Value, args []types.Value) (types.Value, error) {
	fnType := fn.Type()

	// Handle variadic functions
	isVariadic := fnType.IsVariadic()
	numIn := fnType.NumIn()

	var goArgs []reflect.Value

	if isVariadic {
		// Fixed args
		fixedCount := numIn - 1
		for i := 0; i < fixedCount && i < len(args); i++ {
			targetType := fnType.In(i)
			v, err := LispToGo(args[i], targetType)
			if err != nil {
				return nil, fmt.Errorf("arg %d: %v", i, err)
			}
			goArgs = append(goArgs, v)
		}
		// Variadic args
		variadicElemType := fnType.In(numIn - 1).Elem()
		for i := fixedCount; i < len(args); i++ {
			v, err := LispToGo(args[i], variadicElemType)
			if err != nil {
				return nil, fmt.Errorf("arg %d: %v", i, err)
			}
			goArgs = append(goArgs, v)
		}
	} else {
		if len(args) != numIn {
			return nil, fmt.Errorf("expected %d arguments, got %d", numIn, len(args))
		}
		for i := 0; i < numIn; i++ {
			targetType := fnType.In(i)
			v, err := LispToGo(args[i], targetType)
			if err != nil {
				return nil, fmt.Errorf("arg %d: %v", i, err)
			}
			goArgs = append(goArgs, v)
		}
	}

	results := fn.Call(goArgs)
	return processResults(results)
}

// CallMethod calls a method on a Go value via reflection.
// Falls back to field access if no method is found and no args are given.
func CallMethod(methodName string, obj types.Value, args []types.Value) (types.Value, error) {
	goVal, ok := obj.(*types.GoValue)
	if !ok {
		return nil, fmt.Errorf("method call requires a Go value, got %s", obj.Type())
	}

	rv := goVal.RVal

	// Try method on value first, then on pointer
	method := rv.MethodByName(methodName)
	if !method.IsValid() {
		if rv.Kind() == reflect.Ptr {
			// Already a pointer, try on the elem
			method = rv.Elem().MethodByName(methodName)
		} else {
			// Try creating a pointer
			ptr := reflect.New(rv.Type())
			ptr.Elem().Set(rv)
			method = ptr.MethodByName(methodName)
		}
	}

	if method.IsValid() {
		return CallFunction(method, args)
	}

	// Fall back to struct field access (only when no args)
	if len(args) == 0 {
		sv := rv
		for sv.Kind() == reflect.Ptr {
			if sv.IsNil() {
				return types.NIL, nil
			}
			sv = sv.Elem()
		}
		if sv.Kind() == reflect.Struct {
			field := sv.FieldByName(methodName)
			if field.IsValid() {
				return GoToLisp(field), nil
			}
		}
	}

	return nil, fmt.Errorf("method or field '%s' not found on %T", methodName, goVal.Val)
}

func processResults(results []reflect.Value) (types.Value, error) {
	if len(results) == 0 {
		return types.NIL, nil
	}

	// Check Go's (value, error) pattern
	if len(results) == 2 {
		errVal := results[1]
		if errVal.Type().Implements(errorType) {
			if !errVal.IsNil() {
				return nil, errVal.Interface().(error)
			}
			return GoToLisp(results[0]), nil
		}
	}

	if len(results) == 1 {
		return GoToLisp(results[0]), nil
	}

	// Multiple return values -> vector
	items := make([]types.Value, len(results))
	for i, r := range results {
		items[i] = GoToLisp(r)
	}
	return types.NewVector(items...), nil
}
