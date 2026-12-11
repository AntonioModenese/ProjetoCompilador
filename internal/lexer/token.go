package lexer

import "fmt"

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	INT_TYPE TokenType = "INT_TYPE"
	PRINT    TokenType = "PRINT"
	SCAN     TokenType = "SCAN"

	IDENT   TokenType = "IDENT"
	INT_LIT TokenType = "INT_LIT"

	ASSIGN    TokenType = "ASSIGN"
	PLUS      TokenType = "PLUS"
	MINUS     TokenType = "MINUS"
	LPAREN    TokenType = "LPAREN"
	RPAREN    TokenType = "RPAREN"
	SEMICOLON TokenType = "SEMICOLON"
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Literal, t.Line, t.Column)
}

var keywords = map[string]TokenType{
	"int":   INT_TYPE,
	"print": PRINT,
	"scan":  SCAN,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}