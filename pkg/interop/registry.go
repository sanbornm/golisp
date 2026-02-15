package interop

import (
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync"

	"lispgo/pkg/eval"
	"lispgo/pkg/types"
)

// registry maps "pkg/Func" -> reflect.Value of the Go function.
var registry = map[string]reflect.Value{}

// constants maps "pkg/Name" -> types.Value for Go constants.
var constants = map[string]types.Value{}

// packageRegistry maps import path -> lazy initializer function.
var packageRegistry = map[string]func(){}

// importedPackages tracks which packages have been loaded.
var importedPackages = map[string]bool{}

// packageAliases maps short name -> full import path (e.g. "json" -> "encoding/json").
var packageAliases = map[string]string{}

func init() {
	// Wire up the interop resolver and importer to the evaluator
	eval.InteropResolver = resolveInterop
	eval.InteropMethodCaller = CallMethod
	eval.InteropImporter = ImportPackage

	// Register manual overrides that the generator can't handle
	registerManualOverrides()
}

// RegisterPackage stores a lazy initializer for a package.
// Called from stdlib_gen.go's init() and from build-generated deps_gen.go.
func RegisterPackage(importPath, shortName string, initFn func()) {
	packageRegistry[importPath] = initFn
	// Only set alias if not already taken (first registration wins)
	if _, exists := packageAliases[shortName]; !exists {
		packageAliases[shortName] = importPath
	}
}

// ImportPackage loads a package by import path or alias.
// It is safe to call multiple times — already-imported packages are skipped.
func ImportPackage(path string) error {
	// Already imported?
	if importedPackages[path] {
		return nil
	}

	// Try full import path first
	if initFn, ok := packageRegistry[path]; ok {
		initFn()
		importedPackages[path] = true
		return nil
	}

	// Try alias (short name)
	if fullPath, ok := packageAliases[path]; ok {
		if importedPackages[fullPath] {
			return nil
		}
		if initFn, ok := packageRegistry[fullPath]; ok {
			initFn()
			importedPackages[fullPath] = true
			return nil
		}
	}

	return fmt.Errorf("unknown package: %q", path)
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

	// Auto-import: extract prefix from "prefix/Name" and try to load the package
	if idx := strings.Index(name, "/"); idx > 0 {
		pkg := name[:idx]
		if fullPath, ok := packageAliases[pkg]; ok {
			if !importedPackages[fullPath] {
				if err := ImportPackage(fullPath); err == nil {
					// Retry lookup after import
					if val, ok := constants[name]; ok {
						return val, true
					}
					if fn, ok := registry[name]; ok {
						return &types.Func{
							Name: name,
							Fn: func(args []types.Value) (types.Value, error) {
								return CallFunction(fn, args)
							},
						}, true
					}
				}
			}
		}
	}

	return nil, false
}

// RegisterFunc registers a Go function for use from Lisp.
func RegisterFunc(name string, fn any) {
	registry[name] = reflect.ValueOf(fn)
}

// RegisterConst registers a constant value for use from Lisp.
func RegisterConst(name string, val types.Value) {
	constants[name] = val
}

// registerManualOverrides registers special cases that the code generator
// cannot handle automatically (type conversions, struct constructors, runtime values).
func registerManualOverrides() {
	// http/Dir is a type conversion, not a function
	RegisterPackage("_manual/http", "http", func() {
		RegisterFunc("http/Dir", func(name string) http.Dir { return http.Dir(name) })
	})

	// sync constructors (struct literal, not a stdlib function)
	RegisterPackage("_manual/sync", "sync", func() {
		RegisterFunc("sync/NewMutex", func() *sync.Mutex { return &sync.Mutex{} })
		RegisterFunc("sync/NewWaitGroup", func() *sync.WaitGroup { return &sync.WaitGroup{} })
	})

	// os/Args needs runtime conversion to Lisp vector
	RegisterPackage("_manual/os", "os", func() {
		osArgs := make([]types.Value, len(os.Args))
		for i, a := range os.Args {
			osArgs[i] = types.String{Val: a}
		}
		RegisterConst("os/Args", types.NewVector(osArgs...))
	})
}
