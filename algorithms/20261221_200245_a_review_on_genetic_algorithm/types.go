package main

import (
	"math/bits"
)

// Chromosome represents a candidate solution encoded as a fixed‑length bitstring.
type Chromosome struct {
	Genes uint64 // supports up to 64 genes; each bit is a gene (0 or 1)
}

// Fitness returns the number of 1‑bits in the chromosome.
// This simple fitness function is maximized when all bits are 1.
func (c Chromosome) Fitness(geneLength int) int {
	// Mask out bits beyond geneLength to avoid counting stray bits.
	if geneLength < 64 {
		mask := uint64((1 << geneLength) - 1)
		return bits.OnesCount64(c.Genes & mask)
	}
	return bits.OnesCount64(c.Genes)
}

// Clone creates a deep copy of the chromosome.
func (c Chromosome) Clone() Chromosome {
	return Chromosome{Genes: c.Genes}
}

// GAParams holds configuration parameters for the genetic algorithm.
type GAParams struct {
	PopulationSize int
	GeneLength     int
	CrossoverRate  float64 // probability of performing crossover per pair
	MutationRate   float64 // probability of flipping each gene
	MaxGenerations int
	Seed           int64 // deterministic seed for reproducibility
}

// Population groups a slice of chromosomes together with cached fitness values.
type Population struct {
	Individuals []Chromosome
	Fitnesses   []int // parallel slice storing fitness of each individual
	BestIdx     int   // index of the current best individual
}

// NewPopulation allocates a population with the given size.
func NewPopulation(size int) Population {
	return Population{
		Individuals: make([]Chromosome, size),
		Fitnesses:   make([]int, size),
		BestIdx:     -1,
	}
}

// UpdateFitness recomputes fitness for all individuals and tracks the best.
func (p *Population) UpdateFitness(geneLength int) {
	bestFitness := -1
	bestIdx := -1
	for i, ind := range p.Individuals {
		f := ind.Fitness(geneLength)
		p.Fitnesses[i] = f
		if f > bestFitness {
			bestFitness = f
			bestIdx = i
		}
	}
	p.BestIdx = bestIdx
}

// Best returns the chromosome with the highest fitness.
func (p *Population) Best() Chromosome {
	if p.BestIdx < 0 {
		return Chromosome{}
	}
	return p.Individuals[p.BestIdx]
}
