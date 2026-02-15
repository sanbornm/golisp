package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"lispgo/pkg/core"
	"lispgo/pkg/env"
	"lispgo/pkg/eval"
	_ "lispgo/pkg/interop" // registers interop resolver
	"lispgo/pkg/reader"
	"lispgo/pkg/types"
)

func main() {
	e := env.New(nil)
	core.LoadCore(e)

	if len(os.Args) > 1 {
		runFile(os.Args[1], e)
	} else {
		repl(e)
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

		// Check for balanced parens/brackets/braces before trying to parse
		if !isBalanced(input) {
			continue
		}

		inputBuf.Reset()

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		// Handle quit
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
				i++ // skip escaped char
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case ';':
			// Skip to end of line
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
