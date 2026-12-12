package main

import (
	"fmt"
)

// Constants defining the dual base increments.
// Explicitly typed to avoid overflow issues.
const (
	base1 uint64 = 1
	base2 uint64 = 2
)

// Node represents a process in the simulated distributed system.
type Node struct {
	ID       int      // Unique identifier of the node.
	LeaderID int      // Current known leader identifier.
	Rank1    uint64   // Rank according to base1.
	Rank2    uint64   // Rank according to base2.
	Neigh    []int    // Indices of neighboring nodes.
}

// Network encapsulates a collection of nodes and provides
// methods to simulate the self‑stabilizing ranking and leader election.
type Network struct {
	Nodes []Node
}

// NewNetwork constructs a network given the number of nodes and an edge list.
// edges is a slice of pairs [2]int where each pair denotes an undirected edge.
func NewNetwork(numNodes int, edges [][2]int) *Network {
	if numNodes <= 0 {
		panic("numNodes must be positive")
	}
	nodes := make([]Node, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = Node{
			ID:       i,
			LeaderID: i, // Initially each node considers itself the leader.
			Rank1:    0,
			Rank2:    0,
			Neigh:    []int{},
		}
	}
	// Populate adjacency lists.
	for _, e := range edges {
		u, v := e[0], e[1]
		if u < 0 || u >= numNodes || v < 0 || v >= numNodes {
			panic(fmt.Sprintf("edge contains invalid node index: %v", e))
		}
		nodes[u].Neigh = append(nodes[u].Neigh, v)
		nodes[v].Neigh = append(nodes[v].Neigh, u)
	}
	return &Network{Nodes: nodes}
}

// snapshot returns a shallow copy of the current node states.
// It is used to provide a consistent view for a synchronous step.
func (net *Network) snapshot() []Node {
	snap := make([]Node, len(net.Nodes))
	copy(snap, net.Nodes)
	return snap
}

// Step performs a single synchronous round of the algorithm.
// It returns true if at least one node changed its state.
func (net *Network) Step() bool {
	old := net.snapshot()
	changed := false

	for i, node := range net.Nodes {
		bestLeader := node.LeaderID
		bestRank1 := node.Rank1
		bestRank2 := node.Rank2

		// Examine all neighbors' states.
		for _, nbIdx := range node.Neigh {
			neighbor := old[nbIdx]

			// Prefer smaller leader ID.
			if neighbor.LeaderID < bestLeader {
				bestLeader = neighbor.LeaderID
				bestRank1 = neighbor.Rank1 + base1
				bestRank2 = neighbor.Rank2 + base2
				continue
			}
			// If same leader, keep the shorter distance (lexicographic on (Rank1, Rank2)).
			if neighbor.LeaderID == bestLeader {
				candRank1 := neighbor.Rank1 + base1
				candRank2 := neighbor.Rank2 + base2
				if candRank1 < bestRank1 || (candRank1 == bestRank1 && candRank2 < bestRank2) {
					bestRank1 = candRank1
					bestRank2 = candRank2
				}
			}
		}

		// Apply updates if any field differs.
		if bestLeader != node.LeaderID || bestRank1 != node.Rank1 || bestRank2 != node.Rank2 {
			net.Nodes[i].LeaderID = bestLeader
			net.Nodes[i].Rank1 = bestRank1
			net.Nodes[i].Rank2 = bestRank2
			changed = true
		}
	}
	return changed
}

// RunUntilStable iterates Step until a stable configuration is reached
// or a safety bound on iterations is exceeded.
// It returns the number of rounds executed.
func (net *Network) RunUntilStable(maxRounds int) int {
	if maxRounds <= 0 {
		maxRounds = len(net.Nodes) * len(net.Nodes) // generous default
	}
	rounds := 0
	for rounds < maxRounds {
		if !net.Step() {
			break
		}
		rounds++
	}
	return rounds
}

// VerifyInvariants checks that within each connected component all nodes share
// the same leader and that ranks are consistent with distances.
// It panics if any invariant is violated.
func (net *Network) VerifyInvariants() {
	visited := make([]bool, len(net.Nodes))
	for i := range net.Nodes {
		if visited[i] {
			continue
		}
		// BFS to collect component.
		queue := []int{i}
		visited[i] = true
		component := []int{i}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, nb := range net.Nodes[cur].Neigh {
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
					component = append(component, nb)
				}
			}
		}
		// Determine expected leader (minimum ID in component).
		expectedLeader := net.Nodes[component[0]].ID
		for _, idx := range component {
			if net.Nodes[idx].ID < expectedLeader {
				expectedLeader = net.Nodes[idx].ID
			}
		}
		// Verify each node.
		for _, idx := range component {
			node := net.Nodes[idx]
			if node.LeaderID != expectedLeader {
				panic(fmt.Sprintf("node %d has leader %d, expected %d", node.ID, node.LeaderID, expectedLeader))
			}
			// Rank consistency: distance from leader should equal Rank1/base1 and Rank2/base2.
			// Since base increments are constant, we can compute expected distance via BFS.
			// Perform a simple BFS from the leader to compute distances.
			// (We recompute per component for clarity; cost is negligible for tests.)
			dist := bfsDistance(net, expectedLeader, node.ID)
			expRank1 := uint64(dist) * base1
			expRank2 := uint64(dist) * base2
			if node.Rank1 != expRank1 || node.Rank2 != expRank2 {
				panic(fmt.Sprintf("node %d ranks mismatch: got (%d,%d), expected (%d,%d)", node.ID, node.Rank1, node.Rank2, expRank1, expRank2))
			}
		}
	}
}

// bfsDistance computes the shortest path length between src and dst within the network.
// It assumes the graph is unweighted and undirected.
func bfsDistance(net *Network, src, dst int) int {
	if src == dst {
		return 0
	}
	visited := make([]bool, len(net.Nodes))
	queue := []int{src}
	visited[src] = true
	dist := 0
	for len(queue) > 0 {
		nextQueue := []int{}
		dist++
		for _, cur := range queue {
			for _, nb := range net.Nodes[cur].Neigh {
				if visited[nb] {
					continue
				}
				if nb == dst {
					return dist
				}
				visited[nb] = true
				nextQueue = append(nextQueue, nb)
			}
		}
		queue = nextQueue
	}
	// If unreachable, return a large sentinel (should not happen within a component).
	return -1
}

// GetLeaders returns a map from component identifier (leader ID) to the list of node IDs belonging to it.
func (net *Network) GetLeaders() map[int][]int {
	leaders := make(map[int][]int)
	for _, node := range net.Nodes {
		leaders[node.LeaderID] = append(leaders[node.LeaderID], node.ID)
	}
	return leaders
}
