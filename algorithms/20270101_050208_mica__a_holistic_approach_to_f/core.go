package main

import (
	"sync"
)

// FNV-1a 64-bit constants (typed to avoid int overflow)
const (
	fnvOffset uint64 = 0xcbf29ce484222325
	fnvPrime  uint64 = 0x100000001b3
)

// hashString computes a 64‑bit FNV‑1a hash of the given string.
func hashString(s string) uint64 {
	var h uint64 = fnvOffset
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= fnvPrime
	}
	return h
}

// entry represents a key/value pair stored in a bucket.
type entry struct {
	key   string
	value []byte
	next  *entry
}

// bucket holds a linked list of entries protected by a RWMutex.
type bucket struct {
	head *entry
	lock sync.RWMutex
}

// Mica implements a lock‑striped hash table suitable for fast in‑memory KV storage.
type Mica struct {
	buckets []bucket
	mask    uint64 // len(buckets)-1, assuming power‑of‑two size
}

// NewMica creates a new Mica instance with the given capacity.
// The capacity is rounded up to the next power of two.
func NewMica(capacity int) *Mica {
	if capacity <= 0 {
		capacity = 16
	}
	// round up to power of two
	n := 1
	for n < capacity {
		n <<= 1
	}
	b := make([]bucket, n)
	return &Mica{
		buckets: b,
		mask:    uint64(n - 1),
	}
}

// getBucket returns the bucket index for the given key.
func (m *Mica) getBucket(key string) uint64 {
	return hashString(key) & m.mask
}

// Set inserts or updates the value for a key.
// Returns true if the key was newly inserted, false if it replaced an existing value.
func (m *Mica) Set(key string, value []byte) bool {
	idx := m.getBucket(key)
	b := &m.buckets[idx]

	b.lock.Lock()
	defer b.lock.Unlock()

	// Search for existing entry
	for e := b.head; e != nil; e = e.next {
		if e.key == key {
			// Replace value (make a copy to avoid external mutation)
			newVal := make([]byte, len(value))
			copy(newVal, value)
			e.value = newVal
			return false
		}
	}
	// Not found – insert at head
	newVal := make([]byte, len(value))
	copy(newVal, value)
	newEntry := &entry{
		key:   key,
		value: newVal,
		next:  b.head,
	}
	b.head = newEntry
	return true
}

// Get retrieves the value for a key.
// The returned slice is a copy; modifications do not affect the stored value.
func (m *Mica) Get(key string) ([]byte, bool) {
	idx := m.getBucket(key)
	b := &m.buckets[idx]

	b.lock.RLock()
	defer b.lock.RUnlock()

	for e := b.head; e != nil; e = e.next {
		if e.key == key {
			valCopy := make([]byte, len(e.value))
			copy(valCopy, e.value)
			return valCopy, true
		}
	}
	return nil, false
}

// Delete removes the entry for a key.
// Returns true if the key existed and was removed.
func (m *Mica) Delete(key string) bool {
	idx := m.getBucket(key)
	b := &m.buckets[idx]

	b.lock.Lock()
	defer b.lock.Unlock()

	var prev *entry
	for e := b.head; e != nil; e = e.next {
		if e.key == key {
			if prev == nil {
				b.head = e.next
			} else {
				prev.next = e.next
			}
			return true
		}
		prev = e
	}
	return false
}

// Size returns an approximate count of stored entries.
// It scans all buckets; O(N) but acceptable for testing.
func (m *Mica) Size() int {
	total := 0
	for i := range m.buckets {
		b := &m.buckets[i]
		b.lock.RLock()
		for e := b.head; e != nil; e = e.next {
			total++
		}
		b.lock.RUnlock()
	}
	return total
}
