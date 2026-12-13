package parser

import (
	"testing"

	"github.com/AntonioModenese/ProjetoCompilador/internal/lexer"
)

func TestParseValidProgram(t *testing.T) {
	input := `int a = 10;
int b;
scan(b);
int c = a + b - 2;
b = c - 1;
print(c);`

	tokens, lexErrs := lexer.New(input).Tokenize()
	if len(lexErrs) != 0 {
		t.Fatalf("esperava 0 erros léxicos, obteve %v", lexErrs)
	}

	program, parseErrs := New(tokens).ParseProgram()
	if len(parseErrs) != 0 {
		t.Fatalf("esperava 0 erros sintáticos, obteve %v", parseErrs)
	}

	expected := `VarDecl(a = 10)
VarDecl(b)
Scan(b)
VarDecl(c = ((a + b) - 2))
Assign(b = (c - 1))
Print(c)`

	if program.String() != expected {
		t.Errorf("AST diferente do esperado.\nesperava:\n%s\n\nobteve:\n%s", expected, program.String())
	}
}

func TestParseSyntaxErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"falta ponto e virgula", "int a = 10"},
		{"falta fecha parentese no print", "print(a;"},
		{"scan sem identificador", "scan(10);"},
		{"expressao incompleta", "int a = 10 + ;"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, _ := lexer.New(tc.input).Tokenize()
			_, errs := New(tokens).ParseProgram()
			if len(errs) == 0 {
				t.Errorf("esperava erro sintático para %q, mas não houve erro", tc.input)
			}
		})
	}
}
