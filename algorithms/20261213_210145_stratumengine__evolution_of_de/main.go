package main

func main() {
	// Create an engine with three strata, each capable of holding 2 entries.
	engine := NewEngine([]int{2, 2, 2})

	// Basic put/get assertions.
	engine.Put("a", "alpha")
	if v, ok := engine.Get("a"); !ok || v != "alpha" {
		panic("assertion failed: Get after Put for key 'a'")
	}
	engine.Put("b", "bravo")
	if v, ok := engine.Get("b"); !ok || v != "bravo" {
		panic("assertion failed: Get after Put for key 'b'")
	}

	// Trigger first flush by exceeding capacity of the top stratum.
	engine.Put("c", "charlie") // This should cause a flush to stratum 1.
	if v, ok := engine.Get("c"); !ok || v != "charlie" {
		panic("assertion failed: Get after flush for key 'c'")
	}
	if v, ok := engine.Get("a"); !ok || v != "alpha" {
		panic("assertion failed: Get after flush for key 'a'")
	}
	if v, ok := engine.Get("b"); !ok || v != "bravo" {
		panic("assertion failed: Get after flush for key 'b'")
	}

	// Add more entries to cause multiple flushes.
	engine.Put("d", "delta")
	engine.Put("e", "echo") // This should flush stratum 1 into stratum 2.
	if v, ok := engine.Get("d"); !ok || v != "delta" {
		panic("assertion failed: Get after second flush for key 'd'")
	}
	if v, ok := engine.Get("e"); !ok || v != "echo" {
		panic("assertion failed: Get after second flush for key 'e'")
	}
	if v, ok := engine.Get("c"); !ok || v != "charlie" {
		panic("assertion failed: Get after second flush for key 'c'")
	}

	// Delete a key and ensure it is not retrievable.
	engine.Delete("c")
	if _, ok := engine.Get("c"); ok {
		panic("assertion failed: Deleted key 'c' should not be found")
	}

	// Ensure tombstone persists across flushes.
	engine.Put("f", "foxtrot")
	engine.Put("g", "golf") // This will cause another flush.
	if _, ok := engine.Get("c"); ok {
		panic("assertion failed: Tombstone for 'c' should survive flush")
	}

	// Overwrite an existing key with a new value.
	engine.Put("a", "alpha2")
	if v, ok := engine.Get("a"); !ok || v != "alpha2" {
		panic("assertion failed: Overwritten key 'a' should return new value")
	}

	// Verify that older value does not appear after overwrite.
	engine.Put("h", "hotel")
	engine.Put("i", "india") // Force flushes to propagate overwrite.
	if v, ok := engine.Get("a"); !ok || v != "alpha2" {
		panic("assertion failed: Overwritten key 'a' after multiple flushes")
	}

	// Final sanity check: all existing keys should be retrievable with correct values.
	expected := map[string]string{
		"a": "alpha2",
		"b": "bravo",
		"d": "delta",
		"e": "echo",
		"f": "foxtrot",
		"g": "golf",
		"h": "hotel",
		"i": "india",
	}
	for k, exp := range expected {
		if v, ok := engine.Get(k); !ok || v != exp {
			panic("assertion failed: final check for key " + k)
		}
	}
	// Ensure deleted key remains absent.
	if _, ok := engine.Get("c"); ok {
		panic("assertion failed: deleted key 'c' present in final check")
	}
}
