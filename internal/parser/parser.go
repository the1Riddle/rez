package parser

import (
	"fmt"
	"strconv"

	"github.com/the1Riddle/rez/internal/ast"
	"github.com/the1Riddle/rez/internal/lexer"
	"github.com/the1Riddle/rez/internal/token"
)

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

const (
	_ int = iota
	lowest
	orPrec
	andPrec
	equals
	lessgreater
	sum
	product
	prefix
	call
)

var precedences = map[token.Type]int{
	token.Or:       orPrec,
	token.And:      andPrec,
	token.EQ:       equals,
	token.NE:       equals,
	token.LT:       lessgreater,
	token.LE:       lessgreater,
	token.GT:       lessgreater,
	token.GE:       lessgreater,
	token.Plus:     sum,
	token.Minus:    sum,
	token.Slash:    product,
	token.Asterisk: product,
	token.Percent:  product,
	token.LParen:   call,
}

type Parser struct {
	l      *lexer.Lexer
	errors []string

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.Type]prefixParseFn
	infixParseFns  map[token.Type]infixParseFn
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, errors: []string{}}

	p.prefixParseFns = map[token.Type]prefixParseFn{}
	p.registerPrefix(token.Ident, p.parseIdentifier)
	p.registerPrefix(token.Int, p.parseIntegerLiteral)
	p.registerPrefix(token.String, p.parseStringLiteral)
	p.registerPrefix(token.True, p.parseBoolean)
	p.registerPrefix(token.False, p.parseBoolean)
	p.registerPrefix(token.Bang, p.parsePrefixExpression)
	p.registerPrefix(token.Minus, p.parsePrefixExpression)
	p.registerPrefix(token.LParen, p.parseGroupedExpression)

	p.infixParseFns = map[token.Type]infixParseFn{}
	p.registerInfix(token.Plus, p.parseInfixExpression)
	p.registerInfix(token.Minus, p.parseInfixExpression)
	p.registerInfix(token.Slash, p.parseInfixExpression)
	p.registerInfix(token.Asterisk, p.parseInfixExpression)
	p.registerInfix(token.Percent, p.parseInfixExpression)
	p.registerInfix(token.EQ, p.parseInfixExpression)
	p.registerInfix(token.NE, p.parseInfixExpression)
	p.registerInfix(token.LT, p.parseInfixExpression)
	p.registerInfix(token.LE, p.parseInfixExpression)
	p.registerInfix(token.GT, p.parseInfixExpression)
	p.registerInfix(token.GE, p.parseInfixExpression)
	p.registerInfix(token.And, p.parseInfixExpression)
	p.registerInfix(token.Or, p.parseInfixExpression)
	p.registerInfix(token.LParen, p.parseCallExpression)

	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) Errors() []string { return p.errors }

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	for p.curToken.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.Let:
		return p.parseLetStatement()
	case token.Return:
		return p.parseReturnStatement()
	case token.If:
		return p.parseIfStatement()
	case token.While:
		return p.parseWhileStatement()
	case token.Function:
		return p.parseFunctionStatement()
	case token.LBrace:
		return p.parseBlockStatement()
	case token.Ident:
		if p.peekTokenIs(token.Assign) {
			return p.parseAssignStatement()
		}
		fallthrough
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseLetStatement() ast.Statement {
	stmt := &ast.LetStatement{Token: p.curToken}

	if !p.expectPeek(token.Ident) {
		p.synchronize()
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	if p.peekTokenIs(token.Colon) {
		p.nextToken()
	}
	if !p.expectPeekTypeToken() {
		p.synchronize()
		return nil
	}
	stmt.Type = &ast.TypeName{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(token.Assign) {
		p.synchronize()
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(lowest)
	if !p.expectPeek(token.Semicolon) {
		p.synchronize()
		return nil
	}
	return stmt
}

func (p *Parser) parseAssignStatement() ast.Statement {
	nameTok := p.curToken
	stmt := &ast.AssignStatement{Token: p.peekToken, Name: &ast.Identifier{Token: nameTok, Value: nameTok.Literal}}
	p.nextToken()
	p.nextToken()
	stmt.Value = p.parseExpression(lowest)
	if !p.expectPeek(token.Semicolon) {
		p.synchronize()
		return nil
	}
	return stmt
}

func (p *Parser) parseReturnStatement() ast.Statement {
	stmt := &ast.ReturnStatement{Token: p.curToken}

	if p.peekTokenIs(token.Semicolon) {
		p.nextToken()
		return stmt
	}

	p.nextToken()
	stmt.ReturnValue = p.parseExpression(lowest)
	if !p.expectPeek(token.Semicolon) {
		p.synchronize()
		return nil
	}
	return stmt
}

func (p *Parser) parseIfStatement() ast.Statement {
	stmt := &ast.IfStatement{Token: p.curToken}
	if !p.expectPeek(token.LParen) {
		p.synchronize()
		return nil
	}
	p.nextToken()
	stmt.Condition = p.parseExpression(lowest)
	if !p.expectPeek(token.RParen) {
		p.synchronize()
		return nil
	}
	if !p.expectPeek(token.LBrace) {
		p.synchronize()
		return nil
	}
	stmt.Consequence = p.parseBlockStatement().(*ast.BlockStatement)
	if p.peekTokenIs(token.Else) {
		p.nextToken()
		if !p.expectPeek(token.LBrace) {
			p.synchronize()
			return nil
		}
		stmt.Alternative = p.parseBlockStatement().(*ast.BlockStatement)
	}
	return stmt
}

func (p *Parser) parseWhileStatement() ast.Statement {
	stmt := &ast.WhileStatement{Token: p.curToken}
	if !p.expectPeek(token.LParen) {
		p.synchronize()
		return nil
	}
	p.nextToken()
	stmt.Condition = p.parseExpression(lowest)
	if !p.expectPeek(token.RParen) {
		p.synchronize()
		return nil
	}
	if !p.expectPeek(token.LBrace) {
		p.synchronize()
		return nil
	}
	stmt.Body = p.parseBlockStatement().(*ast.BlockStatement)
	return stmt
}

func (p *Parser) parseFunctionStatement() ast.Statement {
	stmt := &ast.FunctionStatement{Token: p.curToken}
	if !p.expectPeek(token.Ident) {
		p.synchronize()
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(token.LParen) {
		p.synchronize()
		return nil
	}
	stmt.Parameters = p.parseFunctionParameters()
	if stmt.Parameters == nil {
		p.synchronize()
		return nil
	}

	stmt.ReturnType = &ast.TypeName{
		Token: token.Token{Type: token.TypeVoid, Literal: "void"},
		Value: "void",
	}
	if p.peekTokenIs(token.Colon) || isTypeToken(p.peekToken.Type) {
		if p.peekTokenIs(token.Colon) {
			p.nextToken()
		}
		if !p.expectPeekTypeToken() {
			p.synchronize()
			return nil
		}
		stmt.ReturnType = &ast.TypeName{Token: p.curToken, Value: p.curToken.Literal}
	}

	if !p.expectPeek(token.LBrace) {
		p.synchronize()
		return nil
	}
	stmt.Body = p.parseBlockStatement().(*ast.BlockStatement)
	return stmt
}

func (p *Parser) parseFunctionParameters() []*ast.Parameter {
	params := []*ast.Parameter{}
	if p.peekTokenIs(token.RParen) {
		p.nextToken()
		return params
	}

	for {
		p.nextToken()
		if p.curToken.Type != token.Ident {
			p.errors = append(p.errors, p.errorf(p.curToken, "expected parameter name"))
			return nil
		}
		names := []*ast.Identifier{{Token: p.curToken, Value: p.curToken.Literal}}

		for p.peekTokenIs(token.Comma) {
			p.nextToken()
			if !p.expectPeek(token.Ident) {
				return nil
			}
			names = append(names, &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal})
			if p.peekTokenIs(token.Colon) || isTypeToken(p.peekToken.Type) {
				break
			}
		}

		if p.peekTokenIs(token.Colon) {
			p.nextToken()
		}
		if !p.expectPeekTypeToken() {
			return nil
		}
		typ := &ast.TypeName{Token: p.curToken, Value: p.curToken.Literal}
		for _, name := range names {
			params = append(params, &ast.Parameter{Name: name, Type: typ})
		}

		if p.peekTokenIs(token.Comma) {
			p.nextToken()
			continue
		}
		if !p.expectPeek(token.RParen) {
			return nil
		}
		break
	}

	return params
}

func (p *Parser) parseBlockStatement() ast.Statement {
	block := &ast.BlockStatement{Token: p.curToken}
	block.Statements = []ast.Statement{}

	p.nextToken()
	for p.curToken.Type != token.RBrace && p.curToken.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}
	return block
}

func (p *Parser) parseExpressionStatement() ast.Statement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(lowest)
	if !p.expectPeek(token.Semicolon) {
		p.synchronize()
		return nil
	}
	return stmt
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	leftExp := prefix()

	for !p.peekTokenIs(token.Semicolon) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}
	value, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.errors = append(p.errors, p.errorf(p.curToken, "could not parse %q as integer", p.curToken.Literal))
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.BooleanLiteral{Token: p.curToken, Value: p.curTokenIs(token.True)}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{Token: p.curToken, Operator: p.curToken.Literal}
	p.nextToken()
	expression.Right = p.parseExpression(prefix)
	return expression
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{Token: p.curToken, Operator: p.curToken.Literal, Left: left}
	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)
	return expression
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(lowest)
	if !p.expectPeek(token.RParen) {
		return nil
	}
	return exp
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(token.RParen)
	return exp
}

