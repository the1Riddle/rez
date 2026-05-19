package object

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/the1Riddle/rez/internal/ast"
)

type ObjectType string

const (
	IntegerObj     ObjectType = "INTEGER"
	BooleanObj     ObjectType = "BOOLEAN"
	StringObj      ObjectType = "STRING"
	NullObj        ObjectType = "NULL"
	ReturnValueObj ObjectType = "RETURN_VALUE"
	FunctionObj    ObjectType = "FUNCTION"
	BuiltinObj     ObjectType = "BUILTIN"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type Integer struct{ Value int64 }

func (i *Integer) Type() ObjectType { return IntegerObj }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }

type Boolean struct{ Value bool }

func (b *Boolean) Type() ObjectType { return BooleanObj }
func (b *Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }

type String struct{ Value string }

func (s *String) Type() ObjectType { return StringObj }
func (s *String) Inspect() string  { return s.Value }

type Null struct{}

func (n *Null) Type() ObjectType { return NullObj }
func (n *Null) Inspect() string  { return "null" }

type ReturnValue struct{ Value Object }

func (rv *ReturnValue) Type() ObjectType { return ReturnValueObj }
func (rv *ReturnValue) Inspect() string  { return rv.Value.Inspect() }

type Function struct {
	Parameters []*ast.Parameter
	Body       *ast.BlockStatement
	Env        *Environment
}

func (f *Function) Type() ObjectType { return FunctionObj }
func (f *Function) Inspect() string {
	var out bytes.Buffer
	params := make([]string, 0, len(f.Parameters))
	for _, p := range f.Parameters {
		params = append(params, p.Name.String()+" "+p.Type.String())
	}
	out.WriteString("func(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") ")
	out.WriteString(f.Body.String())
	return out.String()
}

type BuiltinFunction func(args ...Object) (Object, error)

type Builtin struct{ Fn BuiltinFunction }

func (b *Builtin) Type() ObjectType { return BuiltinObj }
func (b *Builtin) Inspect() string  { return "builtin function" }
