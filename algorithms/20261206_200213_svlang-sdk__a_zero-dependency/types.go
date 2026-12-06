package main

import "fmt"

// SignalKind represents the kind of a hardware signal.
type SignalKind int

const (
	Wire SignalKind = iota
	Reg
)

func (k SignalKind) String() string {
	switch k {
	case Wire:
		return "wire"
	case Reg:
		return "reg"
	default:
		return "unknown"
	}
}

// SignalInfo holds metadata for a signal declaration.
type SignalInfo struct {
	Name  string
	Kind  SignalKind
	Width int // bit‑width, must be >0
}

// Stmt is the interface for all statement nodes.
type Stmt interface {
	stmtNode()
	String() string
}

// Expr is the interface for all expression nodes.
type Expr interface {
	exprNode()
	String() string
}

// Module represents a simple hardware module with signals and statements.
type Module struct {
	Name       string
	Signals    map[string]*SignalInfo // key: signal name
	Statements []Stmt
}

// NewModule creates an empty module.
func NewModule(name string) *Module {
	return &Module{
		Name:    name,
		Signals: make(map[string]*SignalInfo),
	}
}

// AddSignal registers a new signal in the module.
// Returns an error if the name already exists or width is non‑positive.
func (m *Module) AddSignal(name string, kind SignalKind, width int) error {
	if _, exists := m.Signals[name]; exists {
		return fmt.Errorf("signal %q already declared in module %q", name, m.Name)
	}
	if width <= 0 {
		return fmt.Errorf("signal %q must have positive width", name)
	}
	m.Signals[name] = &SignalInfo{
		Name:  name,
		Kind:  kind,
		Width: width,
	}
	return nil
}

// AddAssign creates an assignment statement and appends it to the module.
// The left‑hand side must be a declared signal; validation is deferred to Validate().
func (m *Module) AddAssign(lhs string, rhs Expr) error {
	if lhs == "" {
		return fmt.Errorf("lhs identifier cannot be empty")
	}
	m.Statements = append(m.Statements, &AssignStmt{
		LHS: lhs,
		RHS: rhs,
	})
	return nil
}

// AssignStmt represents a simple continuous assignment: lhs = rhs.
type AssignStmt struct {
	LHS string
	RHS Expr
}

func (a *AssignStmt) stmtNode() {}

func (a *AssignStmt) String() string {
	return fmt.Sprintf("%s = %s;", a.LHS, a.RHS.String())
}

// Identifier represents a reference to a signal.
type Identifier struct {
	Name string
}

func (i *Identifier) exprNode() {}

func (i *Identifier) String() string {
	return i.Name
}

// Literal represents an integer constant.
type Literal struct {
	Value int64
}

func (l *Literal) exprNode() {}

func (l *Literal) String() string {
	return fmt.Sprintf("%d", l.Value)
}

// BinaryExpr represents a binary operation (e.g., +, -, &, |, ^).
type BinaryExpr struct {
	Op    string // supported: "+", "-", "&", "|", "^"
	Left  Expr
	Right Expr
}

func (b *BinaryExpr) exprNode() {}

func (b *BinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", b.Left.String(), b.Op, b.Right.String())
}
