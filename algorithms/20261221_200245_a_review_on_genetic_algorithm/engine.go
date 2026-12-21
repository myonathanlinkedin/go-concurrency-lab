package main

import (
	"math/rand"
)

// InitializePopulation creates a random initial population using the provided parameters.
func InitializePopulation(params GAParams) Population {
	pop := NewPopulation(params.PopulationSize)
	rng := rand.New(rand.NewSource(params.Seed))
	for i := 0; i < params.PopulationSize; i++ {
		var genes uint64
		if params.GeneLength >= 64 {
			genes = rng.Uint64()
		} else {
			genes = rng.Uint64() & ((1 << params.GeneLength) - 1)
		}
		pop.Individuals[i] = Chromosome{Genes: genes}
	}
	pop.UpdateFitness(params.GeneLength)
	return pop
}

// tournamentSelect picks one parent via tournament selection.
func tournamentSelect(pop Population, tournamentSize int, rng *rand.Rand) Chromosome {
	bestIdx := rng.Intn(len(pop.Individuals))
	bestFit := pop.Fitnesses[bestIdx]
	for i := 1; i < tournamentSize; i++ {
		idx := rng.Intn(len(pop.Individuals))
		if pop.Fitnesses[idx] > bestFit {
			bestIdx = idx
			bestFit = pop.Fitnesses[idx]
		}
	}
	return pop.Individuals[bestIdx].Clone()
}

// singlePointCrossover performs a single‑point crossover between two parents.
func singlePointCrossover(p1, p2 Chromosome, geneLength int, rng *rand.Rand) (Chromosome, Chromosome) {
	if geneLength == 0 {
		return p1.Clone(), p2.Clone()
	}
	// Choose crossover point in [1, geneLength-1]; if geneLength==1 no crossover.
	if geneLength == 1 {
		return p1.Clone(), p2.Clone()
	}
	point := rng.Intn(geneLength-1) + 1 // ensure at least one gene from each side
	var mask uint64
	if point == 64 {
		mask = ^uint64(0)
	} else {
		mask = (1 << point) - 1
	}
	offspring1 := Chromosome{Genes: (p1.Genes & mask) | (p2.Genes & ^mask)}
	offspring2 := Chromosome{Genes: (p2.Genes & mask) | (p1.Genes & ^mask)}
	return offspring1, offspring2
}

// mutate flips each gene with probability MutationRate.
func mutate(ch Chromosome, params GAParams, rng *rand.Rand) Chromosome {
	if params.MutationRate <= 0.0 {
		return ch
	}
	for i := 0; i < params.GeneLength; i++ {
		if rng.Float64() < params.MutationRate {
			ch.Genes ^= 1 << i
		}
	}
	// Mask out any bits beyond geneLength to keep representation clean.
	if params.GeneLength < 64 {
		mask := uint64((1 << params.GeneLength) - 1)
		ch.Genes &= mask
	}
	return ch
}

// NextGeneration produces the next population using selection, crossover, and mutation.
func NextGeneration(current Population, params GAParams, rng *rand.Rand) Population {
	newPop := NewPopulation(params.PopulationSize)
	// Elitism: copy the best individual unchanged.
	newPop.Individuals[0] = current.Best().Clone()
	newPop.Fitnesses[0] = current.Fitnesses[current.BestIdx]

	// Fill the rest of the population.
	idx := 1
	for idx < params.PopulationSize {
		// Parent selection.
		parent1 := tournamentSelect(current, 3, rng)
		parent2 := tournamentSelect(current, 3, rng)

		// Crossover.
		var child1, child2 Chromosome
		if rng.Float64() < params.CrossoverRate {
			child1, child2 = singlePointCrossover(parent1, parent2, params.GeneLength, rng)
		} else {
			child1, child2 = parent1.Clone(), parent2.Clone()
		}

		// Mutation.
		child1 = mutate(child1, params, rng)
		child2 = mutate(child2, params, rng)

		// Insert children.
		newPop.Individuals[idx] = child1
		newPop.Fitnesses[idx] = child1.Fitness(params.GeneLength)
		idx++
		if idx < params.PopulationSize {
			newPop.Individuals[idx] = child2
			newPop.Fitnesses[idx] = child2.Fitness(params.GeneLength)
			idx++
		}
	}
	// Re‑evaluate best index.
	newPop.UpdateFitness(params.GeneLength)
	return newPop
}

// RunGA executes the genetic algorithm and returns the final population.
func RunGA(params GAParams) Population {
	rng := rand.New(rand.NewSource(params.Seed))
	pop := InitializePopulation(params)
	for gen := 0; gen < params.MaxGenerations; gen++ {
		if pop.Fitnesses[pop.BestIdx] == params.GeneLength {
			// Optimal solution reached; early exit.
			break
		}
		pop = NextGeneration(pop, params, rng)
	}
	return pop
}
