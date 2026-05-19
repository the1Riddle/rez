package typesys

import (
	"fmt"

	"github.com/the1Riddle/rez/internal/ast"
	"github.com/the1Riddle/rez/internal/token"
)

type Type string

const (
	IntType    Type = "int"
	BoolType   Type = "bool"
	StringType Type = "string"
	VoidType   Type = "void"
	Unknown    Type = "unknown"
)

type FuncSignature struct {
	Params []Type
	Return Type
}

type scope struct {
	vars  map[string]Type
	funcs map[string]FuncSignature
	outer *scope
}

func newScope(outer *scope) *scope {
	return &scope{vars: map[string]Type{}, funcs: map[string]FuncSignature{}, outer: outer}
}

type Checker struct {
	errors []string
	root   *scope
}

func New() *Checker {
	return &Checker{root: newScope(nil)}
}

func (c *Checker) Check(program *ast.Program) []string {
	c.errors = nil

	for _, stmt := range program.Statements {
		if fn, ok := stmt.(*ast.FunctionStatement); ok {
			sig := FuncSignature{Return: c.parseType(fn.ReturnType.Value)}
			for _, p := range fn.Parameters {
				sig.Params = append(sig.Params, c.parseType(p.Type.Value))
			}
			c.root.funcs[fn.Name.Value] = sig
		}
	}

	c.checkStatements(program.Statements, c.root, VoidType)
	return c.errors
}

func (c *Checker) checkStatements(stmts []ast.Statement, sc *scope, expectedReturn Type) {
	for _, stmt := range stmts {
		c.checkStatement(stmt, sc, expectedReturn)
	}
}

func (c *Checker) checkStatement(stmt ast.Statement, sc *scope, expectedReturn Type) {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		decl := c.parseType(s.Type.Value)
		val := c.checkExpr(s.Value, sc)
		if decl != val {
			c.addErr(s.Pos(), "cannot assign %s to variable %s of type %s", val, s.Name.Value, decl)
		}
		sc.vars[s.Name.Value] = decl
	case *ast.AssignStatement:
		decl, ok := c.lookupVar(sc, s.Name.Value)
		if !ok {
			c.addErr(s.Pos(), "undefined variable %s", s.Name.Value)
			return
		}
		val := c.checkExpr(s.Value, sc)
		if decl != val {
			c.addErr(s.Pos(), "cannot assign %s to variable %s of type %s", val, s.Name.Value, decl)
		}
	case *ast.ReturnStatement:
		ret := VoidType
		if s.ReturnValue != nil {
			ret = c.checkExpr(s.ReturnValue, sc)
		}
		if ret != expectedReturn {
			c.addErr(s.Pos(), "return type mismatch: got %s, expected %s", ret, expectedReturn)
		}
	case *ast.IfStatement:
		cond := c.checkExpr(s.Condition, sc)
		if cond != BoolType {
			c.addErr(s.Pos(), "if condition must be bool, got %s", cond)
		}
		c.checkStatements(s.Consequence.Statements, newScope(sc), expectedReturn)
		if s.Alternative != nil {
			c.checkStatements(s.Alternative.Statements, newScope(sc), expectedReturn)
		}
	case *ast.WhileStatement:
		cond := c.checkExpr(s.Condition, sc)
		if cond != BoolType {
			c.addErr(s.Pos(), "while condition must be bool, got %s", cond)
		}
		c.checkStatements(s.Body.Statements, newScope(sc), expectedReturn)
	case *ast.FunctionStatement:
		fnScope := newScope(c.root)
		for _, p := range s.Parameters {
			fnScope.vars[p.Name.Value] = c.parseType(p.Type.Value)
		}
		retType := c.parseType(s.ReturnType.Value)
		c.checkStatements(s.Body.Statements, fnScope, retType)
	case *ast.BlockStatement:
		c.checkStatements(s.Statements, newScope(sc), expectedReturn)
	case *ast.ExpressionStatement:
		_ = c.checkExpr(s.Expression, sc)
	}
}

