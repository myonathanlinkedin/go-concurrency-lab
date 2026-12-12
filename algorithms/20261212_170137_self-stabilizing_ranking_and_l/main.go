package main

import (
	"fmt"
)

func assert(condition bool, msg string) {
	if !condition {
		panic("assertion failed: " + msg)
	}
}

// testLineTopology creates a linear chain of n nodes and verifies convergence.
func testLineTopology(n int) {
	edges := make([][2]int, 0, n-1)
	for i := 0; i < n-1; i++ {
		edges = append(edges, [2]int{i, i + 1})
	}
	net := NewNetwork(n, edges)
	rounds := net.RunUntilStable(0)
	fmt.Printf("Line topology (%d nodes) stabilized in %d rounds\n", n, rounds)
	// Expected leader is node 0.
	for i := 0; i < n; i++ {
		node := net.Nodes[i]
		assert(node.LeaderID == 0, fmt.Sprintf("node %d expected leader 0, got %d", i, node.LeaderID))
		expectedRank1 := uint64(i) * base1
		expectedRank2 := uint64(i) * base2
		assert(node.Rank1 == expectedRank1, fmt.Sprintf("node %d Rank1 mismatch: got %d, expected %d", i, node.Rank1, expectedRank1))
		assert(node.Rank2 == expectedRank2, fmt.Sprintf("node %d Rank2 mismatch: got %d, expected %d", i, node.Rank2, expectedRank2))
	}
	net.VerifyInvariants()
}

// testTwoComponents creates two disconnected components and checks independent elections.
func testTwoComponents() {
	// Component A: nodes 0-1-2 (line)
	// Component B: nodes 3-4 (edge)
	edges := [][2]int{
		{0, 1}, {1, 2}, // A
		{3, 4}, // B
	}
	net := NewNetwork(5, edges)
	net.RunUntilStable(0)
	// Component A leader should be 0, component B leader should be 3.
	assert(net.Nodes[0].LeaderID == 0, "node 0 leader")
	assert(net.Nodes[1].LeaderID == 0, "node 1 leader")
	assert(net.Nodes[2].LeaderID == 0, "node 2 leader")
	assert(net.Nodes[3].LeaderID == 3, "node 3 leader")
	assert(net.Nodes[4].LeaderID == 3, "node 4 leader")
	// Verify ranks correspond to distances.
	expectedRanks := map[int]uint64{
		0: 0,
		1: base1,
		2: 2 * base1,
		3: 0,
		4: base1,
	}
	for i := 0; i < 5; i++ {
		node := net.Nodes[i]
		expR1 := expectedRanks[i]
		expR2 := expR1 * (base2 / base1) // since base2 = 2*base1, this yields 2*distance
		assert(node.Rank1 == expR1, fmt.Sprintf("node %d Rank1", i))
		assert(node.Rank2 == expR2, fmt.Sprintf("node %d Rank2", i))
	}
	net.VerifyInvariants()
}

// testRingTopology creates a ring where the smallest ID should become leader.
func testRingTopology(n int) {
	if n < 3 {
		panic("ring needs at least 3 nodes")
	}
	edges := make([][2]int, 0, n)
	for i := 0; i < n; i++ {
		edges = append(edges, [2]int{i, (i + 1) % n})
	}
	net := NewNetwork(n, edges)
	net.RunUntilStable(0)
	// All nodes should have leader 0.
	for i := 0; i < n; i++ {
		assert(net.Nodes[i].LeaderID == 0, fmt.Sprintf("node %d leader", i))
	}
	net.VerifyInvariants()
}

// testSelfStabilization verifies that starting from an arbitrary (possibly inconsistent) state
// the algorithm still converges.
func testSelfStabilization() {
	// Build a triangle (0-1-2 fully connected).
	edges := [][2]int{
		{0, 1}, {1, 2}, {2, 0},
	}
	net := NewNetwork(3, edges)
	// Manually corrupt the initial state.
	net.Nodes[0].LeaderID = 2
	net.Nodes[0].Rank1 = 5
	net.Nodes[0].Rank2 = 10
	net.Nodes[1].LeaderID = 1
	net.Nodes[1].Rank1 = 0
	net.Nodes[1].Rank2 = 0
	net.Nodes[2].LeaderID = 0
	net.Nodes[2].Rank1 = 2
	net.Nodes[2].Rank2 = 4

	net.RunUntilStable(0)
	// After stabilization, leader must be 0 for all.
	for i := 0; i < 3; i++ {
		assert(net.Nodes[i].LeaderID == 0, fmt.Sprintf("node %d leader after self‑stabilization", i))
	}
	net.VerifyInvariants()
}

func main() {
	fmt.Println("Running Self‑Stabilizing Ranking and Leader Election tests...")
	testLineTopology(5)
	testTwoComponents()
	testRingTopology(6)
	testSelfStabilization()
	fmt.Println("All tests passed.")
}
