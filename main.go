package main

import (
	"fmt"
	"os"

	"github.com/RYOTA-KOBA/golang-interpreter/repl"
)

func main() {
	fmt.Println("Golang Interpreter REPL")
	fmt.Println("Type expressions to evaluate. Ctrl+D to exit.")
	repl.Start(os.Stdin, os.Stdout)
}
