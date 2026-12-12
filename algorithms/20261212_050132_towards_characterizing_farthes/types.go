package main

// Point represents a point in 2‑dimensional Euclidean space.
type Point struct {
	X float64
	Y float64
}

// Graph stores a directed adjacency list where the key is the source
// vertex index and the slice contains destination vertex indices.
type Graph struct {
	Adj map[int][]int
}

// NewGraph creates an empty directed graph.
func NewGraph() *Graph {
	return &Graph{Adj: make(map[int][]int)}
}

// AddEdge inserts a directed edge from 'from' to 'to'.
func (g *Graph) AddEdge(from, to int) {
	g.Adj[from] = append(g.Adj[from], to)
}
