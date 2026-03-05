package lexer

import "fmt"

type Scanner struct {
	source string
	tokens []Token
	start int
	current int
	line int
}

func NewScanner(source string) *Scanner {
	return &Scanner{
		source: source,
		line: 1,
	}
}

func (s *Scanner) ScanTokens() []Token {
	for !s.isAtEnd() {
		s.start = s.current
		s.scanToken()
	}

	s.tokens = append(s.tokens, Token{
		Type: EOF,
		Line: s.line,
	})

	return s.tokens
}

func (s *Scanner) scanToken() {
	c := s.advance()

	switch c {
	case '(':
		s.addToken(LEFT_PARAN)

	case ')':
		s.addToken(RIGHT_PAREN)

	case '+':
		s.addToken(PLUS)
		
	case '-':
		s.addToken(MINUS)

	case '*':
		s.addToken(STAR)

	case '/':
		s.addToken(SLASH)

	case '.':
		s.addToken(DOT)

	case '"':
		s.string()

	default:
		if isDigit(c) {
			s.number()
		} else if isAlpha(c) {
			s.identifier()
		} else {
			fmt.Print("Unexpected character at line", s.line)
		}
	}

}