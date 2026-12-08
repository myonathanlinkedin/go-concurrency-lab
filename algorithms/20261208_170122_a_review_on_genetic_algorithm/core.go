package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Chromosome represents a binary genome.
type Chromosome []bool

// Individual holds a chromosome and its fitness value.
type Individual struct {
	Genome  Chromosome
	Fitness int
}

// GAParams encapsulates parameters of the genetic algorithm.
type GAParams struct {
	PopulationSize int
	ChromosomeLen  int
	Generations    int
	CrossoverRate  float64 // probability [0,1]
	MutationRate   float64 // probability per bit [0,1]
	TournamentSize int
	Seed           int64
}

// GA holds the state of the algorithm.
type GA struct {
	params     GAParams
	population []Individual
	rng        *rand.Rand
}

// NewGA creates a GA instance with a random initial population.
func NewGA(p GAParams) *GA {
	if p.Seed == 0 {
		p.Seed = time.Now().UnixNano()
	}
	r := rand.New(rand.NewSource(p.Seed))
	ga := &GA{
		params: p,
		rng:    r,
	}
	ga.initPopulation()
	return ga
}

// initPopulation creates a random population and evaluates fitness.
func (g *GA) initPopulation() {
	size := g.params.PopulationSize
	lenChr := g.params.ChromosomeLen
	g.population = make([]Individual, size)
	for i := 0; i < size; i++ {
		genome := make(Chromosome, lenChr)
		for j := 0; j < lenChr; j++ {
			genome[j] = g.rng.Intn(2) == 1
		}
		fit := evaluateFitness(genome)
		g.population[i] = Individual{Genome: genome, Fitness: fit}
	}
}

// evaluateFitness counts the number of true bits (OneMax problem).
func evaluateFitness(chr Chromosome) int {
	sum := 0
	for _, b := range chr {
		if b {
			sum++
		}
	}
	return sum
}

// Run executes the GA for the configured number of generations.
func (g *GA) Run() Individual {
	best := g.bestIndividual()
	for gen := 0; gen < g.params.Generations; gen++ {
		newPop := make([]Individual, 0, g.params.PopulationSize)
		for len(newPop) < g.params.PopulationSize {
			// Selection
			parent1 := g.tournamentSelect()
			parent2 := g.tournamentSelect()
			// Crossover
			child1, child2 := parent1.Genome, parent2.Genome
			if g.rng.Float64() < g.params.CrossoverRate && len(child1) > 0 {
				c1, c2 := singlePointCrossover(child1, child2, g.rng)
				child1, child2 = c1, c2
			}
			// Mutation
			child1 = mutate(child1, g.params.MutationRate, g.rng)
			child2 = mutate(child2, g.params.MutationRate, g.rng)
			// Evaluate
			newPop = append(newPop,
				Individual{Genome: child1, Fitness: evaluateFitness(child1)},
				Individual{Genome: child2, Fitness: evaluateFitness(child2)},
			)
		}
		// Trim excess if population size is odd.
		if len(newPop) > g.params.PopulationSize {
			newPop = newPop[:g.params.PopulationSize]
		}
		g.population = newPop
		currBest := g.bestIndividual()
		if currBest.Fitness > best.Fitness {
			best = currBest
		}
	}
	return best
}

// tournamentSelect picks the best individual among k random candidates.
func (g *GA) tournamentSelect() Individual {
	k := g.params.TournamentSize
	if k <= 0 || k > len(g.population) {
		k = len(g.population)
	}
	best := g.population[g.rng.Intn(len(g.population))]
	for i := 1; i < k; i++ {
		candidate := g.population[g.rng.Intn(len(g.population))]
		if candidate.Fitness > best.Fitness {
			best = candidate
		}
	}
	return best
}

// bestIndividual returns the individual with highest fitness in the current population.
func (g *GA) bestIndividual() Individual {
	best := g.population[0]
	for _, ind := range g.population[1:] {
		if ind.Fitness > best.Fitness {
			best = ind
		}
	}
	return best
}

// singlePointCrossover exchanges tails of two parents at a random cut point.
func singlePointCrossover(p1, p2 Chromosome, r *rand.Rand) (Chromosome, Chromosome) {
	if len(p1) != len(p2) {
		panic("chromosome length mismatch")
	}
	if len(p1) == 0 {
		return p1, p2
	}
	point := r.Intn(len(p1)) // 0 <= point < len
	c1 := make(Chromosome, len(p1))
	c2 := make(Chromosome, len(p2))
	copy(c1[:point], p1[:point])
	copy(c1[point:], p2[point:])
	copy(c2[:point], p2[:point])
	copy(c2[point:], p1[point:])
	return c1, c2
}

// mutate flips each bit with probability mutationRate.
func mutate(chr Chromosome, mutationRate float64, r *rand.Rand) Chromosome {
	if mutationRate <= 0.0 {
		return chr
	}
	newChr := make(Chromosome, len(chr))
	for i, b := range chr {
		if r.Float64() < mutationRate {
			newChr[i] = !b
		} else {
			newChr[i] = b
		}
	}
	return newChr
}

// String representation for debugging.
func (ind Individual) String() string {
	return fmt.Sprintf("Fitness:%d Genome:%v", ind.Fitness, ind.Genome)
}
