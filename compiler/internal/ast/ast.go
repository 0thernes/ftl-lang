// Package ast is the syntax tree for FTL v0.
package ast

// Pos is a 1-based source position.
type Pos struct {
	Line int
	Col  int
}

// File is one compilation unit.
type File struct {
	Structs []*StructDecl
	Funcs   []*FuncDecl
}

type StructDecl struct {
	P      Pos
	Name   string
	Fields []Field
}

type Field struct {
	P    Pos
	Name string
	Type TypeExpr
}

type FuncDecl struct {
	P      Pos
	Name   string
	Params []Param
	Result TypeExpr // nil means void
	Body   *Block
}

type Param struct {
	P    Pos
	Name string
	Type TypeExpr
}

// TypeExpr is a type written in source.
type TypeExpr interface {
	typ()
	At() Pos
}

type NamedType struct {
	P    Pos
	Name string
}

func (t *NamedType) typ()    {}
func (t *NamedType) At() Pos { return t.P }

type SliceType struct {
	P    Pos
	Elem TypeExpr
}

func (t *SliceType) typ()    {}
func (t *SliceType) At() Pos { return t.P }

// Stmt is an executable statement.
type Stmt interface {
	stmt()
	At() Pos
}

type Block struct {
	P     Pos
	Stmts []Stmt
}

func (s *Block) stmt()   {}
func (s *Block) At() Pos { return s.P }

type LetStmt struct {
	P     Pos
	Mut   bool
	Name  string
	Type  TypeExpr // optional
	Value Expr
}

func (s *LetStmt) stmt()   {}
func (s *LetStmt) At() Pos { return s.P }

type AssignStmt struct {
	P      Pos
	Target Expr
	Value  Expr
}

func (s *AssignStmt) stmt()   {}
func (s *AssignStmt) At() Pos { return s.P }

type IfStmt struct {
	P    Pos
	Cond Expr
	Then *Block
	Else Stmt // *Block, *IfStmt, or nil
}

func (s *IfStmt) stmt()   {}
func (s *IfStmt) At() Pos { return s.P }

type WhileStmt struct {
	P    Pos
	Cond Expr
	Body *Block
}

func (s *WhileStmt) stmt()   {}
func (s *WhileStmt) At() Pos { return s.P }

type ForStmt struct {
	P    Pos
	Name string
	Lo   Expr
	Hi   Expr
	Body *Block
}

func (s *ForStmt) stmt()   {}
func (s *ForStmt) At() Pos { return s.P }

type ReturnStmt struct {
	P     Pos
	Value Expr // nil if bare return
}

func (s *ReturnStmt) stmt()   {}
func (s *ReturnStmt) At() Pos { return s.P }

type ExprStmt struct {
	P Pos
	X Expr
}

func (s *ExprStmt) stmt()   {}
func (s *ExprStmt) At() Pos { return s.P }

// Expr is a value expression.
type Expr interface {
	expr()
	At() Pos
}

type Ident struct {
	P    Pos
	Name string
}

func (e *Ident) expr()   {}
func (e *Ident) At() Pos { return e.P }

type IntLit struct {
	P   Pos
	Val int64
}

func (e *IntLit) expr()   {}
func (e *IntLit) At() Pos { return e.P }

type StrLit struct {
	P   Pos
	Val string
}

func (e *StrLit) expr()   {}
func (e *StrLit) At() Pos { return e.P }

type BoolLit struct {
	P   Pos
	Val bool
}

func (e *BoolLit) expr()   {}
func (e *BoolLit) At() Pos { return e.P }

type Unary struct {
	P  Pos
	Op string
	X  Expr
}

func (e *Unary) expr()   {}
func (e *Unary) At() Pos { return e.P }

type Binary struct {
	P    Pos
	Op   string
	L, R Expr
}

func (e *Binary) expr()   {}
func (e *Binary) At() Pos { return e.P }

type Call struct {
	P    Pos
	Func string
	Args []Expr
}

func (e *Call) expr()   {}
func (e *Call) At() Pos { return e.P }

type Index struct {
	P    Pos
	X, I Expr
}

func (e *Index) expr()   {}
func (e *Index) At() Pos { return e.P }

type FieldExpr struct {
	P    Pos
	X    Expr
	Name string
}

func (e *FieldExpr) expr()   {}
func (e *FieldExpr) At() Pos { return e.P }

type Cast struct {
	P    Pos
	X    Expr
	Type TypeExpr
}

func (e *Cast) expr()   {}
func (e *Cast) At() Pos { return e.P }

type MakeExpr struct {
	P    Pos
	Elem TypeExpr
	Len  Expr
}

func (e *MakeExpr) expr()   {}
func (e *MakeExpr) At() Pos { return e.P }

type StructLit struct {
	P      Pos
	Name   string
	Fields []FieldInit
}

func (e *StructLit) expr()   {}
func (e *StructLit) At() Pos { return e.P }

type FieldInit struct {
	Name  string
	Value Expr
}
