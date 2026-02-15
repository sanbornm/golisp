package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"lispgo/pkg/core"
	"lispgo/pkg/env"
	"lispgo/pkg/eval"
	"lispgo/pkg/reader"
	"lispgo/pkg/types"
)

// Run is the main entry point for the REPL and file runner.
// args should be os.Args[1:] (everything after the program name).
func Run(args []string) {
	e := env.New(nil)
	core.LoadCore(e)
	core.LoadMCP(e)

	if len(args) > 0 {
		// Check for -e flag
		if args[0] == "-e" {
			if len(args) < 2 {
				fmt.Fprintf(os.Stderr, "Error: -e requires an expression argument\n")
				os.Exit(1)
			}
			runExpr(args[1], e)
		} else {
			runFile(args[0], e)
		}
	} else {
		repl(e)
	}
}

func runExpr(expr string, e *env.Env) {
	forms, err := reader.ReadAll(expr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	for _, form := range forms {
		result, err := eval.Eval(form, e)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if result != nil {
			if _, isNil := result.(types.Nil); !isNil {
				fmt.Println(result.String())
			}
		}
	}
}

func runFile(filename string, e *env.Env) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	forms, err := reader.ReadAll(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	for _, form := range forms {
		_, err := eval.Eval(form, e)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func repl(e *env.Env) {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("LispGo v0.1.0 — A Clojure-inspired Lisp for Go")
	fmt.Println("Type (quit) or Ctrl-D to exit")
	fmt.Println()

	var inputBuf strings.Builder

	for {
		if inputBuf.Len() == 0 {
			fmt.Print("lispgo=> ")
		} else {
			fmt.Print("      .. ")
		}

		if !scanner.Scan() {
			fmt.Println()
			break
		}

		line := scanner.Text()
		inputBuf.WriteString(line)
		inputBuf.WriteString("\n")

		input := inputBuf.String()

		if !isBalanced(input) {
			continue
		}

		inputBuf.Reset()

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "(quit)" || input == "(exit)" {
			break
		}

		func() {
			defer func() {
				if r := recover(); r != nil {
					if lispErr, ok := r.(*types.LispError); ok {
						fmt.Printf("Error: %s\n", lispErr.Message)
					} else {
						fmt.Printf("Error: %v\n", r)
					}
				}
			}()

			forms, err := reader.ReadAll(input)
			if err != nil {
				fmt.Printf("Parse error: %v\n", err)
				return
			}

			for _, form := range forms {
				result, err := eval.Eval(form, e)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					return
				}
				if result != nil {
					_, isNil := result.(types.Nil)
					if !isNil {
						fmt.Println(result.String())
					}
				}
			}
		}()
	}
}

func isBalanced(input string) bool {
	depth := 0
	inString := false
	runes := []rune(input)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if inString {
			if ch == '\\' {
				i++
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case ';':
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
	}
	return depth <= 0 && !inString
}
