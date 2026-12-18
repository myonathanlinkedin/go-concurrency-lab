package main

import (
	"fmt"
	"math"
)

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func main() {
	// Test 1: identical sequences should yield distance 0.
	seq1 := "ACGTACGTACGTACGTACGTACGTACGTACGT"
	dist, jacc, err := MashDistance(seq1, seq1, 5, 100)
	_ = jacc // silence unused warning if not used later
	_ = err
	assert(err == nil, "identical sequences error")
	assert(approxEqual(dist, 0.0, 1e-9), fmt.Sprintf("distance not zero: %f", dist))

	// Test 2: reverse complement of a sequence should also yield distance 0.
	revComp := reverseComplement(seq1)
	dist2, jacc2, err2 := MashDistance(seq1, revComp, 5, 100)
	_ = jacc2
	_ = err2
	assert(err2 == nil, "reverse complement error")
	assert(approxEqual(dist2, 0.0, 1e-9), fmt.Sprintf("revcomp distance not zero: %f", dist2))

	// Test 3: different sequences should yield positive distance and Jaccard < 1.
	seqA := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	seqB := "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"
	dist3, jacc3, err3 := MashDistance(seqA, seqB, 5, 100)
	_ = err3
	assert(err3 == nil, "different sequences error")
	assert(dist3 > 0, fmt.Sprintf("distance not positive: %f", dist3))
	assert(jacc3 < 1.0, fmt.Sprintf("jaccard not less than 1: %f", jacc3))

	// Test 4: sketch serialization round‑trip.
	sketch, err4 := MinHash(seq1, 5, 50)
	_ = err4
	encoded := EncodeSketch(sketch)
	decoded, err5 := DecodeSketch(encoded)
	_ = err5
	assert(err5 == nil, "decode error")
	assert(len(decoded) == len(sketch), "decoded length mismatch")
	for i := range sketch {
		assert(sketch[i] == decoded[i], fmt.Sprintf("sketch element mismatch at %d", i))
	}

	// Test 5: Jaccard estimate edge cases.
	// Identical sketches.
	jSame, err6 := JaccardEstimate(sketch, sketch)
	_ = err6
	assert(err6 == nil, "jaccard identical error")
	assert(approxEqual(jSame, 1.0, 1e-9), fmt.Sprintf("jaccard identical not 1: %f", jSame))

	// Disjoint sketches (force by using two non‑overlapping sequences).
	sketchA, _ := MinHash(seqA, 5, 30)
	sketchB, _ := MinHash(seqB, 5, 30)
	jDis, err7 := JaccardEstimate(sketchA, sketchB)
	_ = err7
	assert(err7 == nil, "jaccard disjoint error")
	assert(approxEqual(jDis, 0.0, 1e-9), fmt.Sprintf("jaccard disjoint not 0: %f", jDis))

	fmt.Println("All tests passed.")
}
