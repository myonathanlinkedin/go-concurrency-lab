package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	tree := NewLSMTree(5)

	// Test Put and Get
	tree.Put("apple", "red")
	val, ok := tree.Get("apple")
	if !ok || val != "red" {
		panic(fmt.Sprintf("expected apple=red, got %v, %v", val, ok))
	}

	// Test overwrite
	tree.Put("apple", "green")
	val, ok = tree.Get("apple")
	if !ok || val != "green" {
		panic(fmt.Sprintf("expected apple=green, got %v, %v", val, ok))
	}

	// Test Delete
	tree.Delete("apple")
	_, ok = tree.Get("apple")
	if ok {
		panic("expected apple to be deleted")
	}

	// Insert multiple keys to trigger flush
	keys := []string{"banana", "cherry", "date", "fig", "grape", "kiwi"}
	for _, k := range keys {
		tree.Put(k, k+"_value")
	}

	// After flush, memtable should be empty
	if len(tree.memtable) != 0 {
		panic("memtable should be empty after flush")
	}

	// Verify all keys
	for _, k := range keys {
		v, ok := tree.Get(k)
		if !ok || v != k+"_value" {
			panic(fmt.Sprintf("expected %s=%s, got %v, %v", k, k+"_value", v, ok))
		}
	}

	// Test Get for non-existent key
	_, ok = tree.Get("nonexistent")
	if ok {
		panic("expected nonexistent key to be missing")
	}

	// Test random operations
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key%d", rand.Intn(200))
		if rand.Intn(2) == 0 {
			tree.Put(key, fmt.Sprintf("val%d", i))
		} else {
			tree.Delete(key)
		}
	}

	// Flush remaining
	tree.FlushAll()

	// Verify consistency: for each key, the last operation should be reflected
	// Since we don't track history, we just ensure no panic
	for i := 0; i < 200; i++ {
		key := fmt.Sprintf("key%d", i)
		_, _ = tree.Get(key)
	}

	fmt.Println("All tests passed.")
}
