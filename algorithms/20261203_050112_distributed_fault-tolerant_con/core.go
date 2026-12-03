package main

import (
	"sort"
)

type Agent struct {
	ID    int
	Value float64
}

// FaultyFunc returns the value a faulty agent broadcasts at a given round.
type FaultyFunc func(id int, round int) float64

// RunConsensus executes the Mean‑Subsequence‑Reduced (MSR) consensus algorithm.
// agents: slice of agents (their initial values). The slice is modified in place.
// f: maximum number of Byzantine faulty agents tolerated (must satisfy len(agents) > 3*f).
// rounds: number of synchronous rounds to execute.
// faulty: optional function providing faulty broadcast values; if nil, no faulty behavior.
func RunConsensus(agents []Agent, f int, rounds int, faulty FaultyFunc) []Agent {
	n := len(agents)
	if n <= 3*f {
		panic("insufficient agents for given fault tolerance")
	}
	// Assume the last f agents are faulty.
	faultyIDs := make(map[int]bool)
	for i := n - f; i < n; i++ {
		faultyIDs[i] = true
	}
	// Current values.
	values := make([]float64, n)
	for i, a := range agents {
		values[i] = a.Value
	}
	for r := 0; r < rounds; r++ {
		newVals := make([]float64, n)
		for i := 0; i < n; i++ {
			// Collect broadcasts from all agents.
			collected := make([]float64, n)
			for j := 0; j < n; j++ {
				if faulty != nil && faultyIDs[j] {
					collected[j] = faulty(j, r)
				} else {
					collected[j] = values[j]
				}
			}
			// Sort and discard extremes.
			sort.Float64s(collected)
			low := f
			high := n - f
			if low > high {
				low = high
			}
			sum := 0.0
			cnt := 0
			for k := low; k < high; k++ {
				sum += collected[k]
				cnt++
			}
			if cnt == 0 {
				newVals[i] = values[i]
			} else {
				newVals[i] = sum / float64(cnt)
			}
		}
		copy(values, newVals)
	}
	// Write back final values.
	for i := range agents {
		agents[i].Value = values[i]
	}
	return agents
}
