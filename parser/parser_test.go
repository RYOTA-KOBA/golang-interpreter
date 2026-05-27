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

func testIdentifier(t *testing.T, expr ast.Expression, want string) bool {
	t.Helper()
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Errorf("expr is not *ast.Identifier, got %T", expr)
		return false
	}
	if id.Value != want {
		t.Errorf("Identifier.Value: want %s, got %s", want, id.Value)
		return false
	}
	return true
}

func testBooleanLiteral(t *testing.T, expr ast.Expression, want bool) bool {
	t.Helper()
	b, ok := expr.(*ast.Boolean)
	if !ok {
		t.Errorf("expr is not *ast.Boolean, got %T", expr)
		return false
	}
	if b.Value != want {
		t.Errorf("Boolean.Value: want %t, got %t", want, b.Value)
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

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input string
		name  string
		value int64
	}{
		{"let x = 5;", "x", 5},
		{"let y = 10;", "y", 10},
	}
	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		prog := p.ParseProgram()
		checkParserErrors(t, p)

		if len(prog.Statements) != 1 {
			t.Fatalf("want 1 statement, got %d", len(prog.Statements))
		}
		ls, ok := prog.Statements[0].(*ast.LetStatement)
		if !ok {
			t.Fatalf("not LetStatement, got %T", prog.Statements[0])
		}
		if ls.Name.Value != tt.name {
			t.Errorf("name: want %s, got %s", tt.name, ls.Name.Value)
		}
		testIntegerLiteral(t, ls.Value, tt.value)
	}
}

func TestReturnStatements(t *testing.T) {
	input := "return 5;"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	rs, ok := prog.Statements[0].(*ast.ReturnStatement)
	if !ok {
		t.Fatalf("not ReturnStatement, got %T", prog.Statements[0])
	}
	testIntegerLiteral(t, rs.ReturnValue, 5)
}

func TestBooleanExpression(t *testing.T) {
	tests := []struct {
		input string
		value bool
	}{
		{"true;", true},
		{"false;", false},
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
		testBooleanLiteral(t, stmt.Expression, tt.value)
	}
}

func TestStringLiteralExpression(t *testing.T) {
	input := `"hello world";`
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	sl, ok := stmt.Expression.(*ast.StringLiteral)
	if !ok {
		t.Fatalf("not StringLiteral, got %T", stmt.Expression)
	}
	if sl.Value != "hello world" {
		t.Errorf("StringLiteral.Value: want %q, got %q", "hello world", sl.Value)
	}
}

func TestIfExpression(t *testing.T) {
	input := "if (x < y) { x }"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	ie, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("not IfExpression, got %T", stmt.Expression)
	}
	cond, ok := ie.Condition.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("condition not InfixExpression, got %T", ie.Condition)
	}
	testIdentifier(t, cond.Left, "x")
	if cond.Operator != "<" {
		t.Errorf("operator: want <, got %s", cond.Operator)
	}
	testIdentifier(t, cond.Right, "y")
	if len(ie.Consequence.Statements) != 1 {
		t.Fatalf("consequence: want 1 statement, got %d", len(ie.Consequence.Statements))
	}
	testIdentifier(t, ie.Consequence.Statements[0].(*ast.ExpressionStatement).Expression, "x")
	if ie.Alternative != nil {
		t.Errorf("expected no alternative, got one")
	}
}

func TestIfElseExpression(t *testing.T) {
	input := "if (x < y) { x } else { y }"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	ie := stmt.Expression.(*ast.IfExpression)
	if ie.Alternative == nil {
		t.Fatal("expected alternative, got nil")
	}
	testIdentifier(t, ie.Alternative.Statements[0].(*ast.ExpressionStatement).Expression, "y")
}

func TestFunctionLiteral(t *testing.T) {
	input := "fn(x, y) { x + y; }"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	fl, ok := stmt.Expression.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("not FunctionLiteral, got %T", stmt.Expression)
	}
	if len(fl.Parameters) != 2 {
		t.Fatalf("want 2 parameters, got %d", len(fl.Parameters))
	}
	testIdentifier(t, fl.Parameters[0], "x")
	testIdentifier(t, fl.Parameters[1], "y")
	if len(fl.Body.Statements) != 1 {
		t.Fatalf("want 1 body statement, got %d", len(fl.Body.Statements))
	}
}

func TestFunctionLiteralNoParams(t *testing.T) {
	input := "fn() { 5 }"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	fl := stmt.Expression.(*ast.FunctionLiteral)
	if len(fl.Parameters) != 0 {
		t.Fatalf("want 0 parameters, got %d", len(fl.Parameters))
	}
}

func TestCallExpression(t *testing.T) {
	input := "add(1, 2 * 3);"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	if len(prog.Statements) != 1 {
		t.Fatalf("want 1 statement, got %d", len(prog.Statements))
	}
	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	ce, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("not CallExpression, got %T", stmt.Expression)
	}
	testIdentifier(t, ce.Function, "add")
	if len(ce.Arguments) != 2 {
		t.Fatalf("want 2 arguments, got %d", len(ce.Arguments))
	}
	testIntegerLiteral(t, ce.Arguments[0], 1)
	ie, ok := ce.Arguments[1].(*ast.InfixExpression)
	if !ok {
		t.Fatalf("second arg not InfixExpression, got %T", ce.Arguments[1])
	}
	testIntegerLiteral(t, ie.Left, 2)
	testIntegerLiteral(t, ie.Right, 3)
}

func TestCallExpressionNoArgs(t *testing.T) {
	input := "myFunc();"
	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := prog.Statements[0].(*ast.ExpressionStatement)
	ce := stmt.Expression.(*ast.CallExpression)
	testIdentifier(t, ce.Function, "myFunc")
	if len(ce.Arguments) != 0 {
		t.Fatalf("want 0 arguments, got %d", len(ce.Arguments))
	}
}

// compile-time check that fmt is used
var _ = fmt.Sprintf
