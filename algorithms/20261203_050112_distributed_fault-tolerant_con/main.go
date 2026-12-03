package main

import (
	"fmt"
	"math"
)

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func testNoFaults() {
	agents := []Agent{
		{ID: 0, Value: 1.0},
		{ID: 1, Value: 3.0},
		{ID: 2, Value: 5.0},
		{ID: 3, Value: 7.0},
	}
	expected := 4.0 // average of initial values
	RunConsensus(agents, 0, 10, nil)
	for _, a := range agents {
		if !approxEqual(a.Value, expected, 1e-6) {
			panic(fmt.Sprintf("testNoFaults failed: agent %d value %f not close to %f", a.ID, a.Value, expected))
		}
	}
	fmt.Println("testNoFaults passed")
}

func testWithFaults() {
	// 7 agents, tolerate f=2 (7 > 3*2)
	agents := []Agent{
		{ID: 0, Value: 10.0},
		{ID: 1, Value: 12.0},
		{ID: 2, Value: 11.0},
		{ID: 3, Value: 13.0},
		{ID: 4, Value: 9.0},
		{ID: 5, Value: 0.0}, // faulty placeholder
		{ID: 6, Value: 0.0}, // faulty placeholder
	}
	// Faulty agents broadcast extreme values each round.
	faulty := func(id int, round int) float64 {
		if id%2 == 0 {
			return -1e9 // very low
		}
		return 1e9 // very high
	}
	RunConsensus(agents, 2, 15, faulty)
	// Expected consensus among non‑faulty agents: average of their initial values.
	expected := 11.0
	eps := 1e-3
	for _, a := range agents[:5] {
		if !approxEqual(a.Value, expected, eps) {
			panic(fmt.Sprintf("testWithFaults failed: agent %d value %f not close to %f", a.ID, a.Value, expected))
		}
	}
	fmt.Println("testWithFaults passed")
}

func testInvalidParameters() {
	defer func() {
		if r := recover(); r == nil {
			panic("testInvalidParameters failed: expected panic")
		} else {
			fmt.Println("testInvalidParameters passed")
		}
	}()
	agents := []Agent{
		{ID: 0, Value: 1},
		{ID: 1, Value: 2},
		{ID: 2, Value: 3},
	}
	// n=3, f=1 violates n > 3f.
	RunConsensus(agents, 1, 5, nil)
}

func main() {
	testNoFaults()
	testWithFaults()
	testInvalidParameters()
	fmt.Println("All tests passed")
}
