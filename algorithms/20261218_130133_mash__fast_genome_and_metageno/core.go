package main

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"math"
	"strings"
)

// reverseComplement returns the reverse complement of a DNA string.
// Assumes input contains only A,C,G,T (uppercase). Other characters are ignored.
func reverseComplement(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case 'A':
			b.WriteByte('T')
		case 'C':
			b.WriteByte('G')
		case 'G':
			b.WriteByte('C')
		case 'T':
			b.WriteByte('A')
		default:
			// For any non‑standard nucleotide, write 'N' (treated as ambiguous)
			b.WriteByte('N')
		}
	}
	return b.String()
}

// hashKmer computes a 64‑bit FNV‑1a hash of the given k‑mer string.
func hashKmer(kmer string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(kmer))
	return h.Sum64()
}

// canonicalHash returns the minimum hash between a k‑mer and its reverse complement.
func canonicalHash(kmer string) uint64 {
	fwd := hashKmer(kmer)
	rev := hashKmer(reverseComplement(kmer))
	if fwd < rev {
		return fwd
	}
	return rev
}

// MinHash computes a sketch (sorted slice of the smallest sketchSize hashes) for a DNA sequence.
// The sketch is based on canonical k‑mers.
func MinHash(seq string, k int, sketchSize int) ([]uint64, error) {
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if sketchSize <= 0 {
		return nil, errors.New("sketchSize must be positive")
	}
	if len(seq) < k {
		return nil, errors.New("sequence shorter than k")
	}
	hashes := make([]uint64, 0, len(seq)-k+1)
	seq = strings.ToUpper(seq)
	for i := 0; i <= len(seq)-k; i++ {
		kmer := seq[i : i+k]
		// Skip k‑mers containing ambiguous bases.
		if strings.ContainsAny(kmer, "N") {
			continue
		}
		h := canonicalHash(kmer)
		hashes = append(hashes, h)
	}
	if len(hashes) == 0 {
		return nil, errors.New("no valid k‑mers found")
	}
	// Partial sort to obtain smallest sketchSize hashes.
	// Simple approach: sort all and slice.
	quickSelect(hashes, sketchSize)
	sketch := make([]uint64, sketchSize)
	copy(sketch, hashes[:sketchSize])
	// Ensure deterministic order for later set operations.
	quickSort(sketch, 0, len(sketch)-1)
	return sketch, nil
}

// quickSelect partially sorts slice so that the first k elements are the smallest (unsorted among themselves).
func quickSelect(a []uint64, k int) {
	if k >= len(a) {
		quickSort(a, 0, len(a)-1)
		return
	}
	quickSelectRec(a, 0, len(a)-1, k)
}

// quickSelectRec recursive helper.
func quickSelectRec(a []uint64, left, right, k int) {
	if left >= right {
		return
	}
	pivotIdx := partition(a, left, right)
	if pivotIdx == k {
		return
	} else if pivotIdx > k {
		quickSelectRec(a, left, pivotIdx-1, k)
	} else {
		quickSelectRec(a, pivotIdx+1, right, k)
	}
}

// partition used by quickSelect.
func partition(a []uint64, left, right int) int {
	pivot := a[right]
	i := left
	for j := left; j < right; j++ {
		if a[j] < pivot {
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[right] = a[right], a[i]
	return i
}

// quickSort sorts a slice of uint64 in ascending order.
func quickSort(a []uint64, left, right int) {
	if left >= right {
		return
	}
	pivotIdx := partition(a, left, right)
	quickSort(a, left, pivotIdx-1)
	quickSort(a, pivotIdx+1, right)
}

// JaccardEstimate computes the estimated Jaccard index between two sketches.
// Both sketches must be sorted.
func JaccardEstimate(a, b []uint64) (float64, error) {
	if len(a) == 0 || len(b) == 0 {
		return 0, errors.New("sketches must be non‑empty")
	}
	i, j := 0, 0
	inter := 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			inter++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0, errors.New("union size zero")
	}
	return float64(inter) / float64(union), nil
}

// MashDistance computes the Mash distance between two DNA sequences.
// Returns distance, estimated Jaccard, and any error.
func MashDistance(seqA, seqB string, k int, sketchSize int) (float64, float64, error) {
	sketchA, err := MinHash(seqA, k, sketchSize)
	if err != nil {
		return 0, 0, err
	}
	sketchB, err := MinHash(seqB, k, sketchSize)
	if err != nil {
		return 0, 0, err
	}
	j, err := JaccardEstimate(sketchA, sketchB)
	if err != nil {
		return 0, 0, err
	}
	if j <= 0 {
		// Avoid log(0); distance tends to infinity, but we cap at a large value.
		return math.Inf(1), j, nil
	}
	dist := - (1.0 / float64(k)) * math.Log((2.0 * j) / (1.0 + j))
	return dist, j, nil
}

// EncodeSketch serializes a sketch to a byte slice (little‑endian uint64s).
func EncodeSketch(sketch []uint64) []byte {
	b := make([]byte, 8*len(sketch))
	for i, v := range sketch {
		binary.LittleEndian.PutUint64(b[i*8:(i+1)*8], v)
	}
	return b
}

// DecodeSketch deserializes a byte slice into a sketch.
func DecodeSketch(data []byte) ([]uint64, error) {
	if len(data)%8 != 0 {
		return nil, errors.New("invalid sketch byte length")
	}
	n := len(data) / 8
	sketch := make([]uint64, n)
	for i := 0; i < n; i++ {
		sketch[i] = binary.LittleEndian.Uint64(data[i*8 : (i+1)*8])
	}
	return sketch, nil
}
