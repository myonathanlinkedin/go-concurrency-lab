package main

import (
	"fmt"
)

func main() {
	// Test 1: Basic convergence on OneMax with deterministic seed.
	params := GAParams{
		PopulationSize: 30,
		ChromosomeLen:  20,
		Generations:    100,
		CrossoverRate:  0.7,
		MutationRate:   0.01,
		TournamentSize: 3,
		Seed:           42,
	}
	ga := NewGA(params)
	best := ga.Run()
	if best.Fitness != params.ChromosomeLen {
		panic(fmt.Sprintf("Test1 failed: expected fitness %d, got %d", params.ChromosomeLen, best.Fitness))
	}
	fmt.Println("Test1 passed:", best)

	// Test 2: Zero mutation rate should still converge given enough generations.
	params2 := GAParams{
		PopulationSize: 50,
		ChromosomeLen:  15,
		Generations:    200,
		CrossoverRate:  0.9,
		MutationRate:   0.0,
		TournamentSize: 5,
		Seed:           7,
	}
	ga2 := NewGA(params2)
	best2 := ga2.Run()
	if best2.Fitness != params2.ChromosomeLen {
		panic(fmt.Sprintf("Test2 failed: expected fitness %d, got %d", params2.ChromosomeLen, best2.Fitness))
	}
	fmt.Println("Test2 passed:", best2)

	// Test 3: Edge case – chromosome length zero.
	params3 := GAParams{
		PopulationSize: 10,
		ChromosomeLen:  0,
		Generations:    10,
		CrossoverRate:  0.5,
		MutationRate:   0.5,
		TournamentSize: 2,
		Seed:           123,
	}
	ga3 := NewGA(params3)
	best3 := ga3.Run()
	if best3.Fitness != 0 {
		panic(fmt.Sprintf("Test3 failed: expected fitness 0, got %d", best3.Fitness))
	}
	fmt.Println("Test3 passed:", best3)

	// Test 4: Verify that tournament selection respects tournament size.
	params4 := GAParams{
		PopulationSize: 5,
		ChromosomeLen:  5,
		Generations:    1,
		CrossoverRate:  0.0,
		MutationRate:   0.0,
		TournamentSize: 5,
		Seed:           99,
	}
	ga4 := NewGA(params4)
	// Force known fitness values.
	for i := range ga4.population {
		ga4.population[i].Fitness = i // increasing fitness
	}
	selected := ga4.tournamentSelect()
	if selected.Fitness != 4 {
		panic(fmt.Sprintf("Test4 failed: expected selected fitness 4, got %d", selected.Fitness))
	}
	fmt.Println("Test4 passed:", selected)

	// All tests passed.
	fmt.Println("All GA tests passed successfully.")
}
