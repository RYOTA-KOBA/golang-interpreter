# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

A Go interpreter written in Go. The project is in early development — no module or source code exists yet.

## Setup

Initialize the Go module before adding any packages:

```bash
go mod init github.com/RYOTA-KOBA/golang-interpreter
```

## Commands

Once the module is initialized, standard Go commands apply:

```bash
go build ./...          # build all packages
go test ./...           # run all tests
go test ./... -run Foo  # run a single test by name
go vet ./...            # static analysis
```

## Typical Interpreter Architecture

For a tree-walking interpreter, expect these layers to emerge:

- **Lexer** (`lexer/`) — tokenizes raw source text into a token stream
- **Parser** (`parser/`) — consumes tokens and builds an AST
- **AST** (`ast/`) — node types representing the grammar
- **Evaluator** (`evaluator/`) — walks the AST and produces values
- **Object system** (`object/`) — runtime value types (integers, strings, functions, etc.)
- **REPL** (`repl/`) — interactive read-eval-print loop entry point
- **cmd/main.go** — CLI entry point
