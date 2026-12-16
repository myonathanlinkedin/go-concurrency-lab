package main

import (
	"fmt"
)

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func testBasicWriteRead() {
	cluster := NewCluster(5)
	err := cluster.Write("alpha")
	assert(err == nil, "basic write should succeed")
	val, err := cluster.Read()
	assert(err == nil, "basic read should succeed")
	assert(val == "alpha", fmt.Sprintf("expected 'alpha', got '%s'", val))
}

func testFaultToleranceWithinQuorum() {
	cluster := NewCluster(5)
	// Kill two nodes (still have quorum of 3)
	cluster.SetNodeAlive(0, false)
	cluster.SetNodeAlive(1, false)
	assert(cluster.AliveCount() == 3, "three nodes should remain alive")

	err := cluster.Write("beta")
	assert(err == nil, "write with 2 failures should succeed")
	val, err := cluster.Read()
	assert(err == nil, "read with 2 failures should succeed")
	assert(val == "beta", fmt.Sprintf("expected 'beta', got '%s'", val))
}

func testFaultToleranceBeyondQuorum() {
	cluster := NewCluster(5)
	// Kill three nodes (quorum lost)
	cluster.SetNodeAlive(0, false)
	cluster.SetNodeAlive(1, false)
	cluster.SetNodeAlive(2, false)
	assert(cluster.AliveCount() == 2, "two nodes should remain alive")

	err := cluster.Write("gamma")
	assert(err != nil, "write without quorum should fail")
	_, err = cluster.Read()
	assert(err != nil, "read without quorum should fail")
}

func testWriteRollbackOnFailure() {
	cluster := NewCluster(5)
	// Initial successful write
	err := cluster.Write("init")
	assert(err == nil, "initial write should succeed")
	// Bring down enough nodes to break quorum
	cluster.SetNodeAlive(0, false)
	cluster.SetNodeAlive(1, false)
	cluster.SetNodeAlive(2, false)
	// Attempt a write that will fail
	err = cluster.Write("new")
	assert(err != nil, "write should fail due to insufficient quorum")
	// Value should remain the old one
	val, err := cluster.Read()
	assert(err != nil, "read should also fail because quorum is lost")
	_ = val // silence unused variable warning
	// Restore quorum and verify old value persists
	cluster.SetNodeAlive(0, true)
	cluster.SetNodeAlive(1, true)
	cluster.SetNodeAlive(2, true)
	val, err = cluster.Read()
	assert(err == nil, "read after restoring quorum should succeed")
	assert(val == "init", fmt.Sprintf("expected 'init' after failed write, got '%s'", val))
}

func main() {
	fmt.Println("Running tests for quorum‑based fault‑tolerant cluster...")
	testBasicWriteRead()
	fmt.Println(" - testBasicWriteRead passed")
	testFaultToleranceWithinQuorum()
	fmt.Println(" - testFaultToleranceWithinQuorum passed")
	testFaultToleranceBeyondQuorum()
	fmt.Println(" - testFaultToleranceBeyondQuorum passed")
	testWriteRollbackOnFailure()
	fmt.Println(" - testWriteRollbackOnFailure passed")
	fmt.Println("All tests passed.")
}
