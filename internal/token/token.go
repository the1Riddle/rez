package token

type Type string

type Position struct {
	Line   int
	Column int
}

type Token struct {
	Type    Type
	Literal string
	Pos     Position
}

const (
	Illegal Type = "ILLEGAL"
	EOF     Type = "EOF"

	Ident  Type = "IDENT"
	Int    Type = "INT"
	String Type = "STRING"

	Assign   Type = "="
	Plus     Type = "+"
	Minus    Type = "-"
	Bang     Type = "!"
	Asterisk Type = "*"
	Slash    Type = "/"
	Percent  Type = "%"

	LT Type = "<"
	GT Type = ">"
	LE Type = "<="
	GE Type = ">="
	EQ Type = "=="
	NE Type = "!="

	And Type = "&&"
	Or  Type = "||"

	Comma     Type = ","
	Semicolon Type = ";"
	Colon     Type = ":"

	LParen Type = "("
	RParen Type = ")"
	LBrace Type = "{"
	RBrace Type = "}"

	Function Type = "FN"
	Let      Type = "LET"
	True     Type = "TRUE"
	False    Type = "FALSE"
	If       Type = "IF"
	Else     Type = "ELSE"
	Return   Type = "RETURN"
	While    Type = "WHILE"
	Print    Type = "PRINT"

	TypeInt    Type = "TYPE_INT"
	TypeBool   Type = "TYPE_BOOL"
	TypeString Type = "TYPE_STRING"
	TypeVoid   Type = "TYPE_VOID"
)

var keywords = map[string]Type{
	"func":   Function,
	"var":    Let,
	"let":    Let,
	"true":   True,
	"false":  False,
	"if":     If,
	"else":   Else,
	"return": Return,
	"while":  While,
	"int":    TypeInt,
	"bool":   TypeBool,
	"string": TypeString,
	"void":   TypeVoid,
}

func LookupIdent(ident string) Type {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return Ident
}
