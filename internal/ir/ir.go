package ir

import (
	"fmt"
	"strings"

	"github.com/AntonioModenese/ProjetoCompilador/internal/ast"
)

type Op string

const (
	OpAssign Op = "ASSIGN"
	OpAdd    Op = "ADD"
	OpSub    Op = "SUB"
	OpPrint  Op = "PRINT"
	OpScan   Op = "SCAN"
)

type OperandKind string

const (
	OpConst OperandKind = "CONST"
	OpVar   OperandKind = "VAR"
)

type Operand struct {
	Kind  OperandKind
	Value int
	Name  string
}

func Const(v int) Operand {
	return Operand{Kind: OpConst, Value: v}
}

func Var(name string) Operand {
	return Operand{Kind: OpVar, Name: name}
}

func (o Operand) String() string {
	if o.Kind == OpConst {
		return fmt.Sprintf("%d", o.Value)
	}
	return o.Name
}

type Instruction struct {
	Op     Op
	Result string
	Left   Operand
	Right  Operand
}

func (i Instruction) String() string {
	switch i.Op {
	case OpAssign:
		return fmt.Sprintf("%s = %s", i.Result, i.Left.String())
	case OpAdd:
		return fmt.Sprintf("%s = %s + %s", i.Result, i.Left.String(), i.Right.String())
	case OpSub:
		return fmt.Sprintf("%s = %s - %s", i.Result, i.Left.String(), i.Right.String())
	case OpPrint:
		return fmt.Sprintf("print %s", i.Left.String())
	case OpScan:
		return fmt.Sprintf("scan %s", i.Result)
	default:
		return string(i.Op)
	}
}

type Program struct {
	Instructions []Instruction
}

func (p *Program) String() string {
	var lines []string
	for _, inst := range p.Instructions {
		lines = append(lines, inst.String())
	}
	return strings.Join(lines, "\n")
}

type Generator struct {
	instructions []Instruction
	tempCount    int
}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) newTemp() string {
	g.tempCount++
	return fmt.Sprintf("t%d", g.tempCount)
}

func (g *Generator) emit(inst Instruction) {
	g.instructions = append(g.instructions, inst)
}

func (g *Generator) Generate(program *ast.Program) *Program {
	for _, stmt := range program.Statements {
		g.genStmt(stmt)
	}
	return &Program{Instructions: g.instructions}
}

func (g *Generator) genStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		if s.Value == nil {
			g.emit(Instruction{
				Op:     OpAssign,
				Result: s.Name,
				Left:   Const(0),
			})
			return
		}
		val := g.genExpr(s.Value)
		g.emit(Instruction{
			Op:     OpAssign,
			Result: s.Name,
			Left:   val,
		})

	case *ast.Assign:
		val := g.genExpr(s.Value)
		g.emit(Instruction{
			Op:     OpAssign,
			Result: s.Name,
			Left:   val,
		})

	case *ast.PrintStmt:
		val := g.genExpr(s.Value)
		g.emit(Instruction{
			Op:   OpPrint,
			Left: val,
		})

	case *ast.ScanStmt:
		g.emit(Instruction{
			Op:     OpScan,
			Result: s.Target,
		})
	}
}

func (g *Generator) genExpr(expr ast.Expr) Operand {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		return Const(e.Value)

	case *ast.VarRef:
		return Var(e.Name)

	case *ast.BinaryExpr:
		left := g.genExpr(e.Left)
		right := g.genExpr(e.Right)
		temp := g.newTemp()

		op := OpAdd
		if e.Op == "-" {
			op = OpSub
		}

		g.emit(Instruction{
			Op:     op,
			Result: temp,
			Left:   left,
			Right:  right,
		})
		return Var(temp)

	default:
		return Const(0)
	}
}
