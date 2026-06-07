package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/RYOTA-KOBA/golang-interpreter/evaluator"
	"github.com/RYOTA-KOBA/golang-interpreter/lexer"
	"github.com/RYOTA-KOBA/golang-interpreter/object"
	"github.com/RYOTA-KOBA/golang-interpreter/parser"
)

const PROMPT = ">> "

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	env := object.NewEnvironment()

	for {
		fmt.Fprint(out, PROMPT)
		if !scanner.Scan() {
			return
		}
		line := scanner.Text()
		if line == "" {
			continue
		}

		l := lexer.New(line)
		p := parser.New(l)
		prog := p.ParseProgram()

		if len(p.Errors()) > 0 {
			printParseErrors(out, p.Errors())
			continue
		}

		result := evaluator.Eval(prog, env)
		if result == nil {
			continue
		}
		fmt.Fprintln(out, result.Inspect())
	}
}

func printParseErrors(out io.Writer, errors []string) {
	for _, msg := range errors {
		fmt.Fprintln(out, "parse error:", msg)
	}
}
