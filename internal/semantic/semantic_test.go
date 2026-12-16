package semantic

import (
	"testing"

	"github.com/AntonioModenese/ProjetoCompilador/internal/lexer"
	"github.com/AntonioModenese/ProjetoCompilador/internal/parser"
)

func TestAnalyzeValidProgram(t *testing.T) {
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

	program, parseErrs := parser.New(tokens).ParseProgram()
	if len(parseErrs) != 0 {
		t.Fatalf("esperava 0 erros sintáticos, obteve %v", parseErrs)
	}

	analyzer := New()
	semErrs := analyzer.Analyze(program)
	if len(semErrs) != 0 {
		t.Fatalf("esperava 0 erros semânticos, obteve %v", semErrs)
	}

	for _, name := range []string{"a", "b", "c"} {
		sym, ok := analyzer.Symbols()[name]
		if !ok {
			t.Errorf("esperava variável %q na tabela de símbolos", name)
			continue
		}
		if sym.Type != TypeInt {
			t.Errorf("esperava tipo %s para %q, obteve %s", TypeInt, name, sym.Type)
		}
	}
}

func TestAnalyzeSemanticErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"print de variavel nao declarada", "print(x);"},
		{"scan de variavel nao declarada", "scan(x);"},
		{"atribuicao a variavel nao declarada", "x = 10;"},
		{"expressao com variavel nao declarada", "int a = x + 1;"},
		{"variavel declarada duas vezes", "int a = 1;\nint a = 2;"},
		{"variavel usada na propria declaracao", "int a = a;"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, lexErrs := lexer.New(tc.input).Tokenize()
			if len(lexErrs) != 0 {
				t.Fatalf("erro léxico inesperado: %v", lexErrs)
			}

			program, parseErrs := parser.New(tokens).ParseProgram()
			if len(parseErrs) != 0 {
				t.Fatalf("erro sintático inesperado: %v", parseErrs)
			}

			errs := New().Analyze(program)
			if len(errs) == 0 {
				t.Errorf("esperava erro semântico para %q, mas não houve erro", tc.input)
			}
		})
	}
}
