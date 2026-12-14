// Package ast is the syntax tree for FTL v0.
package ast

// Pos is a 1-based source position.
type Pos struct {
	Line int
	Col  int
}

// File is one compilation unit.
type File struct {
	Imports []*ImportDecl
	Consts  []*ConstDecl
	Structs []*StructDecl
	Enums   []*EnumDecl
	Traits  []*TraitDecl
	Impls   []*ImplDecl
	Funcs   []*FuncDecl
}

type TraitDecl struct {
	P       Pos
	Name    string
	Methods []string
}

type ImplDecl struct {
	P     Pos
	Trait string
	Type  string
}

type ImportDecl struct {
	P    Pos
	Path string
}

type ConstDecl struct {
	P     Pos
	Name  string
	Type  TypeExpr
	Value Expr
}

type StructDecl struct {
	P      Pos
	Packed bool
	Align  int
	Name   string
	Fields []Field
}

type Field struct {
	P    Pos
	Name string
	Type TypeExpr
	Bits int // 0 means not a bitfield
}

type EnumDecl struct {
	P        Pos
	Name     string
	Variants []Variant
}

type Variant struct {
	P    Pos
	Name string
	Type TypeExpr // nil if the variant carries no payload
}

type FuncDecl struct {
	P          Pos
	Name       string
	TypeParams []string
	Bounds     []string // parallel to TypeParams; empty string means no trait bound
	Receiver   *Param   // method receiver; nil for free functions
	Params     []Param
	Result     TypeExpr // nil means void
	Body       *Block   // nil for extern
	Extern     bool
	HasEnergy  bool
	Energy     int64
	Swap       bool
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

// FuncTypeExpr is `fn(int) -> int`.
type FuncTypeExpr struct {
	P      Pos
	Params []TypeExpr
	Result TypeExpr
}

func (t *FuncTypeExpr) typ()    {}
func (t *FuncTypeExpr) At() Pos { return t.P }

// Stmt is an executable statement.
type Stmt interface {
	stmt()
	At() Pos
}

// RegionStmt is a lexical bump arena. Budget is nil for a growable region
// and an int expression for a hard byte cap.
type RegionStmt struct {
	P      Pos
	Budget Expr
	Body   *Block
}

func (s *RegionStmt) stmt()   {}
func (s *RegionStmt) At() Pos { return s.P }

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

type DeferStmt struct {
	P    Pos
	Body Stmt
}

func (s *DeferStmt) stmt()   {}
func (s *DeferStmt) At() Pos { return s.P }

type MatchStmt struct {
	P     Pos
	Scrut Expr
	Arms  []MatchArm
}

func (s *MatchStmt) stmt()   {}
func (s *MatchStmt) At() Pos { return s.P }

type MatchArm struct {
	Variant string // "_" is the wildcard
	Bind    string
	Body    *Block
}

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
	P        Pos
	Func     string
	TypeArgs []TypeExpr
	Args     []Expr
	Callee   Expr // set when calling a function value rather than a name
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

type FloatLit struct {
	P   Pos
	Val float64
}

func (e *FloatLit) expr()   {}
func (e *FloatLit) At() Pos { return e.P }

type CharLit struct {
	P   Pos
	Val byte
}

func (e *CharLit) expr()   {}
func (e *CharLit) At() Pos { return e.P }

// BitSlice is x[hi..lo] on an integer.
type BitSlice struct {
	P      Pos
	X      Expr
	Hi, Lo Expr
}

func (e *BitSlice) expr()   {}
func (e *BitSlice) At() Pos { return e.P }

type TupleLit struct {
	P     Pos
	Elems []Expr
}

func (e *TupleLit) expr()   {}
func (e *TupleLit) At() Pos { return e.P }

type Lambda struct {
	P      Pos
	Params []Param
	Result TypeExpr
	Body   *Block
}

func (e *Lambda) expr()   {}
func (e *Lambda) At() Pos { return e.P }

type MethodCall struct {
	P    Pos
	Recv Expr
	Name string
	Args []Expr
}

func (e *MethodCall) expr()   {}
func (e *MethodCall) At() Pos { return e.P }
