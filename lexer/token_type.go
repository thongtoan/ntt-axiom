package lexer

type TokenType int

const (
	// Single-character tokens
	LEFT_PARAN TokenType = iota
	RIGHT_PAREN
	PLUS
	MINUS
	STAR
	SLASH
	DOT
	SEMICOLON

	// One or two character tokens
	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	// Literals
	IDENTIFIER
	STRING
	NUMBER

	// Keywords
	LET
	IF
	ELSE
	RETURN

	EOF
)

var keywords = map[string]TokenType {
	"let": LET,
	"if": IF,
	"else": ELSE,
	"return": RETURN,
}