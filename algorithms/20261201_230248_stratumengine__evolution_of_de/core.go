package main

import (
	"fmt"
	"sort"
	"sync"
)

// StratumEngine implements a tiered key-value store with priority-based
// eviction and compaction. It models the evolution of development priorities
// in large-scale KV stores: hot data in memory (L1), warm data in a bounded
// cache (L2), and cold data persisted to an on-disk log (L3).
//
// Invariants:
//   - L1 is an unbounded in-memory map (hot tier).
//   - L2 is a bounded LRU cache with capacity C (warm tier).
//   - L3 is an append-only log of evicted entries (cold tier).
//   - Total memory footprint is O(C) for L2 plus O(N) for L1 where N is the
//     number of distinct keys currently in L1.
//   - All operations are O(1) amortized except compaction which is O(N log N).
type StratumEngine struct {
	mu       sync.RWMutex
	l1       map[string]string // hot tier: unbounded
	l2       *lruCache          // warm tier: bounded
	l3       []logEntry         // cold tier: append-only log
	capacity int                // L2 capacity
}

// logEntry represents a single entry in the cold tier (L3).
type logEntry struct {
	Key   string
	Value string
	Seq   uint64 // monotonically increasing sequence number
}

// lruCache is a doubly-linked-list + hash-map LRU cache with O(1) operations.
type lruCache struct {
	capacity int
	items    map[string]*listNode
	head     *listNode // most recently used
	tail     *listNode // least recently used
}

// listNode is a node in the LRU doubly-linked list.
type listNode struct {
	key   string
	value string
	prev  *listNode
	next  *listNode
}

// NewStratumEngine creates a new StratumEngine with the given L2 capacity.
// capacity must be >= 1.
func NewStratumEngine(capacity int) *StratumEngine {
	if capacity < 1 {
		capacity = 1
	}
	return &StratumEngine{
		l1:       make(map[string]string),
		l2:       newLRUCache(capacity),
		l3:       make([]logEntry, 0, 64),
		capacity: capacity,
	}
}

// newLRUCache initializes an LRU cache with the given capacity.
func newLRUCache(capacity int) *lruCache {
	return &lruCache{
		capacity: capacity,
		items:    make(map[string]*listNode, capacity),
	}
}

// Put inserts or updates a key-value pair in the hot tier (L1).
// If the key already exists in L2, it is removed from L2 and placed in L1.
// Time: O(1) amortized.
func (e *StratumEngine) Put(key, value string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Remove from L2 if present (key is being promoted to L1).
	if node, ok := e.l2.items[key]; ok {
		e.l2.removeNode(node)
		delete(e.l2.items, key)
	}

	// Insert into L1.
	e.l1[key] = value
}

// Get retrieves a value by key, searching L1 first, then L2, then L3.
// If found in L2 or L3, the entry is promoted to L1.
// Returns the value and a boolean indicating whether the key was found.
// Time: O(1) for L1/L2 hits, O(N) for L3 scan (N = number of L3 entries).
func (e *StratumEngine) Get(key string) (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// L1: hot tier.
	if val, ok := e.l1[key]; ok {
		return val, true
	}

	// L2: warm tier.
	if node, ok := e.l2.items[key]; ok {
		e.l2.moveToFront(node)
		// Promote to L1.
		e.l1[key] = node.value
		delete(e.l2.items, key)
		e.l2.removeNode(node)
		return node.value, true
	}

	// L3: cold tier (linear scan from most recent to oldest).
	for i := len(e.l3) - 1; i >= 0; i-- {
		if e.l3[i].Key == key {
			val := e.l3[i].Value
			// Promote to L1.
			e.l1[key] = val
			return val, true
		}
	}

	return "", false
}

// Delete removes a key from all tiers.
// Time: O(1) for L1/L2, O(N) for L3.
func (e *StratumEngine) Delete(key string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	found := false

	if _, ok := e.l1[key]; ok {
		delete(e.l1, key)
		found = true
	}

	if node, ok := e.l2.items[key]; ok {
		e.l2.removeNode(node)
		delete(e.l2.items, key)
		found = true
	}

	// L3: remove first occurrence (most recent).
	for i := len(e.l3) - 1; i >= 0; i-- {
		if e.l3[i].Key == key {
			e.l3 = append(e.l3[:i], e.l3[i+1:]...)
			found = true
			break
		}
	}

	return found
}

