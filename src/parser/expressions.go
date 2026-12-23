package parser

import (
	"strconv"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/token"
)

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFunctions[p.currentToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.currentToken.Type)
		return nil
	}

	leftExpression := prefix()
	if leftExpression == nil {
		return nil
	}

	for !p.peekTokenIs(token.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFunctions[p.peekToken.Type]
		if infix == nil {
			return leftExpression
		}

		p.nextToken()

		leftExpression = infix(leftExpression)
		if leftExpression == nil {
			return nil
		}
	}

	return leftExpression
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.currentToken, Value: p.currentToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	literal := &ast.IntegerLiteral{Token: p.currentToken}
	value, err := strconv.ParseInt(p.currentToken.Literal, 0, 64)
	if err != nil {
		p.addError(p.currentToken, "wasn't able to parse %q as integer", p.currentToken.Literal)
		return nil
	}

	literal.Value = value
	return literal
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	literal := &ast.FloatLiteral{Token: p.currentToken}
	value, err := strconv.ParseFloat(p.currentToken.Literal, 64)
	if err != nil {
		p.addError(p.currentToken, "wasn't able to parse %q as float", p.currentToken.Literal)
		return nil
	}

	literal.Value = value
	return literal
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.currentToken, Value: p.currentTokenIs(token.TRUE)}
}

func (p *Parser) parseNullLiteral() ast.Expression {
	return &ast.NullLiteral{Token: p.currentToken}
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.currentToken, Value: p.currentToken.Literal}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.currentToken,
		Operator: p.currentToken.Literal,
	}

	p.nextToken()
	expression.Right = p.parseExpression(PREFIX)

	return expression
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.currentToken,
		Operator: p.currentToken.Literal,
		Left:     left,
	}

	precedence := p.currentPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)

	return expression
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	expression := p.parseExpression(LOWEST)
	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return expression
}

func (p *Parser) parseIfExpression() ast.Expression {
	expression := &ast.IfExpression{Token: p.currentToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()
	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Consequence = p.parseBlockStatement()
	if expression.Consequence == nil {
		return nil
	}

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()
		elseTok := p.currentToken

		if p.peekTokenIs(token.IF) {
			p.nextToken()
			elseIfTok := p.currentToken
			nestedIf := p.parseIfExpression()
			if nestedIf == nil {
				return nil
			}
			expression.Alternative = &ast.BlockStatement{
				Token: elseTok,
				Statements: []ast.Statement{
					&ast.ExpressionStatement{
						Token:      elseIfTok,
						Expression: nestedIf,
					},
				},
			}
			return expression
		}

		if !p.expectPeek(token.LBRACE) {
			return nil
		}

		expression.Alternative = p.parseBlockStatement()
		if expression.Alternative == nil {
			return nil
		}
	}

	return expression
}

func (p *Parser) parseWhileExpression() ast.Expression {
	expression := &ast.WhileExpression{Token: p.currentToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()
	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Body = p.parseBlockStatement()
	if expression.Body == nil {
		return nil
	}

	return expression
}

func (p *Parser) parseForExpression() ast.Expression {
	expression := &ast.ForExpression{Token: p.currentToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()
	init, ok := p.parseForInit()
	if !ok {
		return nil
	}
	expression.Init = init

	p.nextToken()
	cond, ok := p.parseForCondition()
	if !ok {
		return nil
	}
	expression.Condition = cond

	p.nextToken()
	post, ok := p.parseForPost()
	if !ok {
		return nil
	}
	expression.Post = post

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Body = p.parseBlockStatement()
	if expression.Body == nil {
		return nil
	}

	return expression
}

func (p *Parser) parseForInit() (ast.Statement, bool) {
	if p.currentTokenIs(token.SEMICOLON) {
		return nil, true
	}

	if p.currentTokenIs(token.LET) {
		initStmt := p.parseLetStatement()
		if initStmt == nil || initStmt.Value == nil {
			return nil, false
		}
		if !p.currentTokenIs(token.SEMICOLON) {
			p.peekError(token.SEMICOLON)
			return nil, false
		}
		return initStmt, true
	}

	initStmt := p.parseExpressionStatement()
	if initStmt == nil || initStmt.Expression == nil {
		return nil, false
	}
	if !p.currentTokenIs(token.SEMICOLON) {
		p.peekError(token.SEMICOLON)
		return nil, false
	}
	return initStmt, true
}

func (p *Parser) parseForCondition() (ast.Expression, bool) {
	if p.currentTokenIs(token.SEMICOLON) {
		return nil, true
	}

	cond := p.parseExpression(LOWEST)
	if cond == nil {
		return nil, false
	}
	if !p.expectPeek(token.SEMICOLON) {
		return nil, false
	}
	return cond, true
}

func (p *Parser) parseForPost() (ast.Statement, bool) {
	if p.currentTokenIs(token.RPAREN) {
		return nil, true
	}

	postTok := p.currentToken
	postExpr := p.parseExpression(LOWEST)
	if postExpr == nil {
		return nil, false
	}
	if !p.expectPeek(token.RPAREN) {
		return nil, false
	}
	return &ast.ExpressionStatement{
		Token:      postTok,
		Expression: postExpr,
	}, true
}

func (p *Parser) parseFunctionLiteral() ast.Expression {
	literal := &ast.FunctionLiteral{Token: p.currentToken}

	if p.peekTokenIs(token.IDENT) {
		p.nextToken()
		literal.Name = p.currentToken.Literal
	}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	parameters := p.parseFunctionParameters()
	if parameters == nil {
		return nil
	}
	literal.Parameters = parameters

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	literal.Body = p.parseBlockStatement()
	if literal.Body == nil {
		return nil
	}

	return literal
}

func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	identifiers := []*ast.Identifier{}

	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return identifiers
	}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	identifiers = append(identifiers, &ast.Identifier{Token: p.currentToken, Value: p.currentToken.Literal})

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		identifiers = append(identifiers, &ast.Identifier{Token: p.currentToken, Value: p.currentToken.Literal})
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return identifiers
}

func (p *Parser) parseExpressionList(end token.TokenType) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	tok := p.currentToken
	arguments := p.parseExpressionList(token.RPAREN)
	if arguments == nil {
		return nil
	}
	return &ast.CallExpression{Token: tok, Function: function, Arguments: arguments}
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	tok := p.currentToken
	elements := p.parseExpressionList(token.RBRACKET)
	if elements == nil {
		return nil
	}
	return &ast.ArrayLiteral{Token: tok, Elements: elements}
}

func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	tok := p.currentToken
	expression := &ast.IndexExpression{Token: tok, Left: left}

	p.nextToken()
	expression.Index = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return expression
}

func (p *Parser) parseHashLiteral() ast.Expression {
	tok := p.currentToken
	hash := &ast.HashLiteral{Token: tok, Pairs: []ast.HashPair{}}

	for !p.peekTokenIs(token.RBRACE) {
		if p.peekTokenIs(token.EOF) {
			p.peekError(token.RBRACE)
			return nil
		}

		p.nextToken()
		key := p.parseExpression(LOWEST)

		if !p.expectPeek(token.COLON) {
			return nil
		}

		p.nextToken()
		value := p.parseExpression(LOWEST)

		hash.Pairs = append(hash.Pairs, ast.HashPair{Key: key, Value: value})

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return hash
}

func isValidAssignTarget(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.Identifier, *ast.IndexExpression:
		return true
	default:
		return false
	}
}

func (p *Parser) parseAssignmentRHS(left ast.Expression) (token.Token, ast.Expression, bool) {
	if !isValidAssignTarget(left) {
		p.addError(p.currentToken, "invalid assignment target: %T", left)
		return token.Token{}, nil, false
	}

	tok := p.currentToken
	precedence := p.currentPrecedence()
	p.nextToken()
	val := p.parseExpression(precedence - 1)
	return tok, val, true
}

func (p *Parser) parseAssignExpression(left ast.Expression) ast.Expression {
	tok, val, ok := p.parseAssignmentRHS(left)
	if !ok {
		return nil
	}
	return &ast.AssignExpression{
		Token:  tok,
		Target: left,
		Value:  val,
	}
}

func (p *Parser) parseCompoundAssignExpression(left ast.Expression) ast.Expression {
	tok, val, ok := p.parseAssignmentRHS(left)
	if !ok {
		return nil
	}
	return &ast.CompoundAssignExpression{
		Token:    tok,
		Target:   left,
		Operator: tok.Literal,
		Value:    val,
	}
}
