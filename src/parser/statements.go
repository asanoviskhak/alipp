package parser

import (
	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/token"
)

func (p *Parser) consumeOptionalSemicolon() {
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.currentToken.Type {
	case token.LET:
		if stmt := p.parseLetStatement(); stmt != nil {
			return stmt
		}
		return nil
	case token.RETURN:
		if stmt := p.parseReturnStatement(); stmt != nil {
			return stmt
		}
		return nil
	case token.BREAK:
		if stmt := p.parseBreakStatement(); stmt != nil {
			return stmt
		}
		return nil
	case token.CONTINUE:
		if stmt := p.parseContinueStatement(); stmt != nil {
			return stmt
		}
		return nil
	default:
		if stmt := p.parseExpressionStatement(); stmt != nil {
			return stmt
		}
		return nil
	}
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	statement := &ast.LetStatement{Token: p.currentToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	statement.Name = &ast.Identifier{Token: p.currentToken, Value: p.currentToken.Literal}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	if p.peekTokenIs(token.RBRACE) {
		p.addError(p.peekToken, "expected expression after '=', got } instead")
		return nil
	}

	p.nextToken()
	statement.Value = p.parseExpression(LOWEST)
	p.consumeOptionalSemicolon()

	return statement
}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	statement := &ast.ReturnStatement{Token: p.currentToken}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
		return statement
	}

	if p.peekTokenIs(token.EOF) || p.peekTokenIs(token.RBRACE) {
		return statement
	}

	p.nextToken()
	statement.ReturnValue = p.parseExpression(LOWEST)
	p.consumeOptionalSemicolon()

	return statement
}

func (p *Parser) parseBreakStatement() *ast.BreakStatement {
	statement := &ast.BreakStatement{Token: p.currentToken}
	p.consumeOptionalSemicolon()
	return statement
}

func (p *Parser) parseContinueStatement() *ast.ContinueStatement {
	statement := &ast.ContinueStatement{Token: p.currentToken}
	p.consumeOptionalSemicolon()
	return statement
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	statement := &ast.ExpressionStatement{Token: p.currentToken}
	statement.Expression = p.parseExpression(LOWEST)
	p.consumeOptionalSemicolon()
	return statement
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{
		Token:      p.currentToken,
		Statements: []ast.Statement{},
	}

	p.nextToken()

	for !p.currentTokenIs(token.RBRACE) && !p.currentTokenIs(token.EOF) {
		statement := p.parseStatement()
		if statement != nil {
			block.Statements = append(block.Statements, statement)
		}
		p.nextToken()
	}

	if p.currentTokenIs(token.EOF) {
		p.addError(p.currentToken, "expected next token to be %s, got %s instead",
			token.RBRACE, p.currentToken.Type)
		return nil
	}

	return block
}
