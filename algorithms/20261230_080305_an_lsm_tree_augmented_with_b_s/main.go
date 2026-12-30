package main

import (
	"fmt"
)

func main() {
	// Basic put/get
	lsm := NewLSMTree(3, 4)
	lsm.Put("apple", "red")
	lsm.Put("banana", "yellow")
	if v, ok := lsm.Get("apple"); !ok || v != "red" {
		panic("failed to get apple")
	}
	if v, ok := lsm.Get("banana"); !ok || v != "yellow" {
		panic("failed to get banana")
	}

	// Trigger flush
	lsm.Put("cherry", "dark")
	if len(lsm.sstables) != 1 {
		panic("flush did not create SSTable")
	}
	if v, ok := lsm.Get("banana"); !ok || v != "yellow" {
		panic("get after flush failed")
	}

	// Overwrite existing key
	lsm.Put("banana", "green")
	if v, ok := lsm.Get("banana"); !ok || v != "green" {
		panic("overwrite failed")
	}

	// Additional inserts to test range and multiple flushes
	lsm.Put("date", "sweet")
	lsm.Put("elderberry", "purple") // this should cause another flush
	if len(lsm.sstables) != 2 {
		panic("second flush not performed")
	}

	// Range query test
	r := lsm.Range("banana", "elderberry")
	expectedKeys := []string{"banana", "cherry", "date"}
	if len(r) != len(expectedKeys) {
		panic(fmt.Sprintf("range length mismatch: got %d want %d", len(r), len(expectedKeys)))
	}
	for i, exp := range expectedKeys {
		if r[i].Key != exp {
			panic(fmt.Sprintf("range order mismatch at %d: got %s want %s", i, r[i].Key, exp))
		}
	}
	// Verify values in range
	expectedVals := map[string]string{
		"banana": "green",
		"cherry": "dark",
		"date":   "sweet",
	}
	for _, kv := range r {
		if expectedVals[kv.Key] != kv.Value {
			panic(fmt.Sprintf("range value mismatch for %s: got %s want %s", kv.Key, kv.Value, expectedVals[kv.Key]))
		}
	}

	fmt.Println("All tests passed")
}