func (c *Checker) checkExpr(expr ast.Expression, sc *scope) Type {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return IntType
	case *ast.StringLiteral:
		return StringType
	case *ast.BooleanLiteral:
		return BoolType
	case *ast.Identifier:
		if t, ok := c.lookupVar(sc, e.Value); ok {
			return t
		}
		if _, ok := c.lookupFunc(sc, e.Value); ok {
			return VoidType
		}
		c.addErr(e.Pos(), "undefined identifier %s", e.Value)
		return Unknown
	case *ast.PrefixExpression:
		r := c.checkExpr(e.Right, sc)
		switch e.Operator {
		case "-":
			if r != IntType {
				c.addErr(e.Pos(), "operator - requires int, got %s", r)
			}
			return IntType
		case "!":
			if r != BoolType {
				c.addErr(e.Pos(), "operator ! requires bool, got %s", r)
			}
			return BoolType
		}
	case *ast.InfixExpression:
		left := c.checkExpr(e.Left, sc)
		right := c.checkExpr(e.Right, sc)
		switch e.Operator {
		case "+", "-", "*", "/", "%":
			if e.Operator == "+" && left == StringType && right == StringType {
				return StringType
			}
			if left != IntType || right != IntType {
				c.addErr(e.Pos(), "operator %s requires int operands, got %s and %s", e.Operator, left, right)
			}
			return IntType
		case "<", "<=", ">", ">=":
			if left != IntType || right != IntType {
				c.addErr(e.Pos(), "operator %s requires int operands, got %s and %s", e.Operator, left, right)
			}
			return BoolType
		case "==", "!=":
			if left != right {
				c.addErr(e.Pos(), "operator %s requires matching types, got %s and %s", e.Operator, left, right)
			}
			return BoolType
		case "&&", "||":
			if left != BoolType || right != BoolType {
				c.addErr(e.Pos(), "operator %s requires bool operands, got %s and %s", e.Operator, left, right)
			}
			return BoolType
		}
	case *ast.CallExpression:
		ident, ok := e.Function.(*ast.Identifier)
		if !ok {
			c.addErr(e.Pos(), "only named functions can be called")
			return Unknown
		}
		sig, ok := c.lookupFunc(sc, ident.Value)
		if !ok {
			if ident.Value == "len" {
				if len(e.Arguments) != 1 {
					c.addErr(e.Pos(), "len expects 1 argument")
					return Unknown
				}
				argType := c.checkExpr(e.Arguments[0], sc)
				if argType != StringType {
					c.addErr(e.Pos(), "len expects string argument, got %s", argType)
				}
				return IntType
			}
			if ident.Value == "print" {
				for _, arg := range e.Arguments {
					_ = c.checkExpr(arg, sc)
				}
				return VoidType
			}
			c.addErr(e.Pos(), "undefined function %s", ident.Value)
			return Unknown
		}
		if len(sig.Params) != len(e.Arguments) {
			c.addErr(e.Pos(), "function %s expects %d arguments, got %d", ident.Value, len(sig.Params), len(e.Arguments))
			return sig.Return
		}
		for i, arg := range e.Arguments {
			got := c.checkExpr(arg, sc)
			if got != sig.Params[i] {
				c.addErr(e.Pos(), "argument %d of %s: expected %s, got %s", i+1, ident.Value, sig.Params[i], got)
			}
		}
		return sig.Return
	}
	return Unknown
}

func (c *Checker) parseType(s string) Type {
	switch s {
	case "int":
		return IntType
	case "bool":
		return BoolType
	case "string":
		return StringType
	case "void":
		return VoidType
	default:
		return Unknown
	}
}

func (c *Checker) lookupVar(sc *scope, name string) (Type, bool) {
	for s := sc; s != nil; s = s.outer {
		if t, ok := s.vars[name]; ok {
			return t, true
		}
	}
	return Unknown, false
}

func (c *Checker) lookupFunc(sc *scope, name string) (FuncSignature, bool) {
	for s := sc; s != nil; s = s.outer {
		if f, ok := s.funcs[name]; ok {
			return f, true
		}
	}
	return FuncSignature{}, false
}

func (c *Checker) addErr(pos token.Position, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	c.errors = append(c.errors, fmt.Sprintf("line %d:%d: %s", pos.Line, pos.Column, msg))
}
