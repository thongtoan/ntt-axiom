package lexer

type Token struct {
	Type TokenType
	Lexeme string // "123" (original text) -> Error message
	Literal any // 123 (int or float) -> Parser
	Line int
}