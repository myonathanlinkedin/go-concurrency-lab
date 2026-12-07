package main

import (
	"container/heap"
	"math"
)

// Point represents a 2D point.
type Point struct {
	X, Y float64
}

// Polygon represents a simple polygon (vertices in order).
type Polygon struct {
	Vertices []Point
}

// Edge represents an adjacency list edge.
type Edge struct {
	To     int
	Weight float64
}

// orientation returns the cross product of (b-a) and (c-a).
func orientation(a, b, c Point) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

// onSegment checks if point c lies on segment ab.
func onSegment(a, b, c Point) bool {
	if math.Min(a.X, b.X) <= c.X && c.X <= math.Max(a.X, b.X) &&
		math.Min(a.Y, b.Y) <= c.Y && c.Y <= math.Max(a.Y, b.Y) {
		return true
	}
	return false
}

// segmentsIntersect checks if segments ab and cd intersect.
func segmentsIntersect(a, b, c, d Point) bool {
	o1 := orientation(a, b, c)
	o2 := orientation(a, b, d)
	o3 := orientation(c, d, a)
	o4 := orientation(c, d, b)

	if o1 == 0 && onSegment(a, b, c) {
		return true
	}
	if o2 == 0 && onSegment(a, b, d) {
		return true
	}
	if o3 == 0 && onSegment(c, d, a) {
		return true
	}
	if o4 == 0 && onSegment(c, d, b) {
		return true
	}

	return (o1 > 0) != (o2 > 0) && (o3 > 0) != (o4 > 0)
}

// segmentIntersectsPolygon checks if segment ab intersects any edge of polygon p.
func segmentIntersectsPolygon(a, b Point, p Polygon) bool {
	n := len(p.Vertices)
	for i := 0; i < n; i++ {
		c := p.Vertices[i]
		d := p.Vertices[(i+1)%n]
		if segmentsIntersect(a, b, c, d) {
			return true
		}
	}
	return false
}

// buildVisibilityGraph constructs the visibility graph.
// Returns adjacency list and the index of start and goal.
func buildVisibilityGraph(start, goal Point, obstacles []Polygon) ([][]Edge, int, int) {
	points := []Point{start, goal}
	for _, obs := range obstacles {
		points = append(points, obs.Vertices...)
	}
	n := len(points)
	adj := make([][]Edge, n)
	startIdx, goalIdx := 0, 1

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a, b := points[i], points[j]
			collides := false
			for _, obs := range obstacles {
				if segmentIntersectsPolygon(a, b, obs) {
					collides = true
					break
				}
			}
			if !collides {
				dist := math.Hypot(a.X-b.X, a.Y-b.Y)
				adj[i] = append(adj[i], Edge{To: j, Weight: dist})
				adj[j] = append(adj[j], Edge{To: i, Weight: dist})
			}
		}
	}
	return adj, startIdx, goalIdx
}

// priority queue for Dijkstra
type Item struct {
	node int
	dist float64
	idx  int
}
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].dist < pq[j].dist
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].idx = i
	pq[j].idx = j
}
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.idx = n
	*pq = append(*pq, item)
}
func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.idx = -1
	*pq = old[0 : n-1]
	return item
}

// dijkstra computes shortest distance from start to goal in graph adj.
func dijkstra(adj [][]Edge, start, goal int) float64 {
	n := len(adj)
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[start] = 0
	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &Item{node: start, dist: 0})
	visited := make([]bool, n)

	for pq.Len() > 0 {
		it := heap.Pop(pq).(*Item)
		u := it.node
		if visited[u] {
			continue
		}
		visited[u] = true
		if u == goal {
			return dist[u]
		}
		for _, e := range adj[u] {
			if dist[e.To] > dist[u]+e.Weight {
				dist[e.To] = dist[u] + e.Weight
				heap.Push(pq, &Item{node: e.To, dist: dist[e.To]})
			}
		}
	}
	return math.Inf(1)
}

// shortestPathLength returns the length of the shortest path from start to goal avoiding obstacles.
func shortestPathLength(start, goal Point, obstacles []Polygon) float64 {
	adj, sIdx, gIdx := buildVisibilityGraph(start, goal, obstacles)
	return dijkstra(adj, sIdx, gIdx)
}
