package lexer

import "fmt"

type LexError struct {
	Message string
	Line    int
	Column  int
}

func (e LexError) Error() string {
	return fmt.Sprintf("erro léxico em %d:%d: %s", e.Line, e.Column, e.Message)
}

type Lexer struct {
	input   string
	pos     int
	readPos int
	ch      byte
	line    int
	col     int
}

func New(input string) *Lexer {
	l := &Lexer{
		input: input,
		line:  1,
		col:   0,
	}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPos]
	}
	l.pos = l.readPos
	l.readPos++
	l.col++
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' {
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
		l.readChar()
	}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	startLine := l.line
	startCol := l.col

	var tok Token
	switch l.ch {
	case '=':
		tok = Token{Type: ASSIGN, Literal: "=", Line: startLine, Column: startCol}
	case '+':
		tok = Token{Type: PLUS, Literal: "+", Line: startLine, Column: startCol}
	case '-':
		tok = Token{Type: MINUS, Literal: "-", Line: startLine, Column: startCol}
	case '(':
		tok = Token{Type: LPAREN, Literal: "(", Line: startLine, Column: startCol}
	case ')':
		tok = Token{Type: RPAREN, Literal: ")", Line: startLine, Column: startCol}
	case ';':
		tok = Token{Type: SEMICOLON, Literal: ";", Line: startLine, Column: startCol}
	case 0:
		return Token{Type: EOF, Literal: "", Line: startLine, Column: startCol}
	default:
		if isLetter(l.ch) {
			lit := l.readIdentifier()
			return Token{
				Type:    LookupIdent(lit),
				Literal: lit,
				Line:    startLine,
				Column:  startCol,
			}
		}
		if isDigit(l.ch) {
			lit := l.readNumber()
			return Token{
				Type:    INT_LIT,
				Literal: lit,
				Line:    startLine,
				Column:  startCol,
			}
		}
		tok = Token{Type: ILLEGAL, Literal: string(l.ch), Line: startLine, Column: startCol}
	}

	l.readChar()
	return tok
}

func (l *Lexer) Tokenize() ([]Token, []LexError) {
	var tokens []Token
	var errs []LexError

	for {
		tok := l.NextToken()
		if tok.Type == ILLEGAL {
			errs = append(errs, LexError{
				Message: fmt.Sprintf("caractere inválido %q", tok.Literal),
				Line:    tok.Line,
				Column:  tok.Column,
			})
		}
		tokens = append(tokens, tok)
		if tok.Type == EOF {
			break
		}
	}

	return tokens, errs
}

func (l *Lexer) readIdentifier() string {
	start := l.pos
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readNumber() string {
	start := l.pos
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start:l.pos]
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}
