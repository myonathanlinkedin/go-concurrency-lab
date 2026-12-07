package main

import "fmt"

func main() {
	// Test case 1: feasible minimal workers.
	tasks1 := []Task{{Work: 30}, {Work: 70}}
	cfg1 := Config{
		Deadline:        10.0,
		EnergyBudget:    1000.0,
		EnergyPerWorker: 1.0,
	}
	workers1 := ComputeOptimalWorkers(tasks1, cfg1)
	if workers1 != 10 {
		panic(fmt.Sprintf("assertion failed: expected 10 workers, got %d", workers1))
	}
	DebugPrint(tasks1, cfg1, workers1)

	// Test case 2: tighter energy budget but still feasible.
	cfg2 := Config{
		Deadline:        10.0,
		EnergyBudget:    150.0,
		EnergyPerWorker: 1.0,
	}
	workers2 := ComputeOptimalWorkers(tasks1, cfg2)
	if workers2 != 10 {
		panic(fmt.Sprintf("assertion failed: expected 10 workers under tighter budget, got %d", workers2))
	}
	DebugPrint(tasks1, cfg2, workers2)

	// Test case 3: impossible constraints.
	cfg3 := Config{
		Deadline:        5.0,
		EnergyBudget:    80.0,
		EnergyPerWorker: 1.0,
	}
	workers3 := ComputeOptimalWorkers(tasks1, cfg3)
	if workers3 != -1 {
		panic(fmt.Sprintf("assertion failed: expected -1 (infeasible), got %d", workers3))
	}
	// No debug print for infeasible case.

	// Test case 4: zero total work.
	tasks4 := []Task{{Work: 0}, {Work: 0}}
	cfg4 := Config{
		Deadline:        1.0,
		EnergyBudget:    10.0,
		EnergyPerWorker: 1.0,
	}
	workers4 := ComputeOptimalWorkers(tasks4, cfg4)
	if workers4 != 0 {
		panic(fmt.Sprintf("assertion failed: expected 0 workers for zero work, got %d", workers4))
	}
	DebugPrint(tasks4, cfg4, workers4)

	// Test case 5: single large task with generous deadline.
	tasks5 := []Task{{Work: 1000}}
	cfg5 := Config{
		Deadline:        1000.0,
		EnergyBudget:    2000.0,
		EnergyPerWorker: 0.5,
	}
	workers5 := ComputeOptimalWorkers(tasks5, cfg5)
	// With deadline 1000, one worker suffices (time = 1000, energy = 1*1000*0.5 = 500 <= 2000)
	if workers5 != 1 {
		panic(fmt.Sprintf("assertion failed: expected 1 worker, got %d", workers5))
	}
	DebugPrint(tasks5, cfg5, workers5)

	fmt.Println("All assertions passed.")
}
