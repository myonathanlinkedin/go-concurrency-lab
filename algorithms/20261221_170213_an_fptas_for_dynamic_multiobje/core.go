package main

import (
	"fmt"
	"math"
	"sort"
)

// MultiObjectiveShortestPath implements an FPTAS for the 2-objective shortest path problem.
// It uses a discretization approach where one objective is discretized and the other is optimized.
type MultiObjectiveShortestPath struct {
	graph    map[int]map[int][2]float64 // adjacency list: node -> neighbor -> [cost1, cost2]
	numNodes int
	epsilon  float64
}

// NewMultiObjectiveShortestPath creates a new instance with the given graph and epsilon.
// graph is represented as adjacency list: node -> neighbor -> [cost1, cost2]
func NewMultiObjectiveShortestPath(graph map[int]map[int][2]float64, numNodes int, epsilon float64) *MultiObjectiveShortestPath {
	if epsilon <= 0 {
		panic("epsilon must be positive")
	}
	return &MultiObjectiveShortestPath{
		graph:    graph,
		numNodes: numNodes,
		epsilon:  epsilon,
	}
}

// DiscretizeCost discretizes a cost value based on the maximum cost and epsilon.
// This is the core of the FPTAS: we round costs to reduce the state space.
func (m *MultiObjectiveShortestPath) DiscretizeCost(cost, maxCost float64) float64 {
	if maxCost == 0 {
		return 0
	}
	// Scale factor: we want at most 1/epsilon distinct values
	scale := maxCost / m.epsilon
	if scale == 0 {
		return 0
	}
	// Round to nearest multiple of scale
	discretized := math.Round(cost/scale) * scale
	// Ensure non-negative
	if discretized < 0 {
		discretized = 0
	}
	return discretized
}

// ParetoFront represents a set of non-dominated solutions.
// Each solution is a pair (cost1, cost2).
type ParetoFront struct {
	solutions [][2]float64
}

// Add adds a new solution to the Pareto front, removing dominated solutions.
// A solution (c1, c2) dominates (c1', c2') if c1 <= c1' and c2 <= c2' and (c1 < c1' or c2 < c2').
func (pf *ParetoFront) Add(cost1, cost2 float64) {
	// Check if new solution is dominated by any existing solution
	for _, s := range pf.solutions {
		if s[0] <= cost1 && s[1] <= cost2 && (s[0] < cost1 || s[1] < cost2) {
			return // New solution is dominated, don't add
		}
	}
	// Remove solutions dominated by the new one
	var newSolutions [][2]float64
	for _, s := range pf.solutions {
		if !(cost1 <= s[0] && cost2 <= s[1] && (cost1 < s[0] || cost2 < s[1])) {
			newSolutions = append(newSolutions, s)
		}
	}
	newSolutions = append(newSolutions, [2]float64{cost1, cost2})
	pf.solutions = newSolutions
}

// Size returns the number of solutions in the Pareto front.
func (pf *ParetoFront) Size() int {
	return len(pf.solutions)
}

// Solutions returns all solutions in the Pareto front.
func (pf *ParetoFront) Solutions() [][2]float64 {
	return pf.solutions
}

// ComputeMaxCost computes the maximum possible cost for objective 1 from source to any node.
// This is used for discretization scaling.
func (m *MultiObjectiveShortestPath) ComputeMaxCost(source int) float64 {
	// Use Dijkstra-like approach to find max cost path (actually we want an upper bound)
	// For simplicity, we compute the sum of all positive edge costs as an upper bound
	maxCost := 0.0
	for _, neighbors := range m.graph {
		for _, costs := range neighbors {
			if costs[0] > maxCost {
				maxCost = costs[0]
			}
		}
	}
	// Multiply by number of nodes to get a safe upper bound
	return maxCost * float64(m.numNodes)
}

// Solve computes the approximate Pareto front using the FPTAS.
// Returns a ParetoFront with approximate non-dominated solutions.
func (m *MultiObjectiveShortestPath) Solve(source, target int) *ParetoFront {
	maxCost1 := m.ComputeMaxCost(source)
	
	// For each node, maintain a Pareto front of (discretized_cost1, cost2) pairs
	// We use a map from discretized cost1 to the minimum cost2 for that discretized value
	nodeFronts := make([]map[float64]float64, m.numNodes)
	for i := range nodeFronts {
		nodeFronts[i] = make(map[float64]float64)
	}
	
	// Initialize source
	nodeFronts[source][0] = 0
	
	// Use a priority queue-like approach: process states in order of cost2
	// State: (node, discretized_cost1, cost2)
	type state struct {
		node       int
		discCost1  float64
		cost2      float64
	}
	
	// Simple approach: iterate until no improvements (Bellman-Ford style with Pareto pruning)
	changed := true
	for changed {
		changed = false
		for u := 0; u < m.numNodes; u++ {
			for discC1, c2 := range nodeFronts[u] {
				for v, costs := range m.graph[u] {
					newDiscC1 := m.DiscretizeCost(discC1+costs[0], maxCost1)
					newC2 := c2 + costs[1]
					
					// Check if this improves the Pareto front at node v
					existing, exists := nodeFronts[v][newDiscC1]
					if !exists || newC2 < existing {
						// Check if (newDiscC1, newC2) is dominated by any existing solution at v
						dominated := false
						for eDiscC1, eC2 := range nodeFronts[v] {
							if eDiscC1 <= newDiscC1 && eC2 <= newC2 && (eDiscC1 < newDiscC1 || eC2 < newC2) {
								dominated = true
								break
							}
						}
						if !dominated {
							nodeFronts[v][newDiscC1] = newC2
							// Remove dominated solutions
							var toRemove []float64
							for eDiscC1, eC2 := range nodeFronts[v] {
								if newDiscC1 <= eDiscC1 && newC2 <= eC2 && (newDiscC1 < eDiscC1 || newC2 < eC2) {
									toRemove = append(toRemove, eDiscC1)
								}
							}
							for _, key := range toRemove {
								delete(nodeFronts[v], key)
							}
							changed = true
						}
					}
				}
			}
		}
	}
	
	// Extract Pareto front from target node
	pf := &ParetoFront{}
	for discC1, c2 := range nodeFronts[target] {
		// Convert back to approximate original cost1
		approxCost1 := discC1
		pf.Add(approxCost1, c2)
	}
	
	// Sort solutions by cost1 for deterministic output
	sort.Slice(pf.solutions, func(i, j int) bool {
		if pf.solutions[i][0] != pf.solutions[j][0] {
			return pf.solutions[i][0] < pf.solutions[j][0]
		}
		return pf.solutions[i][1] < pf.solutions[j][1]
	})
	
	return pf
}

// VerifyApproximation checks if the solution satisfies the (1+epsilon) approximation guarantee.
// For each solution in the approximate front, there should be a true Pareto-optimal solution
// within (1+epsilon) factor for both objectives.
func VerifyApproximation(approxFront, trueFront *ParetoFront, epsilon float64) bool {
	for _, approx := range approxFront.Solutions() {
		found := false
		for _, trueSol := range trueFront.Solutions() {
			if trueSol[0] <= approx[0]*(1+epsilon) && trueSol[1] <= approx[1]*(1+epsilon) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// String returns a string representation of the Pareto front.
func (pf *ParetoFront) String() string {
	if len(pf.solutions) == 0 {
		return "empty Pareto front"
	}
	result := "Pareto front: ["
	for i, s := range pf.solutions {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("(%g, %g)", s[0], s[1])
	}
	result += "]"
	return result
}
