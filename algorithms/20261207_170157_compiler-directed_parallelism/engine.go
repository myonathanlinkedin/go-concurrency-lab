package main

import "fmt"

// ComputeOptimalWorkers determines the minimal number of workers required to
// execute the given tasks within the specified deadline and energy budget.
// It returns -1 if no feasible number of workers exists.
//
// The model assumes perfect linear speedup: execution time = totalWork / workers.
// Energy consumption = workers * executionTime * EnergyPerWorker.
func ComputeOptimalWorkers(tasks []Task, cfg Config) int {
	if cfg.Deadline <= 0 {
		panic("deadline must be positive")
	}
	if cfg.EnergyPerWorker <= 0 {
		panic("energy per worker must be positive")
	}
	// Sum total work.
	var totalWork float64
	for _, t := range tasks {
		if t.Work < 0 {
			panic("task work must be non‑negative")
		}
		totalWork += t.Work
	}
	// No work to do: zero workers needed.
	if totalWork == 0 {
		return 0
	}
	// Upper bound for search: using one worker per unit of work (worst case).
	// This bound is safe because more workers than totalWork cannot improve time
	// beyond zero and would only increase energy.
	maxWorkers := int(totalWork) + 1
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	optimal := -1
	for w := 1; w <= maxWorkers; w++ {
		workers := float64(w)
		execTime := totalWork / workers
		if execTime > cfg.Deadline {
			// Time constraint violated; need more workers.
			continue
		}
		energy := workers * execTime * cfg.EnergyPerWorker
		if energy > cfg.EnergyBudget {
			// Energy constraint violated; need fewer workers (but that would increase time).
			// Since energy grows linearly with workers for fixed totalWork,
			// increasing workers only raises energy, so break.
			continue
		}
		optimal = w
		break // minimal w found
	}
	return optimal
}

// DebugPrint prints a human‑readable summary of the computation.
// This function is not used by the core algorithm but aids manual inspection.
func DebugPrint(tasks []Task, cfg Config, workers int) {
	var totalWork float64
	for _, t := range tasks {
		totalWork += t.Work
	}
	if workers == 0 {
		fmt.Printf("No work to process.\n")
		return
	}
	execTime := totalWork / float64(workers)
	energy := float64(workers) * execTime * cfg.EnergyPerWorker
	fmt.Printf("Workers: %d, ExecTime: %.4f, Energy: %.4f\n", workers, execTime, energy)
}
