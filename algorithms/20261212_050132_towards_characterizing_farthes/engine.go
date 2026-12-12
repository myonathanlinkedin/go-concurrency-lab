package main

import (
	"math"
)

// distanceSq returns the squared Euclidean distance between two points.
func distanceSq(a, b Point) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

// epsilon is used for floating‑point equality when comparing distances.
const epsilon = 1e-9

// BuildFarthestNeighborGraph constructs the directed farthest‑neighbor graph
// for the supplied slice of points. For each point i, an edge i→j is added
// for every point j that attains the maximal distance from i.
func BuildFarthestNeighborGraph(points []Point) *Graph {
	n := len(points)
	g := NewGraph()
	if n == 0 {
		return g
	}
	for i := 0; i < n; i++ {
		maxDist := -1.0
		// First pass: determine maximal distance from i.
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			d := distanceSq(points[i], points[j])
			if d > maxDist {
				maxDist = d
			}
		}
		// Second pass: collect all j whose distance equals maxDist (within epsilon).
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			if math.Abs(distanceSq(points[i], points[j])-maxDist) <= epsilon {
				g.AddEdge(i, j)
			}
		}
	}
	return g
}

// MutualEdges returns a set of undirected edges where both directions exist
// in the directed graph. The result is represented as a map where the key
// is the smaller vertex index and the value is a map of larger indices.
func MutualEdges(g *Graph) map[int]map[int]bool {
	mutual := make(map[int]map[int]bool)
	for from, tos := range g.Adj {
		for _, to := range tos {
			// Check if the reverse edge exists.
			for _, rev := range g.Adj[to] {
				if rev == from {
					// Store edge with ordered vertices.
					small, large := from, to
					if small > large {
						small, large = large, small
					}
					if _, ok := mutual[small]; !ok {
						mutual[small] = make(map[int]bool)
					}
					mutual[small][large] = true
				}
			}
		}
	}
	return mutual
}