func (p *Parser) parseExpressionList(end token.Type) []ast.Expression {
	list := []ast.Expression{}
	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(lowest))

	for p.peekTokenIs(token.Comma) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(lowest))
	}

	if !p.expectPeek(end) {
		return nil
	}
	return list
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t token.Type) bool  { return p.curToken.Type == t }
func (p *Parser) peekTokenIs(t token.Type) bool { return p.peekToken.Type == t }

func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) expectPeekTypeToken() bool {
	switch p.peekToken.Type {
	case token.TypeInt, token.TypeBool, token.TypeString, token.TypeVoid:
		p.nextToken()
		return true
	default:
		p.errors = append(p.errors, p.errorf(p.peekToken, "expected type token, got %s", p.peekToken.Type))
		return false
	}
}

func isTypeToken(t token.Type) bool {
	switch t {
	case token.TypeInt, token.TypeBool, token.TypeString, token.TypeVoid:
		return true
	default:
		return false
	}
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return lowest
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return lowest
}

func (p *Parser) registerPrefix(tokenType token.Type, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.Type, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) peekError(t token.Type) {
	p.errors = append(p.errors, p.errorf(p.peekToken, "expected next token to be %s, got %s", t, p.peekToken.Type))
}

func (p *Parser) noPrefixParseFnError(t token.Type) {
	p.errors = append(p.errors, p.errorf(p.curToken, "no prefix parse function for %s", t))
}

func (p *Parser) errorf(tok token.Token, format string, args ...any) string {
	msg := fmt.Sprintf(format, args...)
	return fmt.Sprintf("line %d:%d: %s", tok.Pos.Line, tok.Pos.Column, msg)
}

func (p *Parser) synchronize() {
	for p.curToken.Type != token.EOF {
		if p.curToken.Type == token.Semicolon || p.curToken.Type == token.RBrace {
			return
		}
		p.nextToken()
	}
}
