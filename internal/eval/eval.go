package eval

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/the1Riddle/rez/internal/ast"
	"github.com/the1Riddle/rez/internal/object"
)

var (
	TrueVal  = &object.Boolean{Value: true}
	FalseVal = &object.Boolean{Value: false}
	NullVal  = &object.Null{}
)

type Evaluator struct {
	out io.Writer
}

func New(out io.Writer) *Evaluator {
	return &Evaluator{out: out}
}

func (e *Evaluator) Eval(program *ast.Program, env *object.Environment) (object.Object, error) {
	result, err := e.evalStatements(program.Statements, env)
	if err != nil {
		return nil, err
	}
	if rv, ok := result.(*object.ReturnValue); ok {
		return rv.Value, nil
	}
	return result, nil
}

func (e *Evaluator) evalStatements(stmts []ast.Statement, env *object.Environment) (object.Object, error) {
	var result object.Object = NullVal
	for _, stmt := range stmts {
		res, err := e.evalStatement(stmt, env)
		if err != nil {
			return nil, err
		}
		result = res
		if result != nil {
			if result.Type() == object.ReturnValueObj {
				return result, nil
			}
		}
	}
	return result, nil
}

func (e *Evaluator) evalStatement(stmt ast.Statement, env *object.Environment) (object.Object, error) {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		val, err := e.evalExpression(s.Value, env)
		if err != nil {
			return nil, err
		}
		env.Set(s.Name.Value, val)
		return NullVal, nil
	case *ast.AssignStatement:
		val, err := e.evalExpression(s.Value, env)
		if err != nil {
			return nil, err
		}
		if !env.Assign(s.Name.Value, val) {
			return nil, fmt.Errorf("undefined variable %s", s.Name.Value)
		}
		return NullVal, nil
	case *ast.ReturnStatement:
		if s.ReturnValue == nil {
			return &object.ReturnValue{Value: NullVal}, nil
		}
		val, err := e.evalExpression(s.ReturnValue, env)
		if err != nil {
			return nil, err
		}
		return &object.ReturnValue{Value: val}, nil
	case *ast.ExpressionStatement:
		return e.evalExpression(s.Expression, env)
	case *ast.BlockStatement:
		return e.evalStatements(s.Statements, object.NewEnclosedEnvironment(env))
	case *ast.IfStatement:
		cond, err := e.evalExpression(s.Condition, env)
		if err != nil {
			return nil, err
		}
		if isTruthy(cond) {
			return e.evalStatement(s.Consequence, env)
		}
		if s.Alternative != nil {
			return e.evalStatement(s.Alternative, env)
		}
		return NullVal, nil
	case *ast.WhileStatement:
		for {
			cond, err := e.evalExpression(s.Condition, env)
			if err != nil {
				return nil, err
			}
			if !isTruthy(cond) {
				break
			}
			result, err := e.evalStatement(s.Body, env)
			if err != nil {
				return nil, err
			}
			if result != nil && result.Type() == object.ReturnValueObj {
				return result, nil
			}
		}
		return NullVal, nil
	case *ast.FunctionStatement:
		fn := &object.Function{Parameters: s.Parameters, Body: s.Body, Env: env}
		env.Set(s.Name.Value, fn)
		return NullVal, nil
	default:
		return nil, fmt.Errorf("unsupported statement %T", stmt)
	}
}

func (e *Evaluator) evalExpression(expr ast.Expression, env *object.Environment) (object.Object, error) {
	switch ex := expr.(type) {
	case *ast.IntegerLiteral:
		return &object.Integer{Value: ex.Value}, nil
	case *ast.StringLiteral:
		return &object.String{Value: ex.Value}, nil
	case *ast.BooleanLiteral:
		return nativeBoolToBooleanObject(ex.Value), nil
	case *ast.Identifier:
		if val, ok := env.Get(ex.Value); ok {
			return val, nil
		}
		if builtin, ok := e.builtinByName(ex.Value); ok {
			return builtin, nil
		}
		return nil, fmt.Errorf("undefined identifier %s", ex.Value)
	case *ast.PrefixExpression:
		right, err := e.evalExpression(ex.Right, env)
		if err != nil {
			return nil, err
		}
		return evalPrefixExpression(ex.Operator, right)
	case *ast.InfixExpression:
		left, err := e.evalExpression(ex.Left, env)
		if err != nil {
			return nil, err
		}
		right, err := e.evalExpression(ex.Right, env)
		if err != nil {
			return nil, err
		}
		return evalInfixExpression(ex.Operator, left, right)
	case *ast.CallExpression:
		fn, err := e.evalExpression(ex.Function, env)
		if err != nil {
			return nil, err
		}
		args := make([]object.Object, 0, len(ex.Arguments))
		for _, a := range ex.Arguments {
			arg, err := e.evalExpression(a, env)
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
		}
		return e.applyFunction(fn, args)
	default:
		return nil, fmt.Errorf("unsupported expression %T", expr)
	}
}

