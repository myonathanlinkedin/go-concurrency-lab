package main

import (
	"fmt"
	"sync"
)

func main() {
	// Test 1: basic set/get/delete
	dc := NewDistributedCache(3, 2)
	dc.Set("foo", "bar")
	val, ok := dc.Get("foo")
	if !ok || val != "bar" {
		panic(fmt.Sprintf("expected foo=bar, got %v, %v", val, ok))
	}
	dc.Delete("foo")
	_, ok = dc.Get("foo")
	if ok {
		panic("expected foo to be deleted")
	}

	// Test 2: replication
	dc.Set("key1", "value1")
	primary := int(fnv1a64("key1") % uint64(len(dc.nodes)))
	replica := (primary + 1) % len(dc.nodes)
	if dc.NodeSize(primary) != 1 {
		panic("primary node should have 1 key")
	}
	if dc.NodeSize(replica) != 1 {
		panic("replica node should have 1 key")
	}
	other := (replica + 1) % len(dc.nodes)
	if dc.NodeSize(other) != 0 {
		panic("other node should have 0 keys")
	}

	// Test 3: distribution
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("k%d", i)
		dc.Set(key, "v")
	}
	totalKeys := 0
	for i := 0; i < len(dc.nodes); i++ {
		totalKeys += dc.NodeSize(i)
	}
	if totalKeys != 1000 {
		panic(fmt.Sprintf("expected 1000 keys, got %d", totalKeys))
	}

	// Test 4: concurrency
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				key := fmt.Sprintf("c%d-%d", id, j)
				dc.Set(key, "x")
				if val, ok := dc.Get(key); !ok || val != "x" {
					panic(fmt.Sprintf("concurrent get failed for %s", key))
				}
			}
		}(i)
	}
	wg.Wait()

	fmt.Println("All tests passed")
}
