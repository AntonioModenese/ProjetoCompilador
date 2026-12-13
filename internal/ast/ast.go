package ast

import (
	"fmt"
	"strings"
)

type Node interface {
	String() string
}

type Stmt interface {
	Node
	stmtNode()
}

type Expr interface {
	Node
	exprNode()
}

type Program struct {
	Statements []Stmt
}

func (p *Program) String() string {
	var parts []string
	for _, s := range p.Statements {
		parts = append(parts, s.String())
	}
	return strings.Join(parts, "\n")
}

type VarDecl struct {
	Name   string
	Value  Expr
	Line   int
	Column int
}

func (v *VarDecl) stmtNode() {}

func (v *VarDecl) String() string {
	if v.Value == nil {
		return fmt.Sprintf("VarDecl(%s)", v.Name)
	}
	return fmt.Sprintf("VarDecl(%s = %s)", v.Name, v.Value.String())
}

type Assign struct {
	Name   string
	Value  Expr
	Line   int
	Column int
}

func (a *Assign) stmtNode() {}

func (a *Assign) String() string {
	return fmt.Sprintf("Assign(%s = %s)", a.Name, a.Value.String())
}

type PrintStmt struct {
	Value  Expr
	Line   int
	Column int
}

func (p *PrintStmt) stmtNode() {}

func (p *PrintStmt) String() string {
	return fmt.Sprintf("Print(%s)", p.Value.String())
}

type ScanStmt struct {
	Target string
	Line   int
	Column int
}

func (s *ScanStmt) stmtNode() {}

func (s *ScanStmt) String() string {
	return fmt.Sprintf("Scan(%s)", s.Target)
}

type BinaryExpr struct {
	Left   Expr
	Op     string
	Right  Expr
	Line   int
	Column int
}

func (b *BinaryExpr) exprNode() {}

func (b *BinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", b.Left.String(), b.Op, b.Right.String())
}

type IntLiteral struct {
	Value  int
	Line   int
	Column int
}

func (i *IntLiteral) exprNode() {}

func (i *IntLiteral) String() string {
	return fmt.Sprintf("%d", i.Value)
}

type VarRef struct {
	Name   string
	Line   int
	Column int
}

func (v *VarRef) exprNode() {}

func (v *VarRef) String() string {
	return v.Name
}
