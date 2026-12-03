package main

import (
	"fmt"
	"sort"
)

// EClassID uniquely identifies an e‑class.
type EClassID int

// ENode represents a term (operator with child e‑class references).
type ENode struct {
	Op       string
	Children []EClassID
}

// EClass holds a set of ENodes that are equivalent.
type EClass struct {
	ID    EClassID
	ENodes []ENode
}

// EGraph is a collection of e‑classes forming a directed graph.
type EGraph struct {
	classes map[EClassID]*EClass
	nextID  EClassID
}

// NewEGraph creates an empty e‑graph.
func NewEGraph() *EGraph {
	return &EGraph{
		classes: make(map[EClassID]*EClass),
		nextID:  0,
	}
}

// AddEClass creates a new e‑class and returns its ID.
func (g *EGraph) AddEClass() EClassID {
	id := g.nextID
	g.nextID++
	g.classes[id] = &EClass{ID: id}
	return id
}

// AddENode adds an enode to the specified e‑class.
func (g *EGraph) AddENode(classID EClassID, op string, children []EClassID) {
	cls, ok := g.classes[classID]
	if !ok {
		panic(fmt.Sprintf("AddENode: unknown class %d", classID))
	}
	cls.ENodes = append(cls.ENodes, ENode{Op: op, Children: children})
}

// successors returns all directly reachable e‑class IDs from the given class.
func (g *EGraph) successors(id EClassID) []EClassID {
	cls := g.classes[id]
	var succ []EClassID
	for _, n := range cls.ENodes {
		succ = append(succ, n.Children...)
	}
	return succ
}

// FindSCCs computes strongly connected components using Tarjan's algorithm.
// The result is a slice of SCCs, each being a slice of EClassID.
// SCCs are returned in topological order (reverse finish order).
func (g *EGraph) FindSCCs() [][]EClassID {
	var index int
	indexMap := make(map[EClassID]int)
	lowlink := make(map[EClassID]int)
	onStack := make(map[EClassID]bool)
	var stack []EClassID
	var sccs [][]EClassID

	var strongConnect func(v EClassID)
	strongConnect = func(v EClassID) {
		indexMap[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range g.successors(v) {
			if _, visited := indexMap[w]; !visited {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indexMap[w] < lowlink[v] {
					lowlink[v] = indexMap[w]
				}
			}
		}

		if lowlink[v] == indexMap[v] {
			var component []EClassID
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				component = append(component, w)
				if w == v {
					break
				}
			}
			sccs = append(sccs, component)
		}
	}

	// deterministic iteration order
	ids := make([]int, 0, len(g.classes))
	for id := range g.classes {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)

	for _, i := range ids {
		id := EClassID(i)
		if _, visited := indexMap[id]; !visited {
			strongConnect(id)
		}
	}
	return sccs
}

// isSimpleCycle checks whether the given SCC forms a simple directed cycle:
// - each class has exactly one enode,
// - that enode has exactly one child,
// - the child belongs to the same SCC,
// - the mapping forms a permutation with no fixed points unless the SCC size is 1 (self‑loop).
func (g *EGraph) isSimpleCycle(scc []EClassID) bool {
	if len(scc) == 0 {
		return false
	}
	// Build a set for fast membership test.
	set := make(map[EClassID]bool, len(scc))
	for _, id := range scc {
		set[id] = true
	}
	// Map each class to its unique child.
	childMap := make(map[EClassID]EClassID, len(scc))
	for _, id := range scc {
		cls := g.classes[id]
		if len(cls.ENodes) != 1 {
			return false
		}
		node := cls.ENodes[0]
		if len(node.Children) != 1 {
			return false
		}
		child := node.Children[0]
		if !set[child] {
			return false
		}
		childMap[id] = child
	}
	// Verify that the mapping is a single cycle.
	visited := make(map[EClassID]bool, len(scc))
	start := scc[0]
	cur := start
	for i := 0; i < len(scc); i++ {
		if visited[cur] {
			return false
		}
		visited[cur] = true
		cur = childMap[cur]
	}
	// After traversing len(scc) steps we must be back at start.
	if cur != start {
		return false
	}
	// Ensure all nodes were visited.
	return len(visited) == len(scc)
}

// RemovableCycles returns all SCCs that satisfy the simple‑cycle criterion.
// Each returned slice lists the e‑class IDs belonging to a removable cycle.
func (g *EGraph) RemovableCycles() [][]EClassID {
	sccs := g.FindSCCs()
	var cycles [][]EClassID
	for _, comp := range sccs {
		if len(comp) == 1 {
			// Single‑node SCC may be a self‑loop.
			id := comp[0]
			cls := g.classes[id]
			if len(cls.ENodes) == 1 && len(cls.ENodes[0].Children) == 1 && cls.ENodes[0].Children[0] == id {
				cycles = append(cycles, comp)
			}
			continue
		}
		if g.isSimpleCycle(comp) {
			cycles = append(cycles, comp)
		}
	}
	return cycles
}