func (e *Evaluator) builtinByName(name string) (*object.Builtin, bool) {
	switch name {
	case "len":
		return &object.Builtin{Fn: func(args ...object.Object) (object.Object, error) {
			if len(args) != 1 {
				return nil, errors.New("len expects one argument")
			}
			s, ok := args[0].(*object.String)
			if !ok {
				return nil, errors.New("len expects a string")
			}
			return &object.Integer{Value: int64(len(s.Value))}, nil
		}}, true
	case "print":
		return &object.Builtin{Fn: func(args ...object.Object) (object.Object, error) {
			parts := make([]string, 0, len(args))
			for _, arg := range args {
				parts = append(parts, arg.Inspect())
			}
			if _, err := fmt.Fprintln(e.out, strings.Join(parts, " ")); err != nil {
				return nil, err
			}
			return NullVal, nil
		}}, true
	default:
		return nil, false
	}
}

func (e *Evaluator) applyFunction(fn object.Object, args []object.Object) (object.Object, error) {
	switch f := fn.(type) {
	case *object.Function:
		env := object.NewEnclosedEnvironment(f.Env)
		for i, p := range f.Parameters {
			env.Set(p.Name.Value, args[i])
		}
		result, err := e.evalStatement(f.Body, env)
		if err != nil {
			return nil, err
		}
		if rv, ok := result.(*object.ReturnValue); ok {
			return rv.Value, nil
		}
		return result, nil
	case *object.Builtin:
		return f.Fn(args...)
	default:
		return nil, fmt.Errorf("not a function: %s", fn.Type())
	}
}

func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return TrueVal
	}
	return FalseVal
}

func isTruthy(obj object.Object) bool {
	switch obj := obj.(type) {
	case *object.Boolean:
		return obj.Value
	case *object.Null:
		return false
	default:
		return true
	}
}

func evalPrefixExpression(operator string, right object.Object) (object.Object, error) {
	switch operator {
	case "!":
		return nativeBoolToBooleanObject(!isTruthy(right)), nil
	case "-":
		iv, ok := right.(*object.Integer)
		if !ok {
			return nil, fmt.Errorf("unknown operator: -%s", right.Type())
		}
		return &object.Integer{Value: -iv.Value}, nil
	default:
		return nil, fmt.Errorf("unknown operator: %s%s", operator, right.Type())
	}
}

func evalInfixExpression(operator string, left, right object.Object) (object.Object, error) {
	if left.Type() == object.IntegerObj && right.Type() == object.IntegerObj {
		return evalIntegerInfixExpression(operator, left.(*object.Integer).Value, right.(*object.Integer).Value)
	}
	if left.Type() == object.StringObj && right.Type() == object.StringObj && operator == "+" {
		return &object.String{Value: left.(*object.String).Value + right.(*object.String).Value}, nil
	}
	switch operator {
	case "==":
		return nativeBoolToBooleanObject(left.Inspect() == right.Inspect()), nil
	case "!=":
		return nativeBoolToBooleanObject(left.Inspect() != right.Inspect()), nil
	case "&&":
		lb, lok := left.(*object.Boolean)
		rb, rok := right.(*object.Boolean)
		if !lok || !rok {
			return nil, fmt.Errorf("operator && requires bool operands")
		}
		return nativeBoolToBooleanObject(lb.Value && rb.Value), nil
	case "||":
		lb, lok := left.(*object.Boolean)
		rb, rok := right.(*object.Boolean)
		if !lok || !rok {
			return nil, fmt.Errorf("operator || requires bool operands")
		}
		return nativeBoolToBooleanObject(lb.Value || rb.Value), nil
	default:
		return nil, fmt.Errorf("type mismatch: %s %s %s", left.Type(), operator, right.Type())
	}
}

func evalIntegerInfixExpression(operator string, left, right int64) (object.Object, error) {
	switch operator {
	case "+":
		return &object.Integer{Value: left + right}, nil
	case "-":
		return &object.Integer{Value: left - right}, nil
	case "*":
		return &object.Integer{Value: left * right}, nil
	case "/":
		if right == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return &object.Integer{Value: left / right}, nil
	case "%":
		if right == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}
		return &object.Integer{Value: left % right}, nil
	case "<":
		return nativeBoolToBooleanObject(left < right), nil
	case "<=":
		return nativeBoolToBooleanObject(left <= right), nil
	case ">":
		return nativeBoolToBooleanObject(left > right), nil
	case ">=":
		return nativeBoolToBooleanObject(left >= right), nil
	case "==":
		return nativeBoolToBooleanObject(left == right), nil
	case "!=":
		return nativeBoolToBooleanObject(left != right), nil
	default:
		return nil, fmt.Errorf("unknown operator: INTEGER %s INTEGER", operator)
	}
}
