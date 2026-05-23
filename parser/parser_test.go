package parser

import (
	"fmt"
	"testing"

	"github.com/RYOTA-KOBA/golang-interpreter/ast"
	"github.com/RYOTA-KOBA/golang-interpreter/lexer"
)

func checkParserErrors(t *testing.T, p *Parser) {
	t.Helper()
	for _, e := range p.Errors() {
		t.Errorf("parser error: %s", e)
	}
	if len(p.Errors()) > 0 {
		t.FailNow()
	}
}

func testIntegerLiteral(t *testing.T, expr ast.Expression, want int64) bool {
	t.Helper()
	il, ok := expr.(*ast.IntegerLiteral)
	if !ok {
		t.Errorf("expr is not *ast.IntegerLiteral, got %T", expr)
		return false
	}
	if il.Value != want {
		t.Errorf("IntegerLiteral.Value: want %d, got %d", want, il.Value)
		return false
	}
	return true
}

func TestIntegerLiteralExpression(t *testing.T) {
	input := "5;"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	stmt, ok := prog.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("not ExpressionStatement, got %T", prog.Statements[0])
	}
	testIntegerLiteral(t, stmt.Expression, 5)
}

func TestPrefixExpressions(t *testing.T) {
	tests := []struct {
		input    string
		operator string
		value    int64
	}{
		{"-5;", "-", 5},
	}
	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		prog := p.ParseProgram()
		checkParserErrors(t, p)

		if len(prog.Statements) != 1 {
			t.Fatalf("want 1 statement, got %d", len(prog.Statements))
		}
		stmt := prog.Statements[0].(*ast.ExpressionStatement)
		pe, ok := stmt.Expression.(*ast.PrefixExpression)
		if !ok {
			t.Fatalf("not PrefixExpression, got %T", stmt.Expression)
		}
		if pe.Operator != tt.operator {
			t.Errorf("operator: want %s, got %s", tt.operator, pe.Operator)
		}
		testIntegerLiteral(t, pe.Right, tt.value)
	}
}

func TestInfixExpressions(t *testing.T) {
	tests := []struct {
		input    string
		left     int64
		operator string
		right    int64
	}{
		{"5 + 3;", 5, "+", 3},
		{"5 - 3;", 5, "-", 3},
		{"5 * 3;", 5, "*", 3},
		{"5 / 3;", 5, "/", 3},
		{"5 > 3;", 5, ">", 3},
		{"5 < 3;", 5, "<", 3},
	}
	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		prog := p.ParseProgram()
		checkParserErrors(t, p)

		if len(prog.Statements) != 1 {
			t.Fatalf("%s: want 1 statement, got %d", tt.input, len(prog.Statements))
		}
		stmt := prog.Statements[0].(*ast.ExpressionStatement)
		ie, ok := stmt.Expression.(*ast.InfixExpression)
		if !ok {
			t.Fatalf("not InfixExpression, got %T", stmt.Expression)
		}
		testIntegerLiteral(t, ie.Left, tt.left)
		if ie.Operator != tt.operator {
			t.Errorf("operator: want %s, got %s", tt.operator, ie.Operator)
		}
		testIntegerLiteral(t, ie.Right, tt.right)
	}
}

func TestOperatorPrecedence(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"5 + 3 * 2", "(5 + (3 * 2))"},
		{"5 * 3 + 2", "((5 * 3) + 2)"},
		{"(5 + 3) * 2", "((5 + 3) * 2)"},
		{"-5 + 3", "((-5) + 3)"},
	}
	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		prog := p.ParseProgram()
		checkParserErrors(t, p)

		got := prog.String()
		if got != tt.expected {
			t.Errorf("input %q: want %q, got %q", tt.input, tt.expected, got)
		}
	}
}

// compile-time check that fmt is used
var _ = fmt.Sprintf
