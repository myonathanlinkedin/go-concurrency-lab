package main

import (
	"container/heap"
	"hash/fnv"
	"math"
	"sort"
)

// maxHeap implements a max-heap for uint64 values.
type maxHeap []uint64

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] } // reverse for max-heap
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxHeap) Push(x interface{}) {
	*h = append(*h, x.(uint64))
}

func (h *maxHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// hashKmer returns a 64‑bit FNV‑1a hash of the provided k‑mer string.
func hashKmer(kmer string) uint64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(kmer))
	return hasher.Sum64()
}

// MinHashSketch computes a sketch of the smallest `sketchSize` hash values
// obtained from all k‑mers of `seq`. The returned slice is sorted in ascending order.
func MinHashSketch(seq string, k int, sketchSize int) []uint64 {
	if k <= 0 || sketchSize <= 0 || len(seq) < k {
		return []uint64{}
	}
	h := &maxHeap{}
	heap.Init(h)

	// Rolling over the sequence to extract k‑mers.
	for i := 0; i <= len(seq)-k; i++ {
		kmer := seq[i : i+k]
		hv := hashKmer(kmer)

		if h.Len() < sketchSize {
			heap.Push(h, hv)
		} else if hv < (*h)[0] { // compare with max (root)
			heap.Pop(h)
			heap.Push(h, hv)
		}
	}
	// Transfer heap contents to slice.
	sketch := make([]uint64, h.Len())
	for i := len(sketch) - 1; i >= 0; i-- {
		sketch[i] = heap.Pop(h).(uint64)
	}
	sort.Slice(sketch, func(i, j int) bool { return sketch[i] < sketch[j] })
	return sketch
}

// Jaccard computes the Jaccard index between two sketches.
// Both sketches must be sorted; the function works even if lengths differ.
func Jaccard(a, b []uint64) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	i, j, intersect := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			intersect++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	union := len(a) + len(b) - intersect
	if union == 0 {
		return 0.0
	}
	return float64(intersect) / float64(union)
}

// MashDistance converts a Jaccard index to Mash distance using k‑mer size `k`.
// Returns +Inf if Jaccard is zero (no overlap).
func MashDistance(jaccard float64, k int) float64 {
	if jaccard <= 0.0 {
		return math.Inf(1)
	}
	if k <= 0 {
		return math.Inf(1)
	}
	return (-1.0 / float64(k)) * math.Log((2.0*jaccard)/(1.0+jaccard))
}
