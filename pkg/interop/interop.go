package interop

import (
	"fmt"
	"reflect"

	"lispgo/pkg/types"
)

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
	case *types.GoValue:
		rv := val.RVal
		if targetType != nil && rv.Type().ConvertibleTo(targetType) {
			return rv.Convert(targetType), nil
		}
		return rv, nil
	default:
		// Try using the interface value directly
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

// GoToLisp converts a Go reflect.Value back to a Lisp Value.
func GoToLisp(v reflect.Value) types.Value {
	if !v.IsValid() {
		return types.NIL
	}

	// Handle pointer/interface indirection
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return types.NIL
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			return types.TRUE
		}
		return types.FALSE
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return types.Int{Val: v.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return types.Int{Val: int64(v.Uint())}
	case reflect.Float32, reflect.Float64:
		return types.Float{Val: v.Float()}
	case reflect.String:
		return types.String{Val: v.String()}
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			// []byte -> string
			return types.String{Val: string(v.Bytes())}
		}
		items := make([]types.Value, v.Len())
		for i := 0; i < v.Len(); i++ {
			items[i] = GoToLisp(v.Index(i))
		}
		return types.NewVector(items...)
	case reflect.Array:
		items := make([]types.Value, v.Len())
		for i := 0; i < v.Len(); i++ {
			items[i] = GoToLisp(v.Index(i))
		}
		return types.NewVector(items...)
	case reflect.Map:
		hm := types.NewHashMap()
		iter := v.MapRange()
		for iter.Next() {
			k := GoToLisp(iter.Key())
			val := GoToLisp(iter.Value())
			hm = hm.Set(k, val)
		}
		return hm
	default:
		// Wrap as GoValue for structs, funcs, chans, etc.
		if v.CanInterface() {
			return types.NewGoValue(v.Interface())
		}
		return types.NewGoValue(v)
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
func CallMethod(methodName string, obj types.Value, args []types.Value) (types.Value, error) {
	goVal, ok := obj.(*types.GoValue)
	if !ok {
		return nil, fmt.Errorf("method call requires a Go value, got %s", obj.Type())
	}

	rv := goVal.RVal
	// Try on value first, then on pointer
	method := reflect.ValueOf(goVal.Val).MethodByName(methodName)
	if !method.IsValid() {
		// Try pointer
		if rv.Kind() != reflect.Ptr {
			ptr := reflect.New(rv.Type())
			ptr.Elem().Set(rv)
			method = ptr.MethodByName(methodName)
		} else {
			method = rv.MethodByName(methodName)
		}
	}

	if !method.IsValid() {
		return nil, fmt.Errorf("method '%s' not found on %T", methodName, goVal.Val)
	}

	return CallFunction(method, args)
}

func processResults(results []reflect.Value) (types.Value, error) {
	if len(results) == 0 {
		return types.NIL, nil
	}

	// Check Go's (value, error) pattern
	if len(results) == 2 {
		errVal := results[1]
		if errVal.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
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
