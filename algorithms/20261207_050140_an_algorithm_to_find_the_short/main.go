package main

import (
	"fmt"
	"math"
)

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func testNoObstacles() {
	start := Point{0, 0}
	goal := Point{3, 4}
	obstacles := []Polygon{}
	dist := shortestPathLength(start, goal, obstacles)
	if !approxEqual(dist, 5.0, 1e-9) {
		panic(fmt.Sprintf("testNoObstacles failed: got %v, want 5.0", dist))
	}
}

func testSingleObstacle() {
	start := Point{0, 0}
	goal := Point{2, 2}
	obstacle := Polygon{Vertices: []Point{
		{0.5, 0.5},
		{1.5, 0.5},
		{1.5, 1.5},
		{0.5, 1.5},
	}}
	obstacles := []Polygon{obstacle}
	dist := shortestPathLength(start, goal, obstacles)
	expected := 0.7071067811865475 + 1.0 + 1.5811388300841898 // ~3.2882456
	if !approxEqual(dist, expected, 1e-6) {
		panic(fmt.Sprintf("testSingleObstacle failed: got %v, want %v", dist, expected))
	}
}

func testStartEqualsGoal() {
	start := Point{1, 1}
	goal := Point{1, 1}
	obstacles := []Polygon{}
	dist := shortestPathLength(start, goal, obstacles)
	if !approxEqual(dist, 0.0, 1e-9) {
		panic(fmt.Sprintf("testStartEqualsGoal failed: got %v, want 0.0", dist))
	}
}

func testUnreachable() {
	start := Point{0, 0}
	goal := Point{2, 0}
	obstacle := Polygon{Vertices: []Point{
		{0.5, -1},
		{1.5, -1},
		{1.5, 1},
		{0.5, 1},
	}}
	obstacles := []Polygon{obstacle}
	dist := shortestPathLength(start, goal, obstacles)
	if !math.IsInf(dist, 1) {
		panic(fmt.Sprintf("testUnreachable failed: got %v, want +Inf", dist))
	}
}

func main() {
	testNoObstacles()
	testSingleObstacle()
	testStartEqualsGoal()
	testUnreachable()
	fmt.Println("All tests passed.")
}
