package lexer

import "testing"

func TestTokenizeValidProgram(t *testing.T) {
	input := `int a = 10;
int b;
scan(b);
int c = a + b - 2;
print(c);`

	expected := []struct {
		typ     TokenType
		literal string
		line    int
	}{
		{INT_TYPE, "int", 1},
		{IDENT, "a", 1},
		{ASSIGN, "=", 1},
		{INT_LIT, "10", 1},
		{SEMICOLON, ";", 1},

		{INT_TYPE, "int", 2},
		{IDENT, "b", 2},
		{SEMICOLON, ";", 2},

		{SCAN, "scan", 3},
		{LPAREN, "(", 3},
		{IDENT, "b", 3},
		{RPAREN, ")", 3},
		{SEMICOLON, ";", 3},

		{INT_TYPE, "int", 4},
		{IDENT, "c", 4},
		{ASSIGN, "=", 4},
		{IDENT, "a", 4},
		{PLUS, "+", 4},
		{IDENT, "b", 4},
		{MINUS, "-", 4},
		{INT_LIT, "2", 4},
		{SEMICOLON, ";", 4},

		{PRINT, "print", 5},
		{LPAREN, "(", 5},
		{IDENT, "c", 5},
		{RPAREN, ")", 5},
		{SEMICOLON, ";", 5},

		{EOF, "", 5},
	}

	l := New(input)
	tokens, errs := l.Tokenize()

	if len(errs) != 0 {
		t.Fatalf("esperava 0 erros léxicos, obteve %d: %v", len(errs), errs)
	}

	if len(tokens) != len(expected) {
		t.Fatalf("esperava %d tokens, obteve %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		got := tokens[i]
		if got.Type != exp.typ || got.Literal != exp.literal || got.Line != exp.line {
			t.Errorf("token[%d]: esperava (%s, %q, linha %d), obteve (%s, %q, linha %d)",
				i, exp.typ, exp.literal, exp.line, got.Type, got.Literal, got.Line)
		}
	}
}

func TestTokenizeInvalidCharacter(t *testing.T) {
	input := "int a = 10 @ 5;"

	l := New(input)
	_, errs := l.Tokenize()

	if len(errs) != 1 {
		t.Fatalf("esperava 1 erro léxico, obteve %d", len(errs))
	}

	if errs[0].Line != 1 || errs[0].Column != 12 {
		t.Errorf("esperava erro em 1:12, obteve %d:%d", errs[0].Line, errs[0].Column)
	}
}
