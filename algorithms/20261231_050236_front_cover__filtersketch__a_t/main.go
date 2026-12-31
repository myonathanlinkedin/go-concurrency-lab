package main

import (
	"fmt"
	"math"
)

func approxEqual(a, b, eps float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	if diff <= eps {
		return true
	}
	// relative tolerance
	if b != 0 {
		return diff/math.Abs(b) <= eps
	}
	return false
}

// exactEntropy computes the Shannon entropy (base‑2) of the distribution
// represented by the map item->count.
func exactEntropy(dist map[string]uint64) float64 {
	var total uint64
	for _, c := range dist {
		total += c
	}
	if total == 0 {
		return 0.0
	}
	var ent float64
	N := float64(total)
	for _, c := range dist {
		p := float64(c) / N
		ent -= p * math.Log2(p)
	}
	return ent
}

func main() {
	// Test 1: Empty sketch – entropy should be zero.
	fs0 := NewFilterSketch(4, 3, 64)
	if fs0.EstimateEntropy() != 0.0 {
		panic("empty sketch entropy not zero")
	}

	// Test 2: Single item repeated many times – entropy zero.
	fs1 := NewFilterSketch(2, 2, 32)
	for i := 0; i < 1000; i++ {
		fs1.Add([]byte("only"))
	}
	if fs1.EstimateEntropy() != 0.0 {
		panic("single‑item entropy not zero")
	}

	// Test 3: Known distribution.
	dist := map[string]uint64{
		"a": 50,
		"b": 30,
		"c": 20,
	}
	fs2 := NewFilterSketch(2, 4, 128) // small filter to force some items into sketch
	for item, cnt := range dist {
		for i := uint64(0); i < cnt; i++ {
			fs2.Add([]byte(item))
		}
	}
	est := fs2.EstimateEntropy()
	exact := exactEntropy(dist)
	if !approxEqual(est, exact, 0.15) { // tolerance 0.15 bits
		panic(fmt.Sprintf("entropy estimate out of tolerance: got %f, want %f", est, exact))
	}

	// Test 4: Serialization round‑trip.
	ser := fs2.Serialize()
	fsCopy := Deserialize(ser)
	if fsCopy.totalCount != fs2.totalCount {
		panic("deserialized totalCount mismatch")
	}
	if fsCopy.EstimateEntropy() != fs2.EstimateEntropy() {
		panic("deserialized entropy mismatch")
	}

	// Test 5: Stress test with many distinct items.
	fs3 := NewFilterSketch(8, 5, 256)
	const distinct = 1000
	for i := 0; i < distinct; i++ {
		key := fmt.Sprintf("key-%d", i)
		fs3.Add([]byte(key))
	}
	// Entropy of uniform distribution over distinct items should be close to log2(distinct).
	expected := math.Log2(float64(distinct))
	est3 := fs3.EstimateEntropy()
	if !approxEqual(est3, expected, 0.3) {
		panic(fmt.Sprintf("uniform entropy estimate off: got %f, want %f", est3, expected))
	}

	// All assertions passed.
	fmt.Println("All FilterSketch tests passed.")
}
