package evaluator

import (
	"testing"

	"github.com/RYOTA-KOBA/golang-interpreter/lexer"
	"github.com/RYOTA-KOBA/golang-interpreter/object"
	"github.com/RYOTA-KOBA/golang-interpreter/parser"
)

func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	prog := p.ParseProgram()
	env := object.NewEnvironment()
	return Eval(prog, env)
}

func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
	}
	for _, tt := range tests {
		result := testEval(tt.input)
		testIntegerObject(t, result, tt.expected)
	}
}

func testIntegerObject(t *testing.T, obj object.Object, want int64) bool {
	t.Helper()
	result, ok := obj.(*object.Integer)
	if !ok {
		t.Errorf("object is not Integer, got %T (%+v)", obj, obj)
		return false
	}
	if result.Value != want {
		t.Errorf("Integer.Value: want %d, got %d", want, result.Value)
		return false
	}
	return true
}

func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 == 1", true},
		{"1 != 1", false},
		{"true == true", true},
		{"true == false", false},
		{"true != false", true},
		{"(1 < 2) == true", true},
		{"(1 > 2) == false", true},
	}
	for _, tt := range tests {
		result := testEval(tt.input)
		testBooleanObject(t, result, tt.expected)
	}
}

func testBooleanObject(t *testing.T, obj object.Object, want bool) bool {
	t.Helper()
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Errorf("object is not Boolean, got %T (%+v)", obj, obj)
		return false
	}
	if result.Value != want {
		t.Errorf("Boolean.Value: want %t, got %t", want, result.Value)
		return false
	}
	return true
}

func TestBangOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"!true", false},
		{"!false", true},
		{"!!true", true},
	}
	for _, tt := range tests {
		result := testEval(tt.input)
		testBooleanObject(t, result, tt.expected)
	}
}

func TestEvalStringExpression(t *testing.T) {
	input := `"hello" + " " + "world"`
	result := testEval(input)
	s, ok := result.(*object.String)
	if !ok {
		t.Fatalf("object is not String, got %T", result)
	}
	if s.Value != "hello world" {
		t.Errorf("String.Value: want %q, got %q", "hello world", s.Value)
	}
}

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let a = 5; a;", 5},
		{"let a = 5 * 5; a;", 25},
		{"let a = 5; let b = a; b;", 5},
		{"let a = 5; let b = a; let c = a + b + 5; c;", 15},
	}
	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"return 10;", 10},
		{"return 10; 9;", 10},
		{"return 2 * 5; 9;", 10},
		{"9; return 2 * 5; 9;", 10},
	}
	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"if (true) { 10 }", 10},
		{"if (false) { 10 }", nil},
		{"if (1 < 2) { 10 }", 10},
		{"if (1 > 2) { 10 }", nil},
		{"if (1 > 2) { 10 } else { 20 }", 20},
		{"if (1 < 2) { 10 } else { 20 }", 10},
	}
	for _, tt := range tests {
		result := testEval(tt.input)
		if tt.expected == nil {
			if result != NULL {
				t.Errorf("input %q: want NULL, got %T", tt.input, result)
			}
		} else {
			testIntegerObject(t, result, int64(tt.expected.(int)))
		}
	}
}

func TestFunctions(t *testing.T) {
	input := "let add = fn(x, y) { x + y; }; add(5, 3);"
	testIntegerObject(t, testEval(input), 8)
}

func TestFunctionClosures(t *testing.T) {
	input := `
let newAdder = fn(x) {
  fn(y) { x + y };
};
let addTwo = newAdder(2);
addTwo(3);
`
	testIntegerObject(t, testEval(input), 5)
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input   string
		message string
	}{
		{"5 + true;", "type mismatch: INTEGER + BOOLEAN"},
		{"5 + true; 5;", "type mismatch: INTEGER + BOOLEAN"},
		{"-true", "unknown operator: -BOOLEAN"},
		{"true + false;", "unknown operator: BOOLEAN + BOOLEAN"},
		{"foobar", "identifier not found: foobar"},
	}
	for _, tt := range tests {
		result := testEval(tt.input)
		errObj, ok := result.(*object.Error)
		if !ok {
			t.Errorf("input %q: expected Error, got %T", tt.input, result)
			continue
		}
		if errObj.Message != tt.message {
			t.Errorf("input %q: error message want %q, got %q", tt.input, tt.message, errObj.Message)
		}
	}
}
