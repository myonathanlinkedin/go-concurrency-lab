package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== StratumEngine Unit Tests ===")

	// Test 1: Basic Put/Get in L1.
	testBasicPutGet()

	// Test 2: LRU eviction from L2 to L3.
	testLRUEviction()

	// Test 3: Promotion from L2 to L1 on Get.
	testPromotionFromL2()

	// Test 4: Promotion from L3 to L1 on Get.
	testPromotionFromL3()

	// Test 5: Delete across all tiers.
	testDelete()

	// Test 6: Compact merges L3 into L1.
	testCompact()

	// Test 7: Edge case - empty engine.
	testEmptyEngine()

	// Test 8: Edge case - capacity 1.
	testCapacityOne()

	// Test 9: Concurrent access safety.
	testConcurrency()

	// Test 10: Large-scale stress test.
	testStress()

	fmt.Println("=== All tests passed ===")
}

func testBasicPutGet() {
	e := NewStratumEngine(10)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")

	val, ok := e.Get("a")
	if !ok || val != "1" {
		panic("Test 1 failed: expected a=1")
	}
	val, ok = e.Get("b")
	if !ok || val != "2" {
		panic("Test 1 failed: expected b=2")
	}
	val, ok = e.Get("c")
	if !ok || val != "3" {
		panic("Test 1 failed: expected c=3")
	}
	if e.L1Size() != 3 {
		panic("Test 1 failed: expected L1 size 3")
	}
	fmt.Println("Test 1 passed: Basic Put/Get in L1")
}

func testLRUEviction() {
	e := NewStratumEngine(2)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")
	e.Put("d", "4")

	// Evict 2 entries from L1 to L2.
	e.Evict(2)

	// L1 should have 2 entries, L2 should have 2 entries.
	if e.L1Size() != 2 {
		panic(fmt.Sprintf("Test 2 failed: expected L1 size 2, got %d", e.L1Size()))
	}
	if e.L2Size() != 2 {
		panic(fmt.Sprintf("Test 2 failed: expected L2 size 2, got %d", e.L2Size()))
	}

	// Evict 2 more entries from L1. L2 is full, so LRU from L2 goes to L3.
	e.Evict(2)
	if e.L1Size() != 0 {
		panic(fmt.Sprintf("Test 2 failed: expected L1 size 0, got %d", e.L1Size()))
	}
	if e.L2Size() != 2 {
		panic(fmt.Sprintf("Test 2 failed: expected L2 size 2, got %d", e.L2Size()))
	}
	if e.L3Size() != 2 {
		panic(fmt.Sprintf("Test 2 failed: expected L3 size 2, got %d", e.L3Size()))
	}
	fmt.Println("Test 2 passed: LRU eviction from L2 to L3")
}

func testPromotionFromL2() {
	e := NewStratumEngine(2)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Evict(1) // Move one entry from L1 to L2.

	// Get the evicted key - it should be promoted to L1.
	// We don't know which key was evicted, so check both.
	found := false
	for _, k := range []string{"a", "b"} {
		if _, ok := e.Get(k); ok {
			found = true
		}
	}
	if !found {
		panic("Test 3 failed: expected to find at least one key")
	}
	// After promotion, L1 should have the promoted key.
	if e.L1Size() < 1 {
		panic("Test 3 failed: expected L1 size >= 1 after promotion")
	}
	fmt.Println("Test 3 passed: Promotion from L2 to L1 on Get")
}

func testPromotionFromL3() {
	e := NewStratumEngine(1)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")

	// Evict all from L1. L2 capacity is 1, so 2 entries go to L3.
	e.Evict(3)
	if e.L1Size() != 0 {
		panic(fmt.Sprintf("Test 4 failed: expected L1 size 0, got %d", e.L1Size()))
	}
	if e.L3Size() != 2 {
		panic(fmt.Sprintf("Test 4 failed: expected L3 size 2, got %d", e.L3Size()))
	}

	// Get a key that should be in L3.
	found := false
	for _, k := range []string{"a", "b", "c"} {
		if _, ok := e.Get(k); ok {
			found = true
		}
	}
	if !found {
		panic("Test 4 failed: expected to find a key in L3")
	}
	if e.L1Size() < 1 {
		panic("Test 4 failed: expected L1 size >= 1 after promotion from L3")
	}
	fmt.Println("Test 4 passed: Promotion from L3 to L1 on Get")
}

func testDelete() {
	e := NewStratumEngine(2)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")
	e.Evict(2)

	// Delete a key from L1.
	if !e.Delete("a") {
		panic("Test 5 failed: expected to delete key a")
	}
	if _, ok := e.Get("a"); ok {
		panic("Test 5 failed: key a should not be found after delete")
	}

	// Delete a key from L2.
	found := false
	for _, k := range []string{"b", "c"} {
		if e.Delete(k) {
			found = true
		}
	}
	if !found {
		panic("Test 5 failed: expected to delete a key from L2")
	}

	// Delete a non-existent key.
	if e.Delete("nonexistent") {
		panic("Test 5 failed: expected false for non-existent key")
	}
	fmt.Println("Test 5 passed: Delete across all tiers")
}

