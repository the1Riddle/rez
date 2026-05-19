package lexer

import (
	"testing"

	"github.com/the1Riddle/rez/internal/token"
)

func TestNextToken(t *testing.T) {
	input := `var x: int = 5;
var y: string = "hi";
if (x >= 5 && true) { print(y); }
// comment
x = x + 1;
`

	tests := []struct {
		typ token.Type
		lit string
	}{
		{token.Let, "var"}, {token.Ident, "x"}, {token.Colon, ":"}, {token.TypeInt, "int"}, {token.Assign, "="}, {token.Int, "5"}, {token.Semicolon, ";"},
		{token.Let, "var"}, {token.Ident, "y"}, {token.Colon, ":"}, {token.TypeString, "string"}, {token.Assign, "="}, {token.String, "hi"}, {token.Semicolon, ";"},
		{token.If, "if"}, {token.LParen, "("}, {token.Ident, "x"}, {token.GE, ">="}, {token.Int, "5"}, {token.And, "&&"}, {token.True, "true"}, {token.RParen, ")"}, {token.LBrace, "{"}, {token.Ident, "print"}, {token.LParen, "("}, {token.Ident, "y"}, {token.RParen, ")"}, {token.Semicolon, ";"}, {token.RBrace, "}"},
		{token.Ident, "x"}, {token.Assign, "="}, {token.Ident, "x"}, {token.Plus, "+"}, {token.Int, "1"}, {token.Semicolon, ";"},
		{token.EOF, ""},
	}

	l := New(input)
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.typ || tok.Literal != tt.lit {
			t.Fatalf("tests[%d] wrong token. got=(%q,%q), want=(%q,%q)", i, tok.Type, tok.Literal, tt.typ, tt.lit)
		}
	}
}
