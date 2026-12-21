package main

import (
	"fmt"
	"math"
)

func main() {
	// Test 1: Simple graph with 2 objectives
	// Graph: 0 -> 1 -> 2, 0 -> 2
	// Edge costs: 0->1: [1, 2], 1->2: [2, 1], 0->2: [3, 3]
	graph1 := map[int]map[int][2]float64{
		0: {1: [2]float64{1, 2}, 2: [2]float64{3, 3}},
		1: {2: [2]float64{2, 1}},
		2: {},
	}
	
	m1 := NewMultiObjectiveShortestPath(graph1, 3, 0.1)
	pf1 := m1.Solve(0, 2)
	
	fmt.Println("Test 1: Simple graph")
	fmt.Println(pf1.String())
	
	// Verify we have at least one solution
	if pf1.Size() == 0 {
		panic("Test 1 failed: no solutions found")
	}
	
	// The true Pareto front should include (3,3) from direct path
	// and possibly (3,3) from 0->1->2 which is (1+2, 2+1) = (3,3)
	// So both paths give (3,3), which is the only non-dominated solution
	foundDirect := false
	for _, s := range pf1.Solutions() {
		if math.Abs(s[0]-3) < 1e-9 && math.Abs(s[1]-3) < 1e-9 {
			foundDirect = true
		}
	}
	if !foundDirect {
		panic("Test 1 failed: expected solution (3,3) not found")
	}
	
	// Test 2: Graph with multiple non-dominated solutions
	// 0 -> 1 -> 3, 0 -> 2 -> 3, 0 -> 3
	// 0->1: [1, 4], 1->3: [4, 1] => total (5, 5)
	// 0->2: [2, 3], 2->3: [3, 2] => total (5, 5)
	// 0->3: [5, 5]
	// All give (5,5), so only one Pareto-optimal solution
	graph2 := map[int]map[int][2]float64{
		0: {1: [2]float64{1, 4}, 2: [2]float64{2, 3}, 3: [2]float64{5, 5}},
		1: {3: [2]float64{4, 1}},
		2: {3: [2]float64{3, 2}},
		3: {},
	}
	
	m2 := NewMultiObjectiveShortestPath(graph2, 4, 0.1)
	pf2 := m2.Solve(0, 3)
	
	fmt.Println("\nTest 2: Multiple paths")
	fmt.Println(pf2.String())
	
	if pf2.Size() == 0 {
		panic("Test 2 failed: no solutions found")
	}
	
	// Test 3: Graph with clearly different trade-offs
	// 0 -> 1 -> 3, 0 -> 2 -> 3
	// 0->1: [1, 10], 1->3: [10, 1] => total (11, 11)
	// 0->2: [5, 5], 2->3: [5, 5] => total (10, 10)
	// (10,10) dominates (11,11), so only (10,10) should be in Pareto front
	graph3 := map[int]map[int][2]float64{
		0: {1: [2]float64{1, 10}, 2: [2]float64{5, 5}},
		1: {3: [2]float64{10, 1}},
		2: {3: [2]float64{5, 5}},
		3: {},
	}
	
	m3 := NewMultiObjectiveShortestPath(graph3, 4, 0.1)
	pf3 := m3.Solve(0, 3)
	
	fmt.Println("\nTest 3: Dominated solutions")
	fmt.Println(pf3.String())
	
	// Check that (10,10) is present and (11,11) is not
	found1010 := false
	found1111 := false
	for _, s := range pf3.Solutions() {
		if math.Abs(s[0]-10) < 1e-9 && math.Abs(s[1]-10) < 1e-9 {
			found1010 = true
		}
		if math.Abs(s[0]-11) < 1e-9 && math.Abs(s[1]-11) < 1e-9 {
			found1111 = true
		}
	}
	if !found1010 {
		panic("Test 3 failed: expected solution (10,10) not found")
	}
	if found1111 {
		panic("Test 3 failed: dominated solution (11,11) should not be in Pareto front")
	}
	
	// Test 4: Discretization correctness
	m4 := NewMultiObjectiveShortestPath(graph1, 3, 0.5)
	maxCost := m4.ComputeMaxCost(0)
	
	// Test discretization
	disc1 := m4.DiscretizeCost(1.0, maxCost)
	disc2 := m4.DiscretizeCost(2.0, maxCost)
	
	fmt.Printf("\nTest 4: Discretization (maxCost=%g)\n", maxCost)
	fmt.Printf("  Discretize(1.0) = %g\n", disc1)
	fmt.Printf("  Discretize(2.0) = %g\n", disc2)
	
	// Discretized values should be non-negative
	if disc1 < 0 || disc2 < 0 {
		panic("Test 4 failed: discretized values should be non-negative")
	}
	
	// Test 5: Epsilon validation
	defer func() {
		if r := recover(); r != nil {
			if r != "epsilon must be positive" {
				panic(fmt.Sprintf("Test 5 failed: unexpected panic: %v", r))
			}
			fmt.Println("\nTest 5: Epsilon validation passed")
		} else {
			panic("Test 5 failed: expected panic for invalid epsilon")
		}
	}()
	_ = NewMultiObjectiveShortestPath(graph1, 3, 0)
	
	// Test 6: Larger graph
	// Chain: 0->1->2->3->4 with varying costs
	graph6 := map[int]map[int][2]float64{
		0: {1: [2]float64{1, 2}},
		1: {2: [2]float64{2, 1}},
		2: {3: [2]float64{1, 3}},
		3: {4: [2]float64{3, 1}},
		4: {},
	}
	
	m6 := NewMultiObjectiveShortestPath(graph6, 5, 0.1)
	pf6 := m6.Solve(0, 4)
	
	fmt.Println("\nTest 6: Chain graph")
	fmt.Println(pf6.String())
	
	if pf6.Size() == 0 {
		panic("Test 6 failed: no solutions found")
	}
	
	// Expected: (1+2+1+3, 2+1+3+1) = (7, 7)
	found77 := false
	for _, s := range pf6.Solutions() {
		if math.Abs(s[0]-7) < 1e-9 && math.Abs(s[1]-7) < 1e-9 {
			found77 = true
		}
	}
	if !found77 {
		panic("Test 6 failed: expected solution (7,7) not found")
	}
	
	// Test 7: Pareto front add/remove logic
	pf7 := &ParetoFront{}
	pf7.Add(1, 5)
	pf7.Add(2, 4)
	pf7.Add(3, 3)
	pf7.Add(4, 2)
	pf7.Add(5, 1)
	
	fmt.Println("\nTest 7: Pareto front operations")
	fmt.Println(pf7.String())
	
	// All should be non-dominated
	if pf7.Size() != 5 {
		panic(fmt.Sprintf("Test 7 failed: expected 5 solutions, got %d", pf7.Size()))
	}
	
	// Add a dominated solution
	pf7.Add(3, 4) // Dominated by (3,3)
	if pf7.Size() != 5 {
		panic("Test 7 failed: dominated solution should not be added")
	}
	
	// Add a solution that dominates existing ones
	pf7.Add(2, 3) // Dominates (2,4), (3,3), (3,4), (4,2), (5,1)
	// After adding (2,3): (1,5) remains, (2,3) added, others dominated
	if pf7.Size() != 2 {
		panic(fmt.Sprintf("Test 7 failed: expected 2 solutions after adding dominating solution, got %d", pf7.Size()))
	}
	
	fmt.Println("\nAll tests passed!")
}
