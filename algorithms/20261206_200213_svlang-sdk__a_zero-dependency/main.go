package main

import "fmt"

func main() {
	// Positive test: a well‑formed module.
	mod := NewModule("top")
	if err := mod.AddSignal("a", Wire, 8); err != nil {
		panic(fmt.Sprintf("unexpected error adding signal a: %v", err))
	}
	if err := mod.AddSignal("b", Wire, 8); err != nil {
		panic(fmt.Sprintf("unexpected error adding signal b: %v", err))
	}
	if err := mod.AddSignal("c", Wire, 8); err != nil {
		panic(fmt.Sprintf("unexpected error adding signal c: %v", err))
	}
	// c = a + b
	if err := mod.AddAssign("c", &BinaryExpr{
		Op:    "+",
		Left:  &Identifier{Name: "a"},
		Right: &Identifier{Name: "b"},
	}); err != nil {
		panic(fmt.Sprintf("unexpected error adding assignment: %v", err))
	}
	if err := mod.Validate(); err != nil {
		panic(fmt.Sprintf("validation failed for well‑formed module: %v", err))
	}

	// Edge case 1: duplicate signal declaration.
	if err := mod.AddSignal("a", Wire, 4); err == nil {
		panic("expected error on duplicate signal declaration, got nil")
	}

	// Edge case 2: assignment to undeclared LHS.
	if err := mod.AddAssign("undef_lhs", &Literal{Value: 5}); err != nil {
		panic(fmt.Sprintf("unexpected error adding assignment with undeclared lhs: %v", err))
	}
	if err := mod.Validate(); err == nil {
		panic("expected validation error for undeclared lhs signal, got nil")
	}
	// Clean up the erroneous statement for subsequent tests.
	mod.Statements = mod.Statements[:len(mod.Statements)-1]

	// Edge case 3: RHS uses undeclared identifier.
	if err := mod.AddAssign("c", &BinaryExpr{
		Op:    "+",
		Left:  &Identifier{Name: "a"},
		Right: &Identifier{Name: "missing"},
	}); err != nil {
		panic(fmt.Sprintf("unexpected error adding assignment with missing rhs identifier: %v", err))
	}
	if err := mod.Validate(); err == nil {
		panic("expected validation error for missing rhs identifier, got nil")
	}
	// Remove the faulty statement.
	mod.Statements = mod.Statements[:len(mod.Statements)-1]

	// Edge case 4: width mismatch (rhs wider than lhs).
	if err := mod.AddSignal("d", Wire, 4); err != nil {
		panic(fmt.Sprintf("unexpected error adding signal d: %v", err))
	}
	if err := mod.AddAssign("d", &BinaryExpr{
		Op:    "+",
		Left:  &Identifier{Name: "a"},
		Right: &Identifier{Name: "b"},
	}); err != nil {
		panic(fmt.Sprintf("unexpected error adding width‑mismatch assignment: %v", err))
	}
	if err := mod.Validate(); err == nil {
		panic("expected validation error for width mismatch, got nil")
	}
	// All assertions passed.
	fmt.Println("All tests passed.")
}
