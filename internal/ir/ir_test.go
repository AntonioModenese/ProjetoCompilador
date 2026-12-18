package ir

import (
	"testing"

	"github.com/AntonioModenese/ProjetoCompilador/internal/lexer"
	"github.com/AntonioModenese/ProjetoCompilador/internal/parser"
	"github.com/AntonioModenese/ProjetoCompilador/internal/semantic"
)

func TestGenerateIR(t *testing.T) {
	input := `int a = 10;
int b;
scan(b);
int c = a + b - 2;
print(c);`

	tokens, lexErrs := lexer.New(input).Tokenize()
	if len(lexErrs) != 0 {
		t.Fatalf("erro léxico inesperado: %v", lexErrs)
	}

	astProg, parseErrs := parser.New(tokens).ParseProgram()
	if len(parseErrs) != 0 {
		t.Fatalf("erro sintático inesperado: %v", parseErrs)
	}

	semErrs := semantic.New().Analyze(astProg)
	if len(semErrs) != 0 {
		t.Fatalf("erro semântico inesperado: %v", semErrs)
	}

	irProg := New().Generate(astProg)

	expected := `a = 10
b = 0
scan b
t1 = a + b
t2 = t1 - 2
c = t2
print c`

	if irProg.String() != expected {
		t.Errorf("IR diferente do esperado.\nesperava:\n%s\n\nobteve:\n%s", expected, irProg.String())
	}
}

func TestGenerateIRAssignAndPrintExpr(t *testing.T) {
	input := `int a = 5;
a = a - 1;
print(a + 2);`

	tokens, _ := lexer.New(input).Tokenize()
	astProg, _ := parser.New(tokens).ParseProgram()
	irProg := New().Generate(astProg)

	expected := `a = 5
t1 = a - 1
a = t1
t2 = a + 2
print t2`

	if irProg.String() != expected {
		t.Errorf("IR diferente do esperado.\nesperava:\n%s\n\nobteve:\n%s", expected, irProg.String())
	}
}
