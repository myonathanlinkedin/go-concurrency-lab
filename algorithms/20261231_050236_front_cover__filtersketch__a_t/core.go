package main

import (
	"encoding/binary"

	"math"
)

const (
	// 64‑bit FNV offset basis and prime for hashing
	fnvOffset64 uint64 = 0xcbf29ce484222325
	fnvPrime64  uint64 = 0x100000001b3
)

// hash64 computes a 64‑bit FNV‑1a hash of the given byte slice.
func hash64(data []byte) uint64 {
	h := fnvOffset64
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime64
	}
	return h
}

// mixHash mixes a base hash with a seed to produce a different hash value.
// This is a simple xor‑mix; sufficient for the deterministic unit tests.
func mixHash(base, seed uint64) uint64 {
	return base ^ seed
}

// FilterSketch implements a two‑layer sketch for entropy estimation.
// The first layer (filter) stores heavy‑hitter keys explicitly.
// The second layer is a Count‑Min sketch that captures the remaining traffic.
type FilterSketch struct {
	// Configuration
	filterCap int // maximum number of heavy‑hitter entries
	cmDepth   int // number of hash rows in the Count‑Min sketch
	cmWidth   int // number of columns per row

	// First layer: heavy‑hitter filter
	filterKeys   []uint64 // stored keys (hashes)
	filterCounts []uint64 // corresponding counts
	filterSize   int      // current number of entries

	// Second layer: Count‑Min sketch
	cm [][]uint64 // cm[depth][col] counters

	// Hash seeds for each depth (deterministic)
	seeds []uint64

	// Global statistics
	totalCount uint64 // total number of added items
}

// NewFilterSketch creates a new FilterSketch with the supplied parameters.
// filterCap must be >0; cmDepth and cmWidth must be >0.
func NewFilterSketch(filterCap, cmDepth, cmWidth int) *FilterSketch {
	if filterCap <= 0 || cmDepth <= 0 || cmWidth <= 0 {
		panic("invalid parameters")
	}
	// Initialise seeds as consecutive odd numbers to avoid zero.
	seeds := make([]uint64, cmDepth)
	for i := 0; i < cmDepth; i++ {
		seeds[i] = uint64(i*2 + 1)
	}
	cm := make([][]uint64, cmDepth)
	for i := 0; i < cmDepth; i++ {
		cm[i] = make([]uint64, cmWidth)
	}
	return &FilterSketch{
		filterCap:    filterCap,
		cmDepth:      cmDepth,
		cmWidth:      cmWidth,
		filterKeys:   make([]uint64, filterCap),
		filterCounts: make([]uint64, filterCap),
		cm:           cm,
		seeds:        seeds,
	}
}

// locateInFilter returns the index of key in the filter, or -1 if absent.
func (fs *FilterSketch) locateInFilter(key uint64) int {
	for i := 0; i < fs.filterSize; i++ {
		if fs.filterKeys[i] == key {
			return i
		}
	}
	return -1
}

// addToFilter attempts to store the key as a heavy hitter.
// Returns true if the key was stored (or its count incremented) in the filter.
func (fs *FilterSketch) addToFilter(key uint64) bool {
	idx := fs.locateInFilter(key)
	if idx >= 0 {
		fs.filterCounts[idx]++
		return true
	}
	if fs.filterSize < fs.filterCap {
		fs.filterKeys[fs.filterSize] = key
		fs.filterCounts[fs.filterSize] = 1
		fs.filterSize++
		return true
	}
	// Filter full and key not present – treat as non‑heavy.
	return false
}

// addToCMS updates the Count‑Min sketch with the given key.
func (fs *FilterSketch) addToCMS(key uint64) {
	for d := 0; d < fs.cmDepth; d++ {
		h := mixHash(key, fs.seeds[d])
		col := int(h % uint64(fs.cmWidth))
		fs.cm[d][col]++
	}
}

// Add registers a single occurrence of the item represented by data.
func (fs *FilterSketch) Add(data []byte) {
	if len(data) == 0 {
		// Empty items are ignored – they would otherwise skew entropy.
		return
	}
	key := hash64(data)
	if !fs.addToFilter(key) {
		fs.addToCMS(key)
	}
	fs.totalCount++
}

// estimateFreqFromCMS provides a point estimate of the frequency of key
// using the Count‑Min sketch (minimum over rows).
func (fs *FilterSketch) estimateFreqFromCMS(key uint64) uint64 {
	min := uint64(^uint64(0)) // max uint64
	for d := 0; d < fs.cmDepth; d++ {
		h := mixHash(key, fs.seeds[d])
		col := int(h % uint64(fs.cmWidth))
		if fs.cm[d][col] < min {
			min = fs.cm[d][col]
		}
	}
	return min
}

