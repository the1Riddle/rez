package typesys

import (
	"strings"
	"testing"

	"github.com/the1Riddle/rez/internal/lexer"
	"github.com/the1Riddle/rez/internal/parser"
)

func TestCheckerValidProgram(t *testing.T) {
	src := `func add(a int, b int) int { return a + b; }
func show(v int) void { print(v); }
var x: int = add(1, 2);
show(x);
if (x == 3) { print("ok"); }
`
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parser errors: %s", strings.Join(p.Errors(), ", "))
	}
	c := New()
	errs := c.Check(prog)
	if len(errs) > 0 {
		t.Fatalf("unexpected type errors: %v", errs)
	}
}

func TestCheckerTypeError(t *testing.T) {
	src := `var x: int = "hi";`
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	c := New()
	errs := c.Check(prog)
	if len(errs) == 0 {
		t.Fatalf("expected type error")
	}
}
