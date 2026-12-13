package parser

import (
	"fmt"
	"strconv"

	"github.com/AntonioModenese/ProjetoCompilador/internal/ast"
	"github.com/AntonioModenese/ProjetoCompilador/internal/lexer"
)

type ParseError struct {
	Message string
	Line    int
	Column  int
}

func (e ParseError) Error() string {
	return fmt.Sprintf("erro sintático em %d:%d: %s", e.Line, e.Column, e.Message)
}

type Parser struct {
	tokens []lexer.Token
	pos    int
	errors []ParseError
}

func New(tokens []lexer.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *Parser) curToken() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() lexer.Token {
	tok := p.curToken()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) addError(tok lexer.Token, msg string) {
	p.errors = append(p.errors, ParseError{
		Message: msg,
		Line:    tok.Line,
		Column:  tok.Column,
	})
}

func (p *Parser) expect(typ lexer.TokenType) (lexer.Token, bool) {
	tok := p.curToken()
	if tok.Type != typ {
		p.addError(tok, fmt.Sprintf("esperava %s, encontrou %s (%q)", typ, tok.Type, tok.Literal))
		return tok, false
	}
	p.advance()
	return tok, true
}

func (p *Parser) synchronize() {
	for p.curToken().Type != lexer.EOF {
		if p.curToken().Type == lexer.SEMICOLON {
			p.advance()
			return
		}
		p.advance()
	}
}

func (p *Parser) ParseProgram() (*ast.Program, []ParseError) {
	program := &ast.Program{}

	for p.curToken().Type != lexer.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		} else {
			p.synchronize()
		}
	}

	return program, p.errors
}

func (p *Parser) parseStatement() ast.Stmt {
	switch p.curToken().Type {
	case lexer.INT_TYPE:
		return p.parseVarDecl()
	case lexer.IDENT:
		return p.parseAssign()
	case lexer.PRINT:
		return p.parsePrintStmt()
	case lexer.SCAN:
		return p.parseScanStmt()
	default:
		tok := p.curToken()
		p.addError(tok, fmt.Sprintf("comando inesperado %q", tok.Literal))
		return nil
	}
}

func (p *Parser) parseVarDecl() ast.Stmt {
	startTok := p.advance()

	nameTok, ok := p.expect(lexer.IDENT)
	if !ok {
		return nil
	}

	var value ast.Expr
	if p.curToken().Type == lexer.ASSIGN {
		p.advance()
		value = p.parseExpr()
		if value == nil {
			return nil
		}
	}

	if _, ok := p.expect(lexer.SEMICOLON); !ok {
		return nil
	}

	return &ast.VarDecl{
		Name:   nameTok.Literal,
		Value:  value,
		Line:   startTok.Line,
		Column: startTok.Column,
	}
}

func (p *Parser) parseAssign() ast.Stmt {
	nameTok := p.advance()

	if _, ok := p.expect(lexer.ASSIGN); !ok {
		return nil
	}

	value := p.parseExpr()
	if value == nil {
		return nil
	}

	if _, ok := p.expect(lexer.SEMICOLON); !ok {
		return nil
	}

	return &ast.Assign{
		Name:   nameTok.Literal,
		Value:  value,
		Line:   nameTok.Line,
		Column: nameTok.Column,
	}
}

func (p *Parser) parsePrintStmt() ast.Stmt {
	startTok := p.advance()

	if _, ok := p.expect(lexer.LPAREN); !ok {
		return nil
	}

	value := p.parseExpr()
	if value == nil {
		return nil
	}

	if _, ok := p.expect(lexer.RPAREN); !ok {
		return nil
	}

	if _, ok := p.expect(lexer.SEMICOLON); !ok {
		return nil
	}

	return &ast.PrintStmt{
		Value:  value,
		Line:   startTok.Line,
		Column: startTok.Column,
	}
}

func (p *Parser) parseScanStmt() ast.Stmt {
	startTok := p.advance()

	if _, ok := p.expect(lexer.LPAREN); !ok {
		return nil
	}

	targetTok, ok := p.expect(lexer.IDENT)
	if !ok {
		return nil
	}

	if _, ok := p.expect(lexer.RPAREN); !ok {
		return nil
	}

	if _, ok := p.expect(lexer.SEMICOLON); !ok {
		return nil
	}

	return &ast.ScanStmt{
		Target: targetTok.Literal,
		Line:   startTok.Line,
		Column: startTok.Column,
	}
}

func (p *Parser) parseExpr() ast.Expr {
	left := p.parsePrimary()
	if left == nil {
		return nil
	}

	for p.curToken().Type == lexer.PLUS || p.curToken().Type == lexer.MINUS {
		opTok := p.advance()
		right := p.parsePrimary()
		if right == nil {
			return nil
		}
		left = &ast.BinaryExpr{
			Left:   left,
			Op:     opTok.Literal,
			Right:  right,
			Line:   opTok.Line,
			Column: opTok.Column,
		}
	}

	return left
}

func (p *Parser) parsePrimary() ast.Expr {
	tok := p.curToken()

	switch tok.Type {
	case lexer.INT_LIT:
		p.advance()
		val, err := strconv.Atoi(tok.Literal)
		if err != nil {
			p.addError(tok, fmt.Sprintf("inteiro inválido %q", tok.Literal))
			return nil
		}
		return &ast.IntLiteral{
			Value:  val,
			Line:   tok.Line,
			Column: tok.Column,
		}
	case lexer.IDENT:
		p.advance()
		return &ast.VarRef{
			Name:   tok.Literal,
			Line:   tok.Line,
			Column: tok.Column,
		}
	case lexer.LPAREN:
		p.advance()
		expr := p.parseExpr()
		if expr == nil {
			return nil
		}
		if _, ok := p.expect(lexer.RPAREN); !ok {
			return nil
		}
		return expr
	default:
		p.addError(tok, fmt.Sprintf("esperava expressão, encontrou %s (%q)", tok.Type, tok.Literal))
		return nil
	}
}
