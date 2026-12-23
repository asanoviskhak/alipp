package parser

import (
	"fmt"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/token"
)

type (
	prefixParseFunction func() ast.Expression
	infixParseFunction  func(ast.Expression) ast.Expression
)

// Parser is a Pratt (top-down operator precedence) parser for Alipp source code.
type Parser struct {
	l *lexer.Lexer

	currentToken token.Token
	peekToken    token.Token

	errors []string

	prefixParseFunctions map[token.TokenType]prefixParseFunction
	infixParseFunctions  map[token.TokenType]infixParseFunction
}

// Here we use iota to give the following constants incrementing numbers as values.
// The blank identifier _ takes the zero value and the following constants get assigned ascending values.
// Which numbers we use doesn’t matter, but the order and the relation to each other do.
// What we want out of these constants is to later be able to answer: “does the *
// operator have a higher precedence than the == operator?
// Does a prefix operator have a higher precedence than a call expression?”
const (
	_ int = iota
	LOWEST
	ASSIGN      // = += -= *= /= %= (right-associative via precedence-1)
	OR          // ||
	AND         // &&
	EQUALS      // == !=
	LESSGREATER // < > <= >=
	SUM         // + -
	PRODUCT     // * / %
	PREFIX      // -X or !X
	CALL        // myFunction(X)
	INDEX       // array[index]
)

var precedences = map[token.TokenType]int{
	token.ASSIGN:          ASSIGN,
	token.PLUS_ASSIGN:     ASSIGN,
	token.MINUS_ASSIGN:    ASSIGN,
	token.ASTERISK_ASSIGN: ASSIGN,
	token.SLASH_ASSIGN:    ASSIGN,
	token.PERCENT_ASSIGN:  ASSIGN,
	token.OR:              OR,
	token.AND:             AND,
	token.EQ:              EQUALS,
	token.NOT_EQ:          EQUALS,
	token.LT:              LESSGREATER,
	token.GT:              LESSGREATER,
	token.LT_EQ:           LESSGREATER,
	token.GT_EQ:           LESSGREATER,
	token.PLUS:            SUM,
	token.MINUS:           SUM,
	token.SLASH:           PRODUCT,
	token.ASTERISK:        PRODUCT,
	token.PERCENT:         PRODUCT,
	token.LPAREN:          CALL,
	token.LBRACKET:        INDEX,
}

// NewParser creates a Parser backed by the given Lexer and registers all prefix and infix parse functions.
func NewParser(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:                    l,
		errors:               []string{},
		prefixParseFunctions: make(map[token.TokenType]prefixParseFunction),
		infixParseFunctions:  make(map[token.TokenType]infixParseFunction),
	}

	// Read two tokens so currentToken and peekToken are both set.
	p.nextToken()
	p.nextToken()

	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.EXCLAMATION, p.parsePrefixExpression)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)
	p.registerPrefix(token.TRUE, p.parseBoolean)
	p.registerPrefix(token.FALSE, p.parseBoolean)
	p.registerPrefix(token.NULL, p.parseNullLiteral)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(token.IF, p.parseIfExpression)
	p.registerPrefix(token.WHILE, p.parseWhileExpression)
	p.registerPrefix(token.FOR, p.parseForExpression)
	p.registerPrefix(token.FUNCTION, p.parseFunctionLiteral)
	p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
	p.registerPrefix(token.LBRACE, p.parseHashLiteral)

	p.registerInfix(token.ASSIGN, p.parseAssignExpression)
	for _, tokType := range []token.TokenType{
		token.PLUS_ASSIGN,
		token.MINUS_ASSIGN,
		token.ASTERISK_ASSIGN,
		token.SLASH_ASSIGN,
		token.PERCENT_ASSIGN,
	} {
		p.registerInfix(tokType, p.parseCompoundAssignExpression)
	}
	for _, tokType := range []token.TokenType{
		token.OR,
		token.AND,
		token.PLUS,
		token.MINUS,
		token.SLASH,
		token.ASTERISK,
		token.PERCENT,
		token.EQ,
		token.NOT_EQ,
		token.LT,
		token.GT,
		token.LT_EQ,
		token.GT_EQ,
	} {
		p.registerInfix(tokType, p.parseInfixExpression)
	}
	p.registerInfix(token.LPAREN, p.parseCallExpression)
	p.registerInfix(token.LBRACKET, p.parseIndexExpression)

	return p
}

// ParseProgram parses the entire token stream into an AST Program.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		Statements: []ast.Statement{},
	}

	for !p.currentTokenIs(token.EOF) {
		statement := p.parseStatement()
		if statement != nil {
			program.Statements = append(program.Statements, statement)
		}
		p.nextToken()
	}

	return program
}

// Errors returns all syntax errors accumulated during parsing.
func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) registerPrefix(tokenType token.TokenType, fn prefixParseFunction) {
	p.prefixParseFunctions[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.TokenType, fn infixParseFunction) {
	p.infixParseFunctions[tokenType] = fn
}

func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) currentTokenIs(tokenType token.TokenType) bool {
	return p.currentToken.Type == tokenType
}

func (p *Parser) peekTokenIs(tokenType token.TokenType) bool {
	return p.peekToken.Type == tokenType
}

func (p *Parser) expectPeek(tokenType token.TokenType) bool {
	if p.peekTokenIs(tokenType) {
		p.nextToken()
		return true
	}
	p.peekError(tokenType)
	return false
}

func (p *Parser) peekPrecedence() int {
	if prec, ok := precedences[p.peekToken.Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) currentPrecedence() int {
	if prec, ok := precedences[p.currentToken.Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) addError(tok token.Token, format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	if tok.Line > 0 {
		if tok.Column > 0 {
			msg = fmt.Sprintf("[%d:%d] %s", tok.Line, tok.Column, msg)
		} else {
			msg = fmt.Sprintf("[%d] %s", tok.Line, msg)
		}
	}
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekError(tokenType token.TokenType) {
	p.addError(p.peekToken, "expected next token to be %s, got %s instead",
		tokenType, p.peekToken.Type)
}

func (p *Parser) noPrefixParseFnError(tokenType token.TokenType) {
	p.addError(p.currentToken, "no prefix parse function for %s found", tokenType)
}
