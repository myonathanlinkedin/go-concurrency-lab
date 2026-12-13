package main

import "fmt"

type Engine struct {
	head *Stratum
}

// NewEngine creates a chain of strata. Each element of capacities defines the
// maximum number of entries a stratum can hold before it flushes to the next.
func NewEngine(capacities []int) *Engine {
	if len(capacities) == 0 {
		panic("capacities slice must contain at least one element")
	}
	var prev *Stratum
	// Build from the last capacity backwards so that head is the first element.
	for i := len(capacities) - 1; i >= 0; i-- {
		s := &Stratum{
			data:     make(map[string]Entry),
			capacity: capacities[i],
			next:     prev,
		}
		prev = s
	}
	return &Engine{head: prev}
}

// Put inserts or updates a key with the given value.
// It stores the entry in the topmost stratum and triggers flushes if needed.
func (e *Engine) Put(key, value string) {
	e.insertIntoStratum(e.head, Entry{Key: key, Value: value, Deleted: false})
}

// Delete records a tombstone for the given key.
func (e *Engine) Delete(key string) {
	e.insertIntoStratum(e.head, Entry{Key: key, Deleted: true})
}

// Get retrieves the value for a key, searching from the top stratum downwards.
// Returns (value, true) if found and not deleted; otherwise ("", false).
func (e *Engine) Get(key string) (string, bool) {
	for s := e.head; s != nil; s = s.next {
		if ent, ok := s.data[key]; ok {
			if ent.Deleted {
				return "", false
			}
			return ent.Value, true
		}
	}
	return "", false
}

// insertIntoStratum places an entry into the given stratum, flushing if capacity is exceeded.
func (e *Engine) insertIntoStratum(s *Stratum, ent Entry) {
	s.data[ent.Key] = ent
	if len(s.data) > s.capacity {
		e.flush(s)
	}
}

// flush moves all entries from src to its next stratum, merging according to recency.
// If src.next is nil, a new stratum is allocated with the same capacity as src.
func (e *Engine) flush(src *Stratum) {
	if src.next == nil {
		src.next = &Stratum{
			data:     make(map[string]Entry),
			capacity: src.capacity,
			next:     nil,
		}
	}
	// Merge entries into the next stratum.
	for k, v := range src.data {
		// Higher strata entries overwrite lower ones.
		src.next.data[k] = v
	}
	// Clear source after moving.
	src.data = make(map[string]Entry)

	// If the next stratum now exceeds its capacity, recursively flush it.
	if len(src.next.data) > src.next.capacity {
		e.flush(src.next)
	}
}

// DebugString returns a string representation of the engine's strata for debugging.
func (e *Engine) DebugString() string {
	result := ""
	for i, s := 0, e.head; s != nil; i, s = i+1, s.next {
		result += fmt.Sprintf("Stratum %d (size=%d, cap=%d): ", i, len(s.data), s.capacity)
		for k, v := range s.data {
			if v.Deleted {
				result += fmt.Sprintf("%s[tombstone] ", k)
			} else {
				result += fmt.Sprintf("%s=%s ", k, v.Value)
			}
		}
		result += "\n"
	}
	return result
}
