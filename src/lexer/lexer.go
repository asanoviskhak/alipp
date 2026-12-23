package lexer

import (
	"strings"
	"unicode"

	"github.com/asanoviskhak/alipp/src/token"
)

// Lexer tokenizes UTF-8 source input into Alipp tokens while tracking line and column positions.
type Lexer struct {
	input        []rune
	position     int
	readPosition int
	ch           rune
	line         int
	column       int
}

// New creates a new Lexer initialized to the first rune of input.
func New(input string) *Lexer {
	// Convert to runes to support UTF-8 characters (e.g. Kyrgyz Cyrillic identifiers).
	runes := []rune(input)
	l := &Lexer{
		input:  runes,
		line:   1,
		column: 1,
	}
	if len(runes) > 0 {
		l.ch = runes[0]
		l.readPosition = 1
	}
	return l
}

func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

func newToken(tokenType token.TokenType, ch rune) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}

// readChar advances the lexer by one rune and updates 1-based line and column tracking.
func (l *Lexer) readChar() {
	if l.position >= len(l.input) {
		l.ch = 0
		return
	}
	prev := l.ch
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++

	if prev == '\n' || (prev == '\r' && l.ch != '\n') {
		l.line++
		l.column = 1
	} else if prev != '\r' {
		l.column++
	}
}

// peekChar returns the next rune without advancing the lexer.
func (l *Lexer) peekChar() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

// makeTwoCharToken builds a two-character token if the next rune matches expected,
// otherwise falls back to a single-character token of oneType.
func (l *Lexer) makeTwoCharToken(expected rune, twoType, oneType token.TokenType) token.Token {
	if l.peekChar() == expected {
		ch := l.ch
		l.readChar()
		return token.Token{Type: twoType, Literal: string(ch) + string(l.ch)}
	}
	return newToken(oneType, l.ch)
}

func (l *Lexer) consumeWhitespace() {
	for unicode.IsSpace(l.ch) {
		l.readChar()
	}
}

// skipLineComment consumes a // comment up to (but not including) the line ending or EOF.
func (l *Lexer) skipLineComment() {
	l.readChar()
	l.readChar()
	for l.ch != '\n' && l.ch != '\r' && l.ch != 0 {
		l.readChar()
	}
}

// skipBlockComment consumes a /* ... */ comment through its closing delimiter or EOF.
func (l *Lexer) skipBlockComment() {
	l.readChar()
	l.readChar()
	for l.ch != 0 {
		if l.ch == '*' && l.peekChar() == '/' {
			l.readChar()
			l.readChar()
			return
		}
		l.readChar()
	}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for {
		l.consumeWhitespace()
		if l.ch == '/' && l.peekChar() == '/' {
			l.skipLineComment()
		} else if l.ch == '/' && l.peekChar() == '*' {
			l.skipBlockComment()
		} else {
			break
		}
	}
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return string(l.input[position:l.position])
}

// readNumber reads an integer or floating-point literal (digits optionally followed by '.' and digits).
func (l *Lexer) readNumber() (token.TokenType, string) {
	position := l.position
	tokType := token.TokenType(token.INT)
	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' && isDigit(l.peekChar()) {
		tokType = token.FLOAT
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}
	return tokType, string(l.input[position:l.position])
}

// readString reads a double-quoted string literal, decoding standard escape sequences.
// It returns ok=false if EOF is reached before the closing quote.
func (l *Lexer) readString() (string, bool) {
	var builder strings.Builder
	for {
		l.readChar()
		if l.ch == '"' {
			return builder.String(), true
		}
		if l.ch == 0 {
			return builder.String(), false
		}
		if l.ch == '\\' {
			l.readChar()
			switch l.ch {
			case '"':
				builder.WriteRune('"')
			case '\\':
				builder.WriteRune('\\')
			case 'n':
				builder.WriteRune('\n')
			case 't':
				builder.WriteRune('\t')
			case 'r':
				builder.WriteRune('\r')
			case 0:
				builder.WriteRune('\\')
				return builder.String(), false
			default:
				builder.WriteRune('\\')
				builder.WriteRune(l.ch)
			}
			continue
		}
		builder.WriteRune(l.ch)
	}
}

// NextToken scans and returns the next token from the input.
func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	l.skipWhitespaceAndComments()
	line := l.line
	column := l.column

	switch l.ch {
	case '=':
		tok = l.makeTwoCharToken('=', token.EQ, token.ASSIGN)
	case '+':
		tok = l.makeTwoCharToken('=', token.PLUS_ASSIGN, token.PLUS)
	case '-':
		tok = l.makeTwoCharToken('=', token.MINUS_ASSIGN, token.MINUS)
	case '!':
		tok = l.makeTwoCharToken('=', token.NOT_EQ, token.EXCLAMATION)
	case '/':
		tok = l.makeTwoCharToken('=', token.SLASH_ASSIGN, token.SLASH)
	case '*':
		tok = l.makeTwoCharToken('=', token.ASTERISK_ASSIGN, token.ASTERISK)
	case '%':
		tok = l.makeTwoCharToken('=', token.PERCENT_ASSIGN, token.PERCENT)
	case '<':
		tok = l.makeTwoCharToken('=', token.LT_EQ, token.LT)
	case '>':
		tok = l.makeTwoCharToken('=', token.GT_EQ, token.GT)
	case '&':
		tok = l.makeTwoCharToken('&', token.AND, token.ILLEGAL)
	case '|':
		tok = l.makeTwoCharToken('|', token.OR, token.ILLEGAL)
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case ':':
		tok = newToken(token.COLON, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case '[':
		tok = newToken(token.LBRACKET, l.ch)
	case ']':
		tok = newToken(token.RBRACKET, l.ch)
	case '"':
		literal, ok := l.readString()
		if ok {
			tok = token.Token{Type: token.STRING, Literal: literal}
		} else {
			tok = token.Token{Type: token.ILLEGAL, Literal: literal}
		}
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			tok.Line = line
			tok.Column = column
			return tok
		} else if isDigit(l.ch) {
			tok.Type, tok.Literal = l.readNumber()
			tok.Line = line
			tok.Column = column
			return tok
		} else {
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}

	tok.Line = line
	tok.Column = column
	// Before returning the token we advance our pointers into the
	// input so when we call NextToken() again the l.ch field is already updated.
	l.readChar()
	return tok
}
