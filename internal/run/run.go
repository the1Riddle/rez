package run

import (
	"fmt"
	"io"
	"strings"

	"github.com/the1Riddle/rez/internal/ast"
	"github.com/the1Riddle/rez/internal/eval"
	"github.com/the1Riddle/rez/internal/lexer"
	"github.com/the1Riddle/rez/internal/object"
	"github.com/the1Riddle/rez/internal/parser"
	"github.com/the1Riddle/rez/internal/token"
	"github.com/the1Riddle/rez/internal/typesys"
)

type Runner struct {
	env  *object.Environment
	eval *eval.Evaluator
}

func NewRunner(out io.Writer) *Runner {
	return &Runner{env: object.NewEnvironment(), eval: eval.New(out)}
}

func (r *Runner) Execute(source string) error {
	scriptMode := hasShebang(source)
	if scriptMode {
		source = trimShebangLine(source)
	}

	l := lexer.New(source)
	p := parser.New(l)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		return fmt.Errorf("syntax errors:\n%s", strings.Join(errs, "\n"))
	}
	if !scriptMode {
		var err error
		program, err = prepareEntrypointProgram(program)
		if err != nil {
			return err
		}
	}

	checker := typesys.New()
	if errs := checker.Check(program); len(errs) > 0 {
		return fmt.Errorf("type errors:\n%s", strings.Join(errs, "\n"))
	}

	_, err := r.eval.Eval(program, r.env)
	if err != nil {
		return fmt.Errorf("runtime error: %w", err)
	}
	return nil
}

func hasShebang(source string) bool {
	return strings.HasPrefix(source, "#!")
}

func trimShebangLine(source string) string {
	if i := strings.IndexByte(source, '\n'); i >= 0 {
		return source[i+1:]
	}
	return ""
}

func prepareEntrypointProgram(program *ast.Program) (*ast.Program, error) {
	var mainFn *ast.FunctionStatement
	for _, stmt := range program.Statements {
		fn, ok := stmt.(*ast.FunctionStatement)
		if !ok {
			pos := stmt.Pos()
			return nil, fmt.Errorf("entrypoint files may only contain function declarations (line %d:%d)", pos.Line, pos.Column)
		}
		if fn.Name.Value == "main" {
			if mainFn != nil {
				pos := fn.Pos()
				return nil, fmt.Errorf("multiple main functions declared (line %d:%d)", pos.Line, pos.Column)
			}
			mainFn = fn
		}
	}
	if mainFn == nil {
		return nil, fmt.Errorf("missing entrypoint: expected `func main() {}` or `func main() void {}`")
	}
	if len(mainFn.Parameters) != 0 || mainFn.ReturnType.Value != "void" {
		pos := mainFn.Pos()
		return nil, fmt.Errorf("invalid main signature at line %d:%d: expected `func main() {}` or `func main() void {}`", pos.Line, pos.Column)
	}

	statements := append([]ast.Statement{}, program.Statements...)
	mainIdent := &ast.Identifier{Token: token.Token{Type: token.Ident, Literal: "main", Pos: mainFn.Name.Pos()}, Value: "main"}
	mainCall := &ast.CallExpression{Token: token.Token{Type: token.LParen, Literal: "(", Pos: mainFn.Name.Pos()}, Function: mainIdent}
	statements = append(statements, &ast.ExpressionStatement{Token: mainIdent.Token, Expression: mainCall})
	return &ast.Program{Statements: statements}, nil
}
