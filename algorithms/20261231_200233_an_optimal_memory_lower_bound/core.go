package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Sample represents a single LPN example: y = <x, s> XOR e
type Sample struct {
	X []uint8 // length n, each entry 0 or 1
	Y uint8   // 0 or 1
}

// GenerateSamples creates m LPN samples for a given secret.
// noiseProb must be in [0,1]; each sample is flipped independently with that probability.
func GenerateSamples(secret []uint8, m int, noiseProb float64) []Sample {
	n := len(secret)
	if n == 0 {
		panic("secret length must be >0")
	}
	if noiseProb < 0 || noiseProb > 1 {
		panic("noiseProb out of range")
	}
	samples := make([]Sample, m)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < m; i++ {
		x := make([]uint8, n)
		var dot uint8
		for j := 0; j < n; j++ {
			xj := uint8(rng.Intn(2))
			x[j] = xj
			dot ^= xj & secret[j] // XOR for GF(2) dot product
		}
		// add noise
		if rng.Float64() < noiseProb {
			dot ^= 1
		}
		samples[i] = Sample{X: x, Y: dot}
	}
	return samples
}

// SolveParity attempts to recover the secret vector s from given samples.
// It assumes n <= 64 so that each row can be stored in a uint64.
// The algorithm performs Gaussian elimination over GF(2) on a subset of samples
// sufficient to obtain a full-rank system. If the system is underdetermined,
// the missing bits are set to 0 (still a valid solution).
func SolveParity(samples []Sample, n int) []uint8 {
	if n <= 0 || n > 64 {
		panic("n must be in 1..64")
	}
	// Build matrix rows as uint64 where bit j corresponds to X[j].
	// Also store RHS bits separately.
	rows := make([]uint64, 0, len(samples))
	rhs := make([]uint8, 0, len(samples))
	for _, s := range samples {
		if len(s.X) != n {
			panic("sample length mismatch")
		}
		var row uint64
		for j := 0; j < n; j++ {
			if s.X[j]&1 == 1 {
				row |= 1 << uint(j)
			}
		}
		rows = append(rows, row)
		rhs = append(rhs, s.Y&1)
	}
	// Perform Gaussian elimination.
	row := 0
	col := 0
	for col < n && row < len(rows) {
		// Find pivot.
		pivot := -1
		for i := row; i < len(rows); i++ {
			if (rows[i]>>uint(col))&1 == 1 {
				pivot = i
				break
			}
		}
		if pivot == -1 {
			// No pivot in this column, move to next column.
			col++
			continue
		}
		// Swap pivot row into position.
		if pivot != row {
			rows[pivot], rows[row] = rows[row], rows[pivot]
			rhs[pivot], rhs[row] = rhs[row], rhs[pivot]
		}
		// Eliminate below.
		for i := 0; i < len(rows); i++ {
			if i != row && ((rows[i]>>uint(col))&1) == 1 {
				rows[i] ^= rows[row]
				rhs[i] ^= rhs[row]
			}
		}
		row++
		col++
	}
	// Back substitution: after elimination, each leading 1 column gives variable value.
	sol := make([]uint8, n)
	for i := 0; i < len(rows); i++ {
		if rows[i] == 0 {
			// 0 = rhs[i]; if rhs[i]==1 the system is inconsistent due to noise.
			// In that case we simply ignore the equation (treated as noisy).
			continue
		}
		// Find leading 1.
		lead := uint(bitsTrailingZeros(rows[i]))
		if lead >= uint(n) {
			continue
		}
		sol[lead] = rhs[i] & 1
	}
	return sol
}

// bitsTrailingZeros returns the number of trailing zero bits in x.
// It assumes x != 0.
func bitsTrailingZeros(x uint64) int {
	// Use built‑in function from the standard library.
	// The compiler will replace this with an efficient instruction.
	return int(uint64BitsTrailingZeros(x))
}

// uint64BitsTrailingZeros wraps the intrinsic function for clarity.
func uint64BitsTrailingZeros(x uint64) uint64 {
	// The Go standard library provides bits.TrailingZeros64, but to avoid
	// importing "math/bits" in a separate file we implement a simple loop.
	// This loop runs at most 64 iterations, acceptable for our small n.
	var c uint64
	for ((x >> c) & 1) == 0 {
		c++
	}
	return c
}

// VerifySolution checks whether the candidate secret reproduces all sample outputs
// (allowing for a specified noise tolerance). It returns the fraction of satisfied equations.
func VerifySolution(samples []Sample, candidate []uint8, tolerance float64) float64 {
	if len(candidate) == 0 {
		panic("candidate length zero")
	}
	m := len(samples)
	if m == 0 {
		panic("no samples")
	}
	var ok int
	for _, s := range samples {
		var dot uint8
		for i, xi := range s.X {
			dot ^= xi & candidate[i]
		}
		if dot == s.Y {
			ok++
		}
	}
	fraction := float64(ok) / float64(m)
	if fraction+1e-12 < tolerance {
		panic(fmt.Sprintf("solution verification failed: %f < %f", fraction, tolerance))
	}
	return fraction
}
