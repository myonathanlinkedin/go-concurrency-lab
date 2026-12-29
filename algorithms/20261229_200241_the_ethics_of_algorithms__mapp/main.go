package main

import (
	"fmt"
	"math"
)

// approxEqual checks floating‑point equality within a tolerance.
func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func main() {
	// Build a small debate graph.
	g := NewDebateGraph()
	a1 := g.AddArgument("Algorithms must be transparent", "Transparency")
	a2 := g.AddArgument("Transparency can expose proprietary methods", "IntellectualProperty")
	a3 := g.AddArgument("Lack of transparency harms trust", "Trust")

	// Define relationships.
	g.AddSupportEdge(a1.ID, a3.ID) // A1 supports A3
	g.AddOpposeEdge(a2.ID, a1.ID) // A2 opposes A1

	// Verify supporters retrieval.
	supporters := g.GetSupporters(a3.ID)
	if len(supporters) != 1 || supporters[0].ID != a1.ID {
		panic("supporters test failed")
	}

	// Verify opponents retrieval.
	opponents := g.GetOpponents(a1.ID)
	if len(opponents) != 1 || opponents[0].ID != a2.ID {
		panic("opponents test failed")
	}

	// Cycle detection should be false initially.
	if g.HasCycle() {
		panic("unexpected cycle detected")
	}

	// Introduce a cycle and verify detection.
	g.AddSupportEdge(a3.ID, a1.ID) // creates A1 -> A3 -> A1
	if !g.HasCycle() {
		panic("cycle detection failed")
	}

	// Compute influence scores (PageRank) with enough iterations.
	scores := g.ComputeInfluence(30, 0.85)

	// Basic sanity checks on influence values.
	if scores == nil || len(scores) != 3 {
		panic("influence computation returned invalid result")
	}
	// Expect that arguments involved in the cycle have higher scores than the isolated one.
	if !(scores[a1.ID] > scores[a2.ID] && scores[a3.ID] > scores[a2.ID]) {
		panic("influence ranking does not reflect cycle advantage")
	}
	// Ensure scores sum to approximately 1.
	var total float64
	for _, v := range scores {
		total += v
	}
	if !approxEqual(total, 1.0) {
		panic("influence scores do not sum to 1")
	}

	// Output for visual confirmation (not required for correctness).
	fmt.Printf("Influence scores: %+v\n", scores)
	fmt.Println("All assertions passed")
}
