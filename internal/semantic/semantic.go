package semantic

import (
	"fmt"

	"github.com/AntonioModenese/ProjetoCompilador/internal/ast"
)

type Type string

const (
	TypeInt     Type = "int"
	TypeUnknown Type = "unknown"
)

type Symbol struct {
	Name   string
	Type   Type
	Line   int
	Column int
}

type SemanticError struct {
	Message string
	Line    int
	Column  int
}

func (e SemanticError) Error() string {
	return fmt.Sprintf("erro semântico em %d:%d: %s", e.Line, e.Column, e.Message)
}

type Analyzer struct {
	symbols map[string]Symbol
	errors  []SemanticError
}

func New() *Analyzer {
	return &Analyzer{
		symbols: make(map[string]Symbol),
	}
}

func (a *Analyzer) Symbols() map[string]Symbol {
	return a.symbols
}

func (a *Analyzer) addError(line, col int, msg string) {
	a.errors = append(a.errors, SemanticError{
		Message: msg,
		Line:    line,
		Column:  col,
	})
}

func (a *Analyzer) Analyze(program *ast.Program) []SemanticError {
	for _, stmt := range program.Statements {
		a.checkStmt(stmt)
	}
	return a.errors
}

func (a *Analyzer) checkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		var valueType Type = TypeInt
		if s.Value != nil {
			valueType = a.checkExpr(s.Value)
		}
		if existing, exists := a.symbols[s.Name]; exists {
			a.addError(s.Line, s.Column, fmt.Sprintf("variável %q já foi declarada em %d:%d", s.Name, existing.Line, existing.Column))
			return
		}
		if valueType != TypeUnknown && valueType != TypeInt {
			a.addError(s.Line, s.Column, fmt.Sprintf("não é possível atribuir %s à variável %q do tipo %s", valueType, s.Name, TypeInt))
		}
		a.symbols[s.Name] = Symbol{
			Name:   s.Name,
			Type:   TypeInt,
			Line:   s.Line,
			Column: s.Column,
		}

	case *ast.Assign:
		sym, exists := a.symbols[s.Name]
		if !exists {
			a.addError(s.Line, s.Column, fmt.Sprintf("variável %q não foi declarada", s.Name))
			a.checkExpr(s.Value)
			return
		}
		valueType := a.checkExpr(s.Value)
		if valueType != TypeUnknown && valueType != sym.Type {
			a.addError(s.Line, s.Column, fmt.Sprintf("não é possível atribuir %s à variável %q do tipo %s", valueType, s.Name, sym.Type))
		}

	case *ast.PrintStmt:
		a.checkExpr(s.Value)

	case *ast.ScanStmt:
		if _, exists := a.symbols[s.Target]; !exists {
			a.addError(s.Line, s.Column, fmt.Sprintf("variável %q não foi declarada", s.Target))
		}
	}
}

func (a *Analyzer) checkExpr(expr ast.Expr) Type {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		return TypeInt

	case *ast.VarRef:
		sym, exists := a.symbols[e.Name]
		if !exists {
			a.addError(e.Line, e.Column, fmt.Sprintf("variável %q não foi declarada", e.Name))
			return TypeUnknown
		}
		return sym.Type

	case *ast.BinaryExpr:
		leftType := a.checkExpr(e.Left)
		rightType := a.checkExpr(e.Right)
		if leftType == TypeUnknown || rightType == TypeUnknown {
			return TypeUnknown
		}
		if leftType != TypeInt || rightType != TypeInt {
			a.addError(e.Line, e.Column, fmt.Sprintf("operador %q exige operandos do tipo %s, encontrou %s e %s", e.Op, TypeInt, leftType, rightType))
			return TypeUnknown
		}
		return TypeInt

	default:
		return TypeUnknown
	}
}
