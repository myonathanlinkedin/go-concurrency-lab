package main

import (
	"fmt"
)

// Validate performs a full consistency check on the module.
// It verifies:
//   * No duplicate signal names (already enforced by AddSignal).
//   * All identifiers used in expressions are declared.
//   * Width compatibility for each assignment (RHS width ≤ LHS width).
func (m *Module) Validate() error {
	// Ensure at least one statement exists.
	if len(m.Statements) == 0 {
		return fmt.Errorf("module %q contains no statements", m.Name)
	}
	for _, stmt := range m.Statements {
		switch s := stmt.(type) {
		case *AssignStmt:
			if err := m.validateAssign(s); err != nil {
				return fmt.Errorf("module %q: %w", m.Name, err)
			}
		default:
			return fmt.Errorf("module %q: unknown statement type %T", m.Name, stmt)
		}
	}
	return nil
}

// validateAssign checks a single assignment statement.
func (m *Module) validateAssign(a *AssignStmt) error {
	// LHS must be a declared signal.
	lhsInfo, ok := m.Signals[a.LHS]
	if !ok {
		return fmt.Errorf("lhs signal %q not declared", a.LHS)
	}
	// Compute RHS width.
	rhsWidth, err := m.exprWidth(a.RHS)
	if err != nil {
		return fmt.Errorf("rhs expression error: %w", err)
	}
	if rhsWidth > lhsInfo.Width {
		return fmt.Errorf("width mismatch: lhs %q width %d < rhs width %d", a.LHS, lhsInfo.Width, rhsWidth)
	}
	return nil
}

// exprWidth computes the bit‑width of an expression.
// For literals, the minimal width to represent the absolute value is used (at least 1).
// For identifiers, the declared signal width is used.
// For binary expressions, the width is the maximum of operand widths.
func (m *Module) exprWidth(e Expr) (int, error) {
	switch node := e.(type) {
	case *Literal:
		abs := node.Value
		if abs < 0 {
			abs = -abs
		}
		width := 1
		for v := uint64(abs); v > 1; v >>= 1 {
			width++
		}
		return width, nil
	case *Identifier:
		sig, ok := m.Signals[node.Name]
		if !ok {
			return 0, fmt.Errorf("identifier %q not declared", node.Name)
		}
		return sig.Width, nil
	case *BinaryExpr:
		if !isSupportedOp(node.Op) {
			return 0, fmt.Errorf("unsupported binary operator %q", node.Op)
		}
		lw, err := m.exprWidth(node.Left)
		if err != nil {
			return 0, err
		}
		rw, err := m.exprWidth(node.Right)
		if err != nil {
			return 0, err
		}
		if lw > rw {
			return lw, nil
		}
		return rw, nil
	default:
		return 0, fmt.Errorf("unknown expression type %T", e)
	}
}

// isSupportedOp reports whether op is a permitted binary operator.
func isSupportedOp(op string) bool {
	switch op {
	case "+", "-", "&", "|", "^":
		return true
	default:
		return false
	}
}
