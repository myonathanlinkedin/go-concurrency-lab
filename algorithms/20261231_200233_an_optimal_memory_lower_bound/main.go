package main

import (
	"fmt"
	"math/rand"
)

func testNoNoise() {
	const n = 32
	const samples = 200 // > n to ensure full rank
	secret := randomBinaryVector(n)
	samplesSet := GenerateSamples(secret, samples, 0.0)
	recovered := SolveParity(samplesSet, n)
	// Verify exact equality.
	for i := 0; i < n; i++ {
		if secret[i] != recovered[i] {
			panic(fmt.Sprintf("NoNoise: mismatch at index %d: got %d want %d", i, recovered[i], secret[i]))
		}
	}
	// Additional verification via VerifySolution (tolerance 1.0).
	_ = VerifySolution(samplesSet, recovered, 1.0)
	fmt.Println("testNoNoise passed")
}

func testSmallNoise() {
	const n = 24
	const samples = 500
	const noise = 0.1 // 10% noise
	secret := randomBinaryVector(n)
	samplesSet := GenerateSamples(secret, samples, noise)
	recovered := SolveParity(samplesSet, n)
	// With noise, we cannot expect perfect recovery, but the fraction of satisfied equations
	// should be close to 1-noise.
	fraction := VerifySolution(samplesSet, recovered, 1.0-noise*0.5)
	if fraction < 1.0-noise*0.5 {
		panic(fmt.Sprintf("SmallNoise: low agreement fraction %f", fraction))
	}
	fmt.Println("testSmallNoise passed with agreement", fraction)
}

// randomBinaryVector returns a random vector of length n with entries 0/1.
func randomBinaryVector(n int) []uint8 {
	vec := make([]uint8, n)
	for i := 0; i < n; i++ {
		vec[i] = uint8(rand.Intn(2))
	}
	return vec
}

func main() {
	// Seed the global RNG for reproducibility across runs.
	rand.Seed(42)
	testNoNoise()
	testSmallNoise()
	fmt.Println("All tests passed")
}
