package main

import (
	"fmt"
	"os"
	"path/filepath"

	"lispgo/pkg/build"
	"lispgo/pkg/cli"
	_ "lispgo/pkg/interop" // registers interop resolver
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "build" {
		depsFile := "deps.edn"
		if len(os.Args) > 2 {
			depsFile = os.Args[2]
		}

		absPath, err := filepath.Abs(depsFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if err := build.Build(absPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	cli.Run(os.Args[1:])
}
