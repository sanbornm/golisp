package build

import (
	"fmt"
	"strings"
)

// renderGoMod generates the go.mod for the build workspace.
func renderGoMod(srcDir string, deps []Dep) string {
	var b strings.Builder
	b.WriteString("module lispgo-custom\n\n")
	b.WriteString("go 1.25.7\n\n")
	b.WriteString("require lispgo v0.0.0\n\n")
	for _, dep := range deps {
		fmt.Fprintf(&b, "require %s %s\n", dep.ImportPath, dep.Version)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "replace lispgo => %s\n", srcDir)
	return b.String()
}

// renderMainGo generates the main.go for the build workspace.
func renderMainGo() string {
	return `package main

import (
	_ "lispgo/pkg/interop"
	"lispgo/pkg/cli"
	"os"
)

func main() {
	cli.Run(os.Args[1:])
}
`
}

// renderDepsImports generates a blank-import file to keep deps in go.mod during tidy.
func renderDepsImports(deps []Dep) string {
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for _, dep := range deps {
		fmt.Fprintf(&b, "\t_ %q\n", dep.ImportPath)
	}
	b.WriteString(")\n")
	return b.String()
}

// renderGenMainGo generates the _gen/main.go code generator.
func renderGenMainGo() string {
	return `package main

import (
	"encoding/json"
	"fmt"
	"go/constant"
	"go/importer"
	"go/token"
	"go/types"
	"math"
	"os"
	"sort"
	"strings"
)

type Dep struct {
	ImportPath string ` + "`json:\"import_path\"`" + `
	Version    string ` + "`json:\"version\"`" + `
	Alias      string ` + "`json:\"alias\"`" + `
}

type exportedItem struct {
	name       string
	kind       string // "func", "const", "var"
	constType  string
	constValue string
}

func funcIdent(importPath string) string {
	r := strings.NewReplacer("/", "_", ".", "_", "-", "_")
	return r.Replace(importPath)
}

func main() {
	data, err := os.ReadFile("_gen/packages.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading packages.json: %v\n", err)
		os.Exit(1)
	}

	var deps []Dep
	if err := json.Unmarshal(data, &deps); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing packages.json: %v\n", err)
		os.Exit(1)
	}

	fset := token.NewFileSet()
	// Try default (gc) importer first, fall back to source importer
	gcImp := importer.Default()
	srcImp := importer.ForCompiler(fset, "source", nil)

	type pkgResult struct {
		dep   Dep
		items []exportedItem
	}

	var results []pkgResult
	for _, dep := range deps {
		pkg, err := gcImp.Import(dep.ImportPath)
		if err != nil {
			// Fall back to source importer
			pkg, err = srcImp.Import(dep.ImportPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: cannot import %s: %v\n", dep.ImportPath, err)
				continue
			}
		}

		scope := pkg.Scope()
		var items []exportedItem
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			if !obj.Exported() {
				continue
			}

			switch o := obj.(type) {
			case *types.Func:
				sig := o.Type().(*types.Signature)
				if sig.TypeParams() != nil && sig.TypeParams().Len() > 0 {
					continue
				}
				items = append(items, exportedItem{name: name, kind: "func"})

			case *types.Const:
				basic, ok := o.Type().(*types.Basic)
				if !ok {
					underlying := o.Type().Underlying()
					basic, ok = underlying.(*types.Basic)
					if !ok {
						continue
					}
				}
				item := exportedItem{name: name, kind: "const"}
				switch {
				case basic.Info()&types.IsInteger != 0:
					if _, ok := constant.Int64Val(o.Val()); !ok {
						continue
					}
					if val, ok := constant.Uint64Val(o.Val()); ok && val > math.MaxInt64 {
						continue
					}
					item.constType = "int"
				case basic.Info()&types.IsFloat != 0:
					item.constType = "float64"
				case basic.Info()&types.IsString != 0:
					item.constType = "string"
				case basic.Info()&types.IsBoolean != 0:
					item.constType = "bool"
				default:
					continue
				}
				items = append(items, item)

			case *types.Var:
				items = append(items, exportedItem{name: name, kind: "var"})
			}
		}

		if len(items) > 0 {
			sort.Slice(items, func(i, j int) bool { return items[i].name < items[j].name })
			results = append(results, pkgResult{dep: dep, items: items})
		}
	}

	// Emit generated file
	fmt.Println("package main")
	fmt.Println()
	fmt.Println("import (")
	fmt.Println("\t\"lispgo/pkg/interop\"")
	fmt.Println("\t\"lispgo/pkg/types\"")
	fmt.Println()
	for _, r := range results {
		alias := r.dep.Alias
		pkgName := r.dep.ImportPath[strings.LastIndex(r.dep.ImportPath, "/")+1:]
		if alias != pkgName {
			fmt.Printf("\t%s %q\n", alias, r.dep.ImportPath)
		} else {
			fmt.Printf("\t%q\n", r.dep.ImportPath)
		}
	}
	fmt.Println(")")
	fmt.Println()

	// init function with RegisterPackage calls
	fmt.Println("func init() {")
	for _, r := range results {
		fmt.Printf("\tinterop.RegisterPackage(%q, %q, register_%s)\n",
			r.dep.ImportPath, r.dep.Alias, funcIdent(r.dep.ImportPath))
	}
	fmt.Println("}")

	// Per-package registration functions
	for _, r := range results {
		fmt.Println()
		fmt.Printf("func register_%s() {\n", funcIdent(r.dep.ImportPath))
		for _, item := range r.items {
			qualName := fmt.Sprintf("%s/%s", r.dep.Alias, item.name)
			switch item.kind {
			case "func":
				fmt.Printf("\tinterop.RegisterFunc(%q, %s.%s)\n", qualName, r.dep.Alias, item.name)
			case "const":
				switch item.constType {
				case "int":
					fmt.Printf("\tinterop.RegisterConst(%q, types.Int{Val: int64(%s.%s)})\n", qualName, r.dep.Alias, item.name)
				case "float64":
					fmt.Printf("\tinterop.RegisterConst(%q, types.Float{Val: float64(%s.%s)})\n", qualName, r.dep.Alias, item.name)
				case "string":
					fmt.Printf("\tinterop.RegisterConst(%q, types.String{Val: string(%s.%s)})\n", qualName, r.dep.Alias, item.name)
				case "bool":
					fmt.Printf("\tinterop.RegisterConst(%q, types.Bool{Val: bool(%s.%s)})\n", qualName, r.dep.Alias, item.name)
				}
			case "var":
				fmt.Printf("\tinterop.RegisterConst(%q, types.NewGoValue(%s.%s))\n", qualName, r.dep.Alias, item.name)
			}
		}
		fmt.Println("}")
	}
}
`
}
