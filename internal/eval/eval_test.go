package eval

import (
	"bytes"
	"strings"
	"testing"

	"github.com/the1Riddle/rez/internal/lexer"
	"github.com/the1Riddle/rez/internal/object"
	"github.com/the1Riddle/rez/internal/parser"
	"github.com/the1Riddle/rez/internal/typesys"
)

func TestEvaluatorProgram(t *testing.T) {
	src := `
func fib(n int) int {
  if (n <= 1) { return n; }
  return fib(n-1) + fib(n-2);
}
var result: int = fib(6);
print(result);
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parser errors: %s", strings.Join(p.Errors(), ", "))
	}
	c := typesys.New()
	if errs := c.Check(prog); len(errs) > 0 {
		t.Fatalf("type errors: %v", errs)
	}

	var out bytes.Buffer
	e := New(&out)
	_, err := e.Eval(prog, object.NewEnvironment())
	if err != nil {
		t.Fatalf("eval error: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "8" {
		t.Fatalf("wrong output got=%q want=%q", got, "8")
	}
}
