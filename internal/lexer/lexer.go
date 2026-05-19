package lexer

import (
	"strings"

	"github.com/the1Riddle/rez/internal/token"
)

type Lexer struct {
	input        []rune
	position     int
	readPosition int
	ch           rune
	line         int
	column       int
}

func New(input string) *Lexer {
	l := &Lexer{input: []rune(input), line: 1}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespaceAndComments()

	pos := token.Position{Line: l.line, Column: l.column}

	var tok token.Token
	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.EQ, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = newToken(token.Assign, l.ch, pos)
		}
	case '+':
		tok = newToken(token.Plus, l.ch, pos)
	case '-':
		tok = newToken(token.Minus, l.ch, pos)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.NE, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = newToken(token.Bang, l.ch, pos)
		}
	case '*':
		tok = newToken(token.Asterisk, l.ch, pos)
	case '/':
		tok = newToken(token.Slash, l.ch, pos)
	case '%':
		tok = newToken(token.Percent, l.ch, pos)
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.LE, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = newToken(token.LT, l.ch, pos)
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.GE, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = newToken(token.GT, l.ch, pos)
		}
	case '&':
		if l.peekChar() == '&' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.And, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = token.Token{Type: token.Illegal, Literal: string(l.ch), Pos: pos}
		}
	case '|':
		if l.peekChar() == '|' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.Or, Literal: string(ch) + string(l.ch), Pos: pos}
		} else {
			tok = token.Token{Type: token.Illegal, Literal: string(l.ch), Pos: pos}
		}
	case ';':
		tok = newToken(token.Semicolon, l.ch, pos)
	case ',':
		tok = newToken(token.Comma, l.ch, pos)
	case ':':
		tok = newToken(token.Colon, l.ch, pos)
	case '(':
		tok = newToken(token.LParen, l.ch, pos)
	case ')':
		tok = newToken(token.RParen, l.ch, pos)
	case '{':
		tok = newToken(token.LBrace, l.ch, pos)
	case '}':
		tok = newToken(token.RBrace, l.ch, pos)
	case '"':
		tok.Type = token.String
		tok.Literal = l.readString()
		tok.Pos = pos
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
		tok.Pos = pos
	default:
		if isLetter(l.ch) {
			lit := l.readIdentifier()
			return token.Token{Type: token.LookupIdent(lit), Literal: lit, Pos: pos}
		}
		if isDigit(l.ch) {
			return token.Token{Type: token.Int, Literal: l.readNumber(), Pos: pos}
		}
		tok = token.Token{Type: token.Illegal, Literal: string(l.ch), Pos: pos}
	}

	l.readChar()
	return tok
}

func newToken(tokenType token.Type, ch rune, pos token.Position) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch), Pos: pos}
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
		l.position = l.readPosition
		return
	}
	l.ch = l.input[l.readPosition]
	l.position = l.readPosition
	l.readPosition++
	if l.ch == '\n' {
		l.line++
		l.column = 0
	} else {
		l.column++
	}
}

func (l *Lexer) peekChar() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return string(l.input[position:l.position])
}

func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return string(l.input[position:l.position])
}

func (l *Lexer) readString() string {
	var b strings.Builder
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
		if l.ch == '\\' {
			switch l.peekChar() {
			case 'n':
				l.readChar()
				b.WriteRune('\n')
				continue
			case 't':
				l.readChar()
				b.WriteRune('\t')
				continue
			case '"':
				l.readChar()
				b.WriteRune('"')
				continue
			case '\\':
				l.readChar()
				b.WriteRune('\\')
				continue
			}
		}
		b.WriteRune(l.ch)
	}
	return b.String()
}

func (l *Lexer) skipWhitespaceAndComments() {
	for {
		if l.ch == '/' && l.peekChar() == '/' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
		}
		if l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
			l.readChar()
			continue
		}
		break
	}
}

func isLetter(ch rune) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch rune) bool {
	return '0' <= ch && ch <= '9'
}
