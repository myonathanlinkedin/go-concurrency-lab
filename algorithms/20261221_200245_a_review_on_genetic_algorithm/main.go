package main

import (
	"fmt"
)

func main() {
	// Define deterministic parameters.
	params := GAParams{
		PopulationSize: 50,
		GeneLength:     32,
		CrossoverRate:  0.7,
		MutationRate:   0.01,
		MaxGenerations: 200,
		Seed:           42,
	}

	// Run the genetic algorithm.
	finalPop := RunGA(params)

	// Assertion 1: Best fitness must be maximal (i.e., all bits set) after enough generations.
	if finalPop.Fitnesses[finalPop.BestIdx] != params.GeneLength {
		panic(fmt.Sprintf("assertion failed: expected optimal fitness %d, got %d",
			params.GeneLength, finalPop.Fitnesses[finalPop.BestIdx]))
	}

	// Assertion 2: Verify that the best chromosome indeed has all bits set.
	best := finalPop.Best()
	expectedGenes := uint64(0)
	if params.GeneLength == 64 {
		expectedGenes = ^uint64(0)
	} else {
		expectedGenes = (1 << params.GeneLength) - 1
	}
	if best.Genes != expectedGenes {
		panic(fmt.Sprintf("assertion failed: expected genes 0x%X, got 0x%X", expectedGenes, best.Genes))
	}

	// Edge‑case test: zero mutation rate should still converge given enough generations.
	edgeParams := GAParams{
		PopulationSize: 30,
		GeneLength:     16,
		CrossoverRate:  0.9,
		MutationRate:   0.0,
		MaxGenerations: 500,
		Seed:           7,
	}
	edgePop := RunGA(edgeParams)
	if edgePop.Fitnesses[edgePop.BestIdx] != edgeParams.GeneLength {
		panic(fmt.Sprintf("edge case failed: expected optimal fitness %d, got %d",
			edgeParams.GeneLength, edgePop.Fitnesses[edgePop.BestIdx]))
	}

	// Demonstration output (not required for correctness but useful for manual inspection).
	fmt.Printf("GA succeeded. Best fitness: %d / %d\n", finalPop.Fitnesses[finalPop.BestIdx], params.GeneLength)
	fmt.Printf("Best chromosome (hex): 0x%X\n", finalPop.Best().Genes)
}
