package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

// testBasic verifies fundamental Set/Get/Delete behavior.
func testBasic() {
	m := NewMica(32)

	// Insert new key
	created := m.Set("alpha", []byte("first"))
	assert(created, "expected new insertion")

	// Retrieve existing key
	val, ok := m.Get("alpha")
	assert(ok, "expected key to exist")
	assert(string(val) == "first", "unexpected value")

	// Update existing key
	created = m.Set("alpha", []byte("second"))
	assert(!created, "expected update, not insertion")
	val, ok = m.Get("alpha")
	assert(ok && string(val) == "second", "update failed")

	// Delete key
	removed := m.Delete("alpha")
	assert(removed, "expected successful deletion")
	_, ok = m.Get("alpha")
	assert(!ok, "key should be absent after deletion")

	// Delete non‑existent key
	removed = m.Delete("beta")
	assert(!removed, "deleting missing key should return false")
}

// testConcurrency stresses the map with many goroutines.
func testConcurrency() {
	const (
		numGoroutine = 64
		opsPerGoroutine = 10000
	)
	m := NewMica(256)

	var wg sync.WaitGroup
	wg.Add(numGoroutine)

	for g := 0; g < numGoroutine; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				key := fmt.Sprintf("g%d_key%d", id, i)
				val := []byte(fmt.Sprintf("val%d", i))

				// Randomly choose operation
				switch i % 3 {
				case 0:
					m.Set(key, val)
				case 1:
					_, _ = m.Get(key)
				case 2:
					m.Delete(key)
				}
			}
		}(g)
	}
	wg.Wait()

	// Simple sanity: size should be <= total inserts
	size := m.Size()
	maxPossible := numGoroutine * opsPerGoroutine / 3 // approx inserts
	assert(size <= maxPossible, fmt.Sprintf("size %d exceeds max possible %d", size, maxPossible))
}

// benchmarkMica measures throughput of Set/Get under concurrent load.
func benchmarkMica() {
	const (
		threads = 8
		ops     = 200000
	)
	m := NewMica(1024)

	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(threads)

	for t := 0; t < threads; t++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				key := fmt.Sprintf("t%d_%d", id, i)
				m.Set(key, []byte("x"))
				if i%2 == 0 {
					m.Get(key)
				}
			}
		}(t)
	}
	wg.Wait()
	elapsed := time.Since(start)
	opsTotal := threads * ops
	fmt.Printf("Benchmark: %d ops in %v (%.2f ops/sec)\n", opsTotal, elapsed, float64(opsTotal)/elapsed.Seconds())
}

func main() {
	// Ensure the program utilizes all CPU cores for the concurrency test.
	runtime.GOMAXPROCS(runtime.NumCPU())

	fmt.Println("Running basic correctness test...")
	testBasic()
	fmt.Println("Basic test passed.")

	fmt.Println("Running concurrency stress test...")
	testConcurrency()
	fmt.Println("Concurrency test passed.")

	fmt.Println("Running benchmark...")
	benchmarkMica()
	fmt.Println("All tests and benchmark completed successfully.")
}
