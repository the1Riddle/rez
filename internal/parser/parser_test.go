package parser

import (
	"strings"
	"testing"

	"github.com/the1Riddle/rez/internal/ast"
	"github.com/the1Riddle/rez/internal/lexer"
)

func TestParseFunctionAndControlFlow(t *testing.T) {
	input := `func add(a, b int) int { return a + b; }
var x: int = 1;
while (x < 3) { x = x + 1; }
if (x == 3) { print("ok"); } else { print("bad"); }
`

	p := New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parser errors: %s", strings.Join(p.Errors(), "; "))
	}
	if len(program.Statements) != 4 {
		t.Fatalf("expected 4 statements, got %d", len(program.Statements))
	}
	if _, ok := program.Statements[0].(*ast.FunctionStatement); !ok {
		t.Fatalf("expected function statement")
	}
	if _, ok := program.Statements[2].(*ast.WhileStatement); !ok {
		t.Fatalf("expected while statement")
	}
	if _, ok := program.Statements[3].(*ast.IfStatement); !ok {
		t.Fatalf("expected if statement")
	}
}

func TestOperatorPrecedenceParsing(t *testing.T) {
	input := `var x: int = 1 + 2 * 3;
`
	p := New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parser errors: %s", strings.Join(p.Errors(), "; "))
	}
	got := program.String()
	want := `var x: int = (1 + (2 * 3));`
	if got != want {
		t.Fatalf("wrong string form. got=%q want=%q", got, want)
	}
}

func TestParseFunctionWithoutReturnTypeDefaultsToVoid(t *testing.T) {
	input := `func main() { print("ok"); }`
	p := New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parser errors: %s", strings.Join(p.Errors(), "; "))
	}
	if len(program.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(program.Statements))
	}
	fn, ok := program.Statements[0].(*ast.FunctionStatement)
	if !ok {
		t.Fatalf("expected function statement")
	}
	if fn.ReturnType == nil || fn.ReturnType.Value != "void" {
		t.Fatalf("expected default void return type, got %#v", fn.ReturnType)
	}
}
