package main

import (
	"sort"
	"fmt"
)

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func testSimpleCycle() {
	g := NewEGraph()
	a := g.AddEClass()
	b := g.AddEClass()
	c := g.AddEClass()

	// a -> b, b -> c, c -> a
	g.AddENode(a, "f", []EClassID{b})
	g.AddENode(b, "f", []EClassID{c})
	g.AddENode(c, "f", []EClassID{a})

	cycles := g.RemovableCycles()
	assert(len(cycles) == 1, "expected one removable cycle")
	cycle := cycles[0]
	// Order is not guaranteed; sort for comparison.
	expected := []EClassID{a, b, c}
	sortIDs := func(s []EClassID) []EClassID {
		tmp := make([]int, len(s))
		for i, v := range s {
			tmp[i] = int(v)
		}
		sort.Ints(tmp)
		res := make([]EClassID, len(tmp))
		for i, v := range tmp {
			res[i] = EClassID(v)
		}
		return res
	}
	assert(equalSlice(sortIDs(cycle), sortIDs(expected)), "cycle members mismatch")
	_ = g // silence unused warning
}

func testSelfLoop() {
	g := NewEGraph()
	x := g.AddEClass()
	g.AddENode(x, "id", []EClassID{x}) // self‑loop

	cycles := g.RemovableCycles()
	assert(len(cycles) == 1, "expected one self‑loop cycle")
	assert(cycles[0][0] == x, "self‑loop ID mismatch")
	_ = g
}

func testNonRemovable() {
	g := NewEGraph()
	a := g.AddEClass()
	b := g.AddEClass()
	c := g.AddEClass()
	d := g.AddEClass()

	// a -> b, b -> c, c -> a (simple cycle)
	g.AddENode(a, "f", []EClassID{b})
	g.AddENode(b, "f", []EClassID{c})
	g.AddENode(c, "f", []EClassID{a})

	// d -> a (extra edge breaking simplicity)
	g.AddENode(d, "g", []EClassID{a})

	cycles := g.RemovableCycles()
	// The presence of extra edge does not affect the SCC, but d is outside the SCC.
	// The SCC {a,b,c} is still a simple cycle, so it should be reported.
	assert(len(cycles) == 1, "expected one removable cycle despite extra edge")
	_ = g
}

func testMultipleCycles() {
	g := NewEGraph()
	// First cycle: 0->1->0
	x0 := g.AddEClass()
	x1 := g.AddEClass()
	g.AddENode(x0, "f", []EClassID{x1})
	g.AddENode(x1, "f", []EClassID{x0})

	// Second cycle: 2->3->4->2
	y2 := g.AddEClass()
	y3 := g.AddEClass()
	y4 := g.AddEClass()
	g.AddENode(y2, "h", []EClassID{y3})
	g.AddENode(y3, "h", []EClassID{y4})
	g.AddENode(y4, "h", []EClassID{y2})

	cycles := g.RemovableCycles()
	assert(len(cycles) == 2, "expected two removable cycles")
	// Verify sizes
	var sizes []int
	for _, c := range cycles {
		sizes = append(sizes, len(c))
	}
	sort.Ints(sizes)
	assert(equalIntSlice(sizes, []int{2, 3}), "unexpected cycle size distribution")
	_ = g
}

// Helper equality functions.
func equalSlice(a, b []EClassID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func equalIntSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println("Running tests for E‑Graph removable cycle detection...")
	testSimpleCycle()
	testSelfLoop()
	testNonRemovable()
	testMultipleCycles()
	fmt.Println("All tests passed.")
}
