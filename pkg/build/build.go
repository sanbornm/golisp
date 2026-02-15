package build

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"lispgo/pkg/reader"
	"lispgo/pkg/types"
)

// SourceDir is set via -ldflags "-X lispgo/pkg/build.SourceDir=..." at compile time.
var SourceDir string

// Dep represents a single third-party Go dependency.
type Dep struct {
	ImportPath string `json:"import_path"`
	Version    string `json:"version"`
	Alias      string `json:"alias"`
}

// Build parses deps.edn and produces a custom lispgo binary at .lispgo/bin/lispgo.
func Build(depsFile string) error {
	srcDir, err := findSourceDir()
	if err != nil {
		return fmt.Errorf("cannot find lispgo source: %w\nSet LISPGO_HOME or run from the lispgo source directory", err)
	}

	deps, err := parseDeps(depsFile)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", depsFile, err)
	}
	if len(deps) == 0 {
		return fmt.Errorf("no dependencies found in %s", depsFile)
	}

	baseDir := filepath.Dir(depsFile)
	buildDir := filepath.Join(baseDir, ".lispgo", "build")
	binDir := filepath.Join(baseDir, ".lispgo", "bin")

	// Clean and create workspace
	os.RemoveAll(buildDir)
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(buildDir, "_gen"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}

	if err := createWorkspace(buildDir, srcDir, deps); err != nil {
		return fmt.Errorf("creating workspace: %w", err)
	}

	if err := runBuild(buildDir, binDir, deps); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	fmt.Printf("Built .lispgo/bin/lispgo with %d deps\n", len(deps))
	return nil
}

// findSourceDir locates the lispgo source directory.
func findSourceDir() (string, error) {
	// 1. -ldflags embedded path
	if SourceDir != "" {
		if _, err := os.Stat(filepath.Join(SourceDir, "go.mod")); err == nil {
			return SourceDir, nil
		}
	}

	// 2. LISPGO_HOME env var
	if home := os.Getenv("LISPGO_HOME"); home != "" {
		if _, err := os.Stat(filepath.Join(home, "go.mod")); err == nil {
			return home, nil
		}
	}

	// 3. CWD check — if current dir has go.mod with module lispgo
	cwd, err := os.Getwd()
	if err == nil {
		modFile := filepath.Join(cwd, "go.mod")
		if data, err := os.ReadFile(modFile); err == nil {
			if strings.Contains(string(data), "module lispgo") {
				return cwd, nil
			}
		}
	}

	return "", fmt.Errorf("lispgo source not found")
}

// parseDeps reads a deps.edn file and extracts dependencies.
func parseDeps(file string) ([]Dep, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	forms, err := reader.ReadAll(string(data))
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	if len(forms) == 0 {
		return nil, fmt.Errorf("empty deps.edn")
	}

	root, ok := forms[0].(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf("deps.edn must be a map, got %s", forms[0].Type())
	}

	// Look up :deps key
	depsVal := root.Get(types.Keyword{Name: "deps"})
	if _, isNil := depsVal.(types.Nil); isNil {
		return nil, fmt.Errorf("deps.edn missing :deps key")
	}

	depsMap, ok := depsVal.(*types.HashMap)
	if !ok {
		return nil, fmt.Errorf(":deps must be a map, got %s", depsVal.Type())
	}

	var deps []Dep
	for i, key := range depsMap.Keys {
		importPath, ok := key.(types.String)
		if !ok {
			return nil, fmt.Errorf("dependency key must be a string, got %s", key.Type())
		}

		opts, ok := depsMap.Vals[i].(*types.HashMap)
		if !ok {
			return nil, fmt.Errorf("dependency value for %s must be a map", importPath.Val)
		}

		dep := Dep{ImportPath: importPath.Val}

		// :version (required)
		versionVal := opts.Get(types.Keyword{Name: "version"})
		if vStr, ok := versionVal.(types.String); ok {
			dep.Version = vStr.Val
		} else {
			return nil, fmt.Errorf("dependency %s missing :version", importPath.Val)
		}

		// :as (optional, defaults to last path segment)
		asVal := opts.Get(types.Keyword{Name: "as"})
		if aStr, ok := asVal.(types.String); ok {
			dep.Alias = aStr.Val
		} else {
			parts := strings.Split(importPath.Val, "/")
			dep.Alias = parts[len(parts)-1]
		}

		deps = append(deps, dep)
	}

	return deps, nil
}

// createWorkspace writes go.mod, main.go, and _gen/ files into the build directory.
func createWorkspace(buildDir, srcDir string, deps []Dep) error {
	// go.mod
	goMod := renderGoMod(srcDir, deps)
	if err := os.WriteFile(filepath.Join(buildDir, "go.mod"), []byte(goMod), 0o644); err != nil {
		return err
	}

	// main.go
	mainGo := renderMainGo()
	if err := os.WriteFile(filepath.Join(buildDir, "main.go"), []byte(mainGo), 0o644); err != nil {
		return err
	}

	// deps_imports.go — blank-imports all deps so go mod tidy keeps them
	depsImports := renderDepsImports(deps)
	if err := os.WriteFile(filepath.Join(buildDir, "deps_imports.go"), []byte(depsImports), 0o644); err != nil {
		return err
	}

	// _gen/packages.json
	packagesJSON, err := json.Marshal(deps)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(buildDir, "_gen", "packages.json"), packagesJSON, 0o644); err != nil {
		return err
	}

	// _gen/main.go
	genMainGo := renderGenMainGo()
	if err := os.WriteFile(filepath.Join(buildDir, "_gen", "main.go"), []byte(genMainGo), 0o644); err != nil {
		return err
	}

	return nil
}

// runBuild executes the build steps: go mod tidy, run generator, go build.
func runBuild(buildDir, binDir string, deps []Dep) error {
	binPath := filepath.Join(binDir, "lispgo")

	// Step 1: go mod tidy (deps_imports.go keeps deps in go.mod)
	fmt.Println("  go mod tidy...")
	if err := runCmd(buildDir, "go", "mod", "tidy"); err != nil {
		return fmt.Errorf("go mod tidy: %w", err)
	}

	// Step 2: Build deps to populate cache (needed for go/importer)
	fmt.Println("  downloading and building deps...")
	if err := runCmd(buildDir, "go", "build", "./..."); err != nil {
		// Non-fatal: some deps may compile fine individually
		fmt.Fprintf(os.Stderr, "  warning: go build ./... had errors (may be ok)\n")
	}

	// Step 3: Run generator
	fmt.Println("  generating interop bindings...")
	genOutput, err := runCmdOutput(buildDir, "go", "run", "./_gen")
	if err != nil {
		return fmt.Errorf("generator: %w", err)
	}

	// Step 4: Replace deps_imports.go with deps_gen.go (real imports)
	os.Remove(filepath.Join(buildDir, "deps_imports.go"))
	if err := os.WriteFile(filepath.Join(buildDir, "deps_gen.go"), []byte(genOutput), 0o644); err != nil {
		return err
	}

	// Step 5: go build
	fmt.Println("  compiling binary...")
	if err := runCmd(buildDir, "go", "build", "-o", binPath, "."); err != nil {
		return fmt.Errorf("go build: %w", err)
	}

	return nil
}

func runCmd(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runCmdOutput(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return string(out), err
}
