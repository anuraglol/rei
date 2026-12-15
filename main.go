package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ProcessExpr(input string, assignments map[string]string) {
	lexer := NewLexer(input)
	parser := NewParser(lexer)

	expr := parser.parseExpression()

	if len(parser.Errors()) > 0 {
		panic(parser.Errors())
	}

	if expr == nil {
		panic("failed to parse expression")
	}

	resolved := Resolve(expr, assignments)
	res := Eval(resolved)
	fmt.Println(ExprToString(res))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the REPL! Type 'help' or 'exit'.")

	assignments := map[string]string{}

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "help":
			fmt.Println("type the expression you want evaluated directly, or press `exit`, `q` to quit")
		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return
		default:
			if strings.Contains(line, "=") {
				ident, expr, isAssignment := strings.Cut(line, "=")
				ident, expr = strings.TrimSpace(ident), strings.TrimSpace(expr)

				if isAssignment {
					assignments[ident] = expr
					ProcessExpr(expr, assignments)
				}
			} else {
				ProcessExpr(line, assignments)
			}
		}
	}

}
