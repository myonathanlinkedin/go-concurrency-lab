package main

import (
	"math"
	"fmt"
)

func assert(condition bool, msg string) {
	if !condition {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Test 1: Single point – graph must be empty.
	pts1 := []Point{{0, 0}}
	g1 := BuildFarthestNeighborGraph(pts1)
	assert(len(g1.Adj) == 0, "single point should have no edges")

	// Test 2: Two points – each is farthest from the other.
	pts2 := []Point{{0, 0}, {3, 4}} // distance 5
	g2 := BuildFarthestNeighborGraph(pts2)
	assert(len(g2.Adj) == 2, "two points should each have one outgoing edge")
	assert(len(g2.Adj[0]) == 1 && g2.Adj[0][0] == 1, "0→1 edge missing")
	assert(len(g2.Adj[1]) == 1 && g2.Adj[1][0] == 0, "1→0 edge missing")

	// Test 3: Equilateral triangle – each vertex has two farthest neighbors (ties).
	pts3 := []Point{{0, 0}, {1, 0}, {0.5, math.Sqrt(3) / 2}}
	g3 := BuildFarthestNeighborGraph(pts3)
	// Each vertex should have edges to the other two vertices.
	for i := 0; i < 3; i++ {
		edges := g3.Adj[i]
		assert(len(edges) == 2, fmt.Sprintf("vertex %d should have two farthest neighbors", i))
		// Ensure both other indices are present.
		found := make(map[int]bool)
		for _, v := range edges {
			found[v] = true
		}
		assert(found[(i+1)%3] && found[(i+2)%3], fmt.Sprintf("vertex %d missing expected neighbor", i))
	}

	// Test 4: Square – farthest neighbor of each corner is the opposite corner.
	pts4 := []Point{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	g4 := BuildFarthestNeighborGraph(pts4)
	// Expected directed edges: 0→3, 1→2, 2→1, 3→0
	assert(len(g4.Adj[0]) == 1 && g4.Adj[0][0] == 3, "0 should point to 3")
	assert(len(g4.Adj[1]) == 1 && g4.Adj[1][0] == 2, "1 should point to 2")
	assert(len(g4.Adj[2]) == 1 && g4.Adj[2][0] == 1, "2 should point to 1")
	assert(len(g4.Adj[3]) == 1 && g4.Adj[3][0] == 0, "3 should point to 0")

	// Test 5: Duplicate points – distance zero between duplicates, farthest is the distinct point.
	pts5 := []Point{{0, 0}, {0, 0}, {5, 0}}
	g5 := BuildFarthestNeighborGraph(pts5)
	// Points 0 and 1 should each point to 2.
	assert(len(g5.Adj[0]) == 1 && g5.Adj[0][0] == 2, "duplicate 0 should point to 2")
	assert(len(g5.Adj[1]) == 1 && g5.Adj[1][0] == 2, "duplicate 1 should point to 2")
	// Point 2 should have edges to both 0 and 1 (both are equally farthest).
	assert(len(g5.Adj[2]) == 2, "point 2 should have two farthest neighbors")
	found := make(map[int]bool)
	for _, v := range g5.Adj[2] {
		found[v] = true
	}
	assert(found[0] && found[1], "point 2 missing one of the duplicate neighbors")

	// Demonstrate mutual edges extraction on the square case.
	mutual := MutualEdges(g4)
	// In the square, there are no mutual farthest edges (each direction is opposite).
	assert(len(mutual) == 0, "square should have no mutual farthest edges")

	fmt.Println("All assertions passed.")
}
