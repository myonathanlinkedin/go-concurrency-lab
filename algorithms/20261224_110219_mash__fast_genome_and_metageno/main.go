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

func testMinHashSketch() {
	seq := "ACGTACGTACGT"
	k := 3
	sz := 5
	sketch := MinHashSketch(seq, k, sz)
	assert(len(sketch) == sz, "sketch size")
	// Determinism check
	sketch2 := MinHashSketch(seq, k, sz)
	for i := range sketch {
		assert(sketch[i] == sketch2[i], "deterministic sketch")
	}
	// Edge cases
	empty := MinHashSketch("", k, sz)
	assert(len(empty) == 0, "empty sequence")
	largeK := MinHashSketch(seq, 20, sz)
	assert(len(largeK) == 0, "k larger than sequence")
}

func testJaccardAndDistance() {
	seqA := "ACGTACGTACGT"
	seqB := "ACGTACGTGGGG"
	k := 4
	sz := 100

	skA := MinHashSketch(seqA, k, sz)
	skB := MinHashSketch(seqB, k, sz)

	j := Jaccard(skA, skB)
	assert(j > 0.0 && j <= 1.0, "valid jaccard")
	dist := MashDistance(j, k)
	assert(!math.IsInf(dist, 0), "finite distance")
	// Identical sequences => distance 0
	skA2 := MinHashSketch(seqA, k, sz)
	jSelf := Jaccard(skA, skA2)
	assert(math.Abs(jSelf-1.0) < 1e-12, "self jaccard 1")
	distSelf := MashDistance(jSelf, k)
	assert(math.Abs(distSelf) < 1e-12, "self distance 0")
	// Completely different sequences => distance > 0
	seqC := "TTTTTTTTTTTT"
	skC := MinHashSketch(seqC, k, sz)
	jDiff := Jaccard(skA, skC)
	assert(jDiff < 0.1, "low jaccard for different")
	distDiff := MashDistance(jDiff, k)
	assert(distDiff > 0.0, "positive distance for different")
	_ = jSelf
	_ = distSelf
	_ = jDiff
	_ = distDiff
}

func main() {
	fmt.Println("Running Mash MinHash tests...")
	testMinHashSketch()
	testJaccardAndDistance()
	fmt.Println("All tests passed.")
}