// EstimateEntropy returns an entropy estimate (bits) for the stream seen so far.
// The algorithm combines exact heavy‑hitter contributions with a uniform
// approximation for the remainder.
func (fs *FilterSketch) EstimateEntropy() float64 {
	if fs.totalCount == 0 {
		return 0.0
	}
	N := float64(fs.totalCount)

	// 1. Exact contribution of heavy hitters.
	var heavySum uint64
	var entropy float64
	for i := 0; i < fs.filterSize; i++ {
		c := fs.filterCounts[i]
		heavySum += c
		p := float64(c) / N
		entropy -= p * math.Log2(p)
	}

	// 2. Approximate contribution of the rest.
	restCount := fs.totalCount - heavySum
	if restCount == 0 {
		return entropy
	}
	// Approximate the average frequency of a non‑heavy item.
	// We use the average of the sketch counters as a proxy.
	var totalSketch uint64
	for d := 0; d < fs.cmDepth; d++ {
		for c := 0; c < fs.cmWidth; c++ {
			totalSketch += fs.cm[d][c]
		}
	}
	// Expected number of distinct non‑heavy items ≈ totalSketch / avgFreq.
	avgFreq := float64(totalSketch) / float64(fs.cmDepth*fs.cmWidth)
	if avgFreq < 1.0 {
		avgFreq = 1.0
	}
	approxDistinct := float64(restCount) / avgFreq
	if approxDistinct < 1.0 {
		approxDistinct = 1.0
	}
	// Assume each of these distinct items has frequency = restCount / approxDistinct.
	pRest := float64(restCount) / N
	freqPerItem := float64(restCount) / approxDistinct
	// Entropy contribution of a uniform distribution over the rest.
	entropy -= pRest * math.Log2(freqPerItem/N)

	return entropy
}

// Serialize converts the sketch into a byte slice for persistence.
// The format is deterministic and reversible via Deserialize.
func (fs *FilterSketch) Serialize() []byte {
	// Layout:
	// [filterCap uint32][cmDepth uint32][cmWidth uint32][filterSize uint32]
	// [filterKeys ...][filterCounts ...][cm rows ...][totalCount uint64]
	size := 4*4 + 8*fs.filterCap + 8*fs.filterCap + 8*fs.cmDepth*fs.cmWidth + 8
	buf := make([]byte, size)
	pos := 0
	putUint32 := func(v uint32) {
		binary.LittleEndian.PutUint32(buf[pos:], v)
		pos += 4
	}
	putUint64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[pos:], v)
		pos += 8
	}
	putUint32(uint32(fs.filterCap))
	putUint32(uint32(fs.cmDepth))
	putUint32(uint32(fs.cmWidth))
	putUint32(uint32(fs.filterSize))
	for i := 0; i < fs.filterCap; i++ {
		putUint64(fs.filterKeys[i])
	}
	for i := 0; i < fs.filterCap; i++ {
		putUint64(fs.filterCounts[i])
	}
	for d := 0; d < fs.cmDepth; d++ {
		for c := 0; c < fs.cmWidth; c++ {
			putUint64(fs.cm[d][c])
		}
	}
	putUint64(fs.totalCount)
	return buf
}

// Deserialize reconstructs a FilterSketch from a byte slice produced by Serialize.
func Deserialize(data []byte) *FilterSketch {
	if len(data) < 4*4+8 {
		panic("data too short")
	}
	pos := 0
	getUint32 := func() uint32 {
		v := binary.LittleEndian.Uint32(data[pos:])
		pos += 4
		return v
	}
	getUint64 := func() uint64 {
		v := binary.LittleEndian.Uint64(data[pos:])
		pos += 8
		return v
	}
	filterCap := int(getUint32())
	cmDepth := int(getUint32())
	cmWidth := int(getUint32())
	filterSize := int(getUint32())

	fs := &FilterSketch{
		filterCap:    filterCap,
		cmDepth:      cmDepth,
		cmWidth:      cmWidth,
		filterKeys:   make([]uint64, filterCap),
		filterCounts: make([]uint64, filterCap),
		cm:           make([][]uint64, cmDepth),
		seeds:        make([]uint64, cmDepth),
	}
	for i := 0; i < cmDepth; i++ {
		fs.seeds[i] = uint64(i*2 + 1)
	}
	for i := 0; i < filterCap; i++ {
		fs.filterKeys[i] = getUint64()
	}
	for i := 0; i < filterCap; i++ {
		fs.filterCounts[i] = getUint64()
	}
	for d := 0; d < cmDepth; d++ {
		fs.cm[d] = make([]uint64, cmWidth)
		for c := 0; c < cmWidth; c++ {
			fs.cm[d][c] = getUint64()
		}
	}
	fs.filterSize = filterSize
	fs.totalCount = getUint64()
	return fs
}
