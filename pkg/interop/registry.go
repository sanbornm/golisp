package interop

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"lispgo/pkg/eval"
	"lispgo/pkg/types"
)

// registry maps "pkg/Func" -> reflect.Value of the Go function.
var registry = map[string]reflect.Value{}

// constants maps "pkg/Name" -> types.Value for Go constants.
var constants = map[string]types.Value{}

func init() {
	registerStdlib()

	// Wire up the interop resolver to the evaluator
	eval.InteropResolver = resolveInterop
	eval.InteropMethodCaller = CallMethod
}

func resolveInterop(name string) (types.Value, bool) {
	// Check constants first
	if val, ok := constants[name]; ok {
		return val, true
	}

	// Check function registry
	if fn, ok := registry[name]; ok {
		return &types.Func{
			Name: name,
			Fn: func(args []types.Value) (types.Value, error) {
				return CallFunction(fn, args)
			},
		}, true
	}

	return nil, false
}

func registerFunc(name string, fn any) {
	registry[name] = reflect.ValueOf(fn)
}

func registerConst(name string, val types.Value) {
	constants[name] = val
}

func registerStdlib() {
	// --- fmt ---
	registerFunc("fmt/Println", fmt.Println)
	registerFunc("fmt/Printf", fmt.Printf)
	registerFunc("fmt/Sprintf", fmt.Sprintf)
	registerFunc("fmt/Errorf", fmt.Errorf)

	// --- strings ---
	registerFunc("strings/Contains", strings.Contains)
	registerFunc("strings/HasPrefix", strings.HasPrefix)
	registerFunc("strings/HasSuffix", strings.HasSuffix)
	registerFunc("strings/Split", strings.Split)
	registerFunc("strings/Join", strings.Join)
	registerFunc("strings/Replace", strings.Replace)
	registerFunc("strings/ToUpper", strings.ToUpper)
	registerFunc("strings/ToLower", strings.ToLower)
	registerFunc("strings/TrimSpace", strings.TrimSpace)
	registerFunc("strings/Index", strings.Index)
	registerFunc("strings/Count", strings.Count)
	registerFunc("strings/Repeat", strings.Repeat)
	registerFunc("strings/NewReader", strings.NewReader)
	registerFunc("strings/Trim", strings.Trim)
	registerFunc("strings/ReplaceAll", strings.ReplaceAll)

	// --- strconv ---
	registerFunc("strconv/Atoi", strconv.Atoi)
	registerFunc("strconv/Itoa", strconv.Itoa)
	registerFunc("strconv/FormatFloat", strconv.FormatFloat)
	registerFunc("strconv/ParseFloat", strconv.ParseFloat)
	registerFunc("strconv/FormatBool", strconv.FormatBool)
	registerFunc("strconv/ParseBool", strconv.ParseBool)

	// --- math ---
	registerFunc("math/Abs", math.Abs)
	registerFunc("math/Sqrt", math.Sqrt)
	registerFunc("math/Pow", math.Pow)
	registerFunc("math/Max", math.Max)
	registerFunc("math/Min", math.Min)
	registerFunc("math/Floor", math.Floor)
	registerFunc("math/Ceil", math.Ceil)
	registerFunc("math/Round", math.Round)
	registerFunc("math/Log", math.Log)
	registerFunc("math/Sin", math.Sin)
	registerFunc("math/Cos", math.Cos)
	registerConst("math/Pi", types.Float{Val: math.Pi})
	registerConst("math/E", types.Float{Val: math.E})

	// --- os ---
	registerFunc("os/Getenv", os.Getenv)
	registerFunc("os/Setenv", os.Setenv)
	registerFunc("os/Exit", os.Exit)
	registerFunc("os/ReadFile", os.ReadFile)
	registerFunc("os/WriteFile", os.WriteFile)
	registerFunc("os/Mkdir", os.Mkdir)
	registerFunc("os/MkdirAll", os.MkdirAll)
	registerFunc("os/Remove", os.Remove)
	registerFunc("os/Getwd", os.Getwd)
	// os/Args as a constant (evaluated at init)
	osArgs := make([]types.Value, len(os.Args))
	for i, a := range os.Args {
		osArgs[i] = types.String{Val: a}
	}
	registerConst("os/Args", types.NewVector(osArgs...))

	// --- time ---
	registerFunc("time/Now", time.Now)
	registerFunc("time/Sleep", time.Sleep)
	registerFunc("time/Since", time.Since)
	registerConst("time/Second", types.NewGoValue(time.Second))
	registerConst("time/Millisecond", types.NewGoValue(time.Millisecond))

	// --- sort ---
	registerFunc("sort/Strings", sort.Strings)
	registerFunc("sort/Ints", sort.Ints)

	// --- regexp ---
	registerFunc("regexp/MustCompile", regexp.MustCompile)
	registerFunc("regexp/MatchString", regexp.MatchString)
}