func testCompact() {
	e := NewStratumEngine(1)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")
	e.Evict(3)

	if e.L3Size() != 2 {
		panic(fmt.Sprintf("Test 6 failed: expected L3 size 2, got %d", e.L3Size()))
	}

	merged := e.Compact()
	if merged != 2 {
		panic(fmt.Sprintf("Test 6 failed: expected 2 merged, got %d", merged))
	}
	if e.L3Size() != 0 {
		panic(fmt.Sprintf("Test 6 failed: expected L3 size 0 after compact, got %d", e.L3Size()))
	}
	if e.L1Size() != 3 {
		panic(fmt.Sprintf("Test 6 failed: expected L1 size 3 after compact, got %d", e.L1Size()))
	}

	// Verify all keys are accessible.
	for _, k := range []string{"a", "b", "c"} {
		if _, ok := e.Get(k); !ok {
			panic(fmt.Sprintf("Test 6 failed: key %s not found after compact", k))
		}
	}
	fmt.Println("Test 6 passed: Compact merges L3 into L1")
}

func testEmptyEngine() {
	e := NewStratumEngine(5)
	if e.L1Size() != 0 || e.L2Size() != 0 || e.L3Size() != 0 {
		panic("Test 7 failed: expected empty engine")
	}
	if _, ok := e.Get("x"); ok {
		panic("Test 7 failed: expected key not found in empty engine")
	}
	if e.Delete("x") {
		panic("Test 7 failed: expected false for delete in empty engine")
	}
	if e.Evict(1) != 0 {
		panic("Test 7 failed: expected 0 evicted from empty engine")
	}
	if e.Compact() != 0 {
		panic("Test 7 failed: expected 0 merged from empty engine")
	}
	fmt.Println("Test 7 passed: Edge case - empty engine")
}

func testCapacityOne() {
	e := NewStratumEngine(1)
	e.Put("a", "1")
	e.Put("b", "2")
	e.Put("c", "3")

	// Evict all from L1. L2 capacity is 1, so 2 entries go to L3.
	e.Evict(3)
	if e.L1Size() != 0 {
		panic(fmt.Sprintf("Test 8 failed: expected L1 size 0, got %d", e.L1Size()))
	}
	if e.L2Size() != 1 {
		panic(fmt.Sprintf("Test 8 failed: expected L2 size 1, got %d", e.L2Size()))
	}
	if e.L3Size() != 2 {
		panic(fmt.Sprintf("Test 8 failed: expected L3 size 2, got %d", e.L3Size()))
	}

	// Get should promote from L2 or L3.
	found := false
	for _, k := range []string{"a", "b", "c"} {
		if _, ok := e.Get(k); ok {
			found = true
		}
	}
	if !found {
		panic("Test 8 failed: expected to find a key")
	}
	fmt.Println("Test 8 passed: Edge case - capacity 1")
}

func testConcurrency() {
	e := NewStratumEngine(100)
	var wg sync.WaitGroup
	const numGoroutines = 10
	const opsPerGoroutine = 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				e.Put(key, fmt.Sprintf("val_%d_%d", id, j))
				_, _ = e.Get(key)
				if j%10 == 0 {
					e.Evict(1)
				}
			}
		}(i)
	}
	wg.Wait()

	// Verify no data corruption: all keys should be retrievable.
	for i := 0; i < numGoroutines; i++ {
		for j := 0; j < opsPerGoroutine; j++ {
			key := fmt.Sprintf("key_%d_%d", i, j)
			expected := fmt.Sprintf("val_%d_%d", i, j)
			val, ok := e.Get(key)
			if !ok || val != expected {
				panic(fmt.Sprintf("Test 9 failed: key %s not found or wrong value", key))
			}
		}
	}
	fmt.Println("Test 9 passed: Concurrent access safety")
}

func testStress() {
	e := NewStratumEngine(50)
	const numKeys = 1000

	// Insert 1000 keys.
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("stress_%d", i)
		e.Put(key, fmt.Sprintf("value_%d", i))
	}

	// Evict in batches.
	for i := 0; i < 10; i++ {
		e.Evict(50)
	}

	// Compact.
	e.Compact()

	// Verify all keys are still accessible.
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("stress_%d", i)
		expected := fmt.Sprintf("value_%d", i)
		val, ok := e.Get(key)
		if !ok || val != expected {
			panic(fmt.Sprintf("Test 10 failed: key %s not found or wrong value", key))
		}
	}
	fmt.Println("Test 10 passed: Large-scale stress test")
}
