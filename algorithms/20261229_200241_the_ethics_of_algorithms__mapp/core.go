package main

// Argument represents a single point in the ethical debate.
type Argument struct {
	ID       int
	Title    string
	Category string
}

// DebateGraph holds arguments and their relational edges.
type DebateGraph struct {
	args        map[int]*Argument   // all arguments by ID
	nextID      int                 // incremental ID generator
	supportAdj  map[int][]int       // outgoing support edges: from -> to
	opposeAdj   map[int][]int       // outgoing oppose edges: from -> to
}

// NewDebateGraph creates an empty debate graph.
func NewDebateGraph() *DebateGraph {
	return &DebateGraph{
		args:       make(map[int]*Argument),
		supportAdj: make(map[int][]int),
		opposeAdj:  make(map[int][]int),
		nextID:     1,
	}
}

// AddArgument inserts a new argument and returns a pointer to it.
func (g *DebateGraph) AddArgument(title, category string) *Argument {
	arg := &Argument{
		ID:       g.nextID,
		Title:    title,
		Category: category,
	}
	g.args[arg.ID] = arg
	g.nextID++
	return arg
}

// AddSupportEdge creates a directed support edge from -> to.
func (g *DebateGraph) AddSupportEdge(fromID, toID int) {
	if _, ok := g.args[fromID]; !ok {
		return
	}
	if _, ok := g.args[toID]; !ok {
		return
	}
	g.supportAdj[fromID] = append(g.supportAdj[fromID], toID)
}

// AddOpposeEdge creates a directed oppose edge from -> to.
func (g *DebateGraph) AddOpposeEdge(fromID, toID int) {
	if _, ok := g.args[fromID]; !ok {
		return
	}
	if _, ok := g.args[toID]; !ok {
		return
	}
	g.opposeAdj[fromID] = append(g.opposeAdj[fromID], toID)
}

// GetSupporters returns arguments that support the given argument.
func (g *DebateGraph) GetSupporters(toID int) []*Argument {
	var res []*Argument
	for from, tos := range g.supportAdj {
		for _, t := range tos {
			if t == toID {
				if arg, ok := g.args[from]; ok {
					res = append(res, arg)
				}
			}
		}
	}
	return res
}

// GetOpponents returns arguments that oppose the given argument.
func (g *DebateGraph) GetOpponents(toID int) []*Argument {
	var res []*Argument
	for from, tos := range g.opposeAdj {
		for _, t := range tos {
			if t == toID {
				if arg, ok := g.args[from]; ok {
					res = append(res, arg)
				}
			}
		}
	}
	return res
}

// HasCycle detects a cycle in the support graph using DFS.
func (g *DebateGraph) HasCycle() bool {
	visited := make(map[int]bool)
	recStack := make(map[int]bool)

	var dfs func(v int) bool
	dfs = func(v int) bool {
		if recStack[v] {
			return true
		}
		if visited[v] {
			return false
		}
		visited[v] = true
		recStack[v] = true
		for _, neigh := range g.supportAdj[v] {
			if dfs(neigh) {
				return true
			}
		}
		recStack[v] = false
		return false
	}

	for id := range g.args {
		if dfs(id) {
			return true
		}
	}
	return false
}

// ComputeInfluence runs a PageRank‑style algorithm on the support graph.
// iterations: number of power‑iteration steps.
// damping: typical damping factor (e.g., 0.85).
func (g *DebateGraph) ComputeInfluence(iterations int, damping float64) map[int]float64 {
	N := float64(len(g.args))
	if N == 0 {
		return nil
	}
	// Initialize ranks uniformly.
	rank := make(map[int]float64, len(g.args))
	for id := range g.args {
		rank[id] = 1.0 / N
	}
	// Pre‑compute out‑degree for each node.
	outDeg := make(map[int]int, len(g.args))
	for from, tos := range g.supportAdj {
		outDeg[from] = len(tos)
	}
	// Iterative refinement.
	for i := 0; i < iterations; i++ {
		newRank := make(map[int]float64, len(g.args))
		// Distribute rank contributions.
		for id := range g.args {
			newRank[id] = (1.0 - damping) / N
		}
		for from, tos := range g.supportAdj {
			if outDeg[from] == 0 {
				continue
			}
			share := damping * rank[from] / float64(outDeg[from])
			for _, to := range tos {
				newRank[to] += share
			}
		}
		rank = newRank
	}
	return rank
}