// Evict moves the least-recently-used entry from L1 to L2 (if L2 is not full),
// or to L3 (if L2 is full). This simulates memory pressure.
// Returns the number of entries evicted.
// Time: O(1) per eviction.
func (e *StratumEngine) Evict(count int) int {
	e.mu.Lock()
	defer e.mu.Unlock()

	if count <= 0 {
		return 0
	}

	evicted := 0
	for evicted < count && len(e.l1) > 0 {
		// Pick an arbitrary key from L1 (in production, this would be
		// based on access recency; here we use map iteration order).
		var key string
		for k := range e.l1 {
			key = k
			break
		}
		if key == "" {
			break
		}
		val := e.l1[key]
		delete(e.l1, key)

		// Try to place in L2.
		if e.l2.len() < e.l2.capacity {
			e.l2.put(key, val)
		} else {
			// L2 is full: evict LRU from L2 to L3, then place in L2.
			if e.l2.tail != nil {
				lruNode := e.l2.tail
				e.l3 = append(e.l3, logEntry{
					Key:   lruNode.key,
					Value: lruNode.value,
					Seq:   uint64(len(e.l3)),
				})
				e.l2.removeNode(lruNode)
				delete(e.l2.items, lruNode.key)
			}
			e.l2.put(key, val)
		}
		evicted++
	}
	return evicted
}

// Compact merges L3 entries back into L1 and clears L3.
// This simulates a background compaction task that reclaims cold storage.
// Time: O(N log N) where N is the number of L3 entries.
func (e *StratumEngine) Compact() int {
	e.mu.Lock()
	defer e.mu.Unlock()

	if len(e.l3) == 0 {
		return 0
	}

	// Sort by sequence number to preserve insertion order.
	sorted := make([]logEntry, len(e.l3))
	copy(sorted, e.l3)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Seq < sorted[j].Seq
	})

	merged := 0
	for _, entry := range sorted {
		if _, exists := e.l1[entry.Key]; !exists {
			e.l1[entry.Key] = entry.Value
			merged++
		}
	}

	e.l3 = e.l3[:0]
	return merged
}

// L1Size returns the number of entries in the hot tier.
func (e *StratumEngine) L1Size() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.l1)
}

// L2Size returns the number of entries in the warm tier.
func (e *StratumEngine) L2Size() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.l2.len()
}

// L3Size returns the number of entries in the cold tier.
func (e *StratumEngine) L3Size() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.l3)
}

// String returns a human-readable summary of the engine state.
func (e *StratumEngine) String() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return fmt.Sprintf("StratumEngine{L1=%d, L2=%d/%d, L3=%d}",
		len(e.l1), e.l2.len(), e.l2.capacity, len(e.l3))
}

// --- LRU Cache internal methods ---

// len returns the number of items in the LRU cache.
func (c *lruCache) len() int {
	return len(c.items)
}

// put inserts or updates a key-value pair in the LRU cache.
// If the cache is at capacity, the LRU entry is evicted.
// Time: O(1).
func (c *lruCache) put(key, value string) {
	if node, ok := c.items[key]; ok {
		node.value = value
		c.moveToFront(node)
		return
	}

	if c.len() >= c.capacity {
		// Evict LRU.
		if c.tail != nil {
			lru := c.tail
			c.removeNode(lru)
			delete(c.items, lru.key)
		}
	}

	node := &listNode{key: key, value: value}
	c.items[key] = node
	c.addToFront(node)
}

// get retrieves a value from the LRU cache and marks it as most recently used.
// Time: O(1).
func (c *lruCache) get(key string) (string, bool) {
	node, ok := c.items[key]
	if !ok {
		return "", false
	}
	c.moveToFront(node)
	return node.value, true
}

// addToFront inserts a node at the head of the doubly-linked list.
func (c *lruCache) addToFront(node *listNode) {
	node.prev = nil
	node.next = c.head
	if c.head != nil {
		c.head.prev = node
	}
	c.head = node
	if c.tail == nil {
		c.tail = node
	}
}

// removeNode removes a node from the doubly-linked list.
func (c *lruCache) removeNode(node *listNode) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		c.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		c.tail = node.prev
	}
	node.prev = nil
	node.next = nil
}

// moveToFront moves a node to the head of the doubly-linked list.
func (c *lruCache) moveToFront(node *listNode) {
	if c.head == node {
		return
	}
	c.removeNode(node)
	c.addToFront(node)
}
