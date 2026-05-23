package main

import (
	"fmt"

	"github.com/RYOTA-KOBA/golang-interpreter/evaluator"
	"github.com/RYOTA-KOBA/golang-interpreter/lexer"
	"github.com/RYOTA-KOBA/golang-interpreter/object"
	"github.com/RYOTA-KOBA/golang-interpreter/parser"
)

func run(input string) string {
	l := lexer.New(input)
	p := parser.New(l)
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return fmt.Sprintf("parse errors: %v", p.Errors())
	}
	env := object.NewEnvironment()
	result := evaluator.Eval(prog, env)
	if result == nil {
		return "nil"
	}
	return result.Inspect()
}

func main() {
	expressions := []string{
		"5 + 3",
		"10 - 2 * 4",
		"(5 + 3) * 2",
		"-5 + 3",
		"5 == 5",
		"5 != 3",
	}
	for _, expr := range expressions {
		fmt.Printf("%s = %s\n", expr, run(expr))
	}
}
