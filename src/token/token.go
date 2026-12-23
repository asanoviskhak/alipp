package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

const (
	ILLEGAL = "ТУУРА_ЭМЕС"
	EOF     = "БҮТТҮ"
	IDENT   = "ИДЕНТИФИКАТОР"
	INT     = "БҮТҮН_САН"
	FLOAT   = "БӨЛЧӨК_САН"
	STRING  = "САП"

	// Operators
	ASSIGN          = "="
	PLUS            = "+"
	MINUS           = "-"
	EXCLAMATION     = "!"
	ASTERISK        = "*"
	SLASH           = "/"
	PERCENT         = "%"
	PLUS_ASSIGN     = "+="
	MINUS_ASSIGN    = "-="
	ASTERISK_ASSIGN = "*="
	SLASH_ASSIGN    = "/="
	PERCENT_ASSIGN  = "%="
	LT              = "<"
	GT              = ">"
	LT_EQ           = "<="
	GT_EQ           = ">="
	EQ              = "=="
	NOT_EQ          = "!="
	AND             = "&&"
	OR              = "||"

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	COLON     = ":"

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Keywords
	FUNCTION = "ФУНКЦИЯ"
	LET      = "САКТА"
	TRUE     = "ТУУРА"
	FALSE    = "КАТА"
	IF       = "ЭГЕР"
	ELSE     = "ЖЕ"
	RETURN   = "КАЙТАР"
	NULL     = "БОШ"
	WHILE    = "КАЙТАЛА"
	BREAK    = "ТОКТОТ"
	CONTINUE = "УЛАНТ"
	FOR      = "ҮЧҮН"

	// Excerpt From
	// Writing An Interpreter In Go
	// Thorsten Ball
	// This material may be protected by copyright.
)

var keywords = map[string]TokenType{
	"функция": FUNCTION,
	"функ":    FUNCTION,
	"сакта":   LET,
	"туура":   TRUE,
	"ката":    FALSE,
	"эгер":    IF,
	"же":      ELSE,
	"кайтар":  RETURN,
	"бош":     NULL,
	"кайтала": WHILE,
	"токтот":  BREAK,
	"улант":   CONTINUE,
	"үчүн":    FOR,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}

	return IDENT
}
