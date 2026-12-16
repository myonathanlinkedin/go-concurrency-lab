package main

import (
	"fmt"
	"sync"
)

// Node represents a replica in the simulated cluster.
type Node struct {
	mu      sync.Mutex
	value   string
	version uint64
	alive   bool
}

// newNode creates a new alive node.
func newNode() *Node {
	return &Node{
		alive: true,
	}
}

// write attempts to store a value with a given version.
// Returns false if the node is down.
func (n *Node) write(val string, ver uint64) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.alive {
		return false
	}
	// Only accept newer versions.
	if ver >= n.version {
		n.value = val
		n.version = ver
	}
	return true
}

// read returns the stored value and version.
// Returns false if the node is down.
func (n *Node) read() (string, uint64, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.alive {
		return "", 0, false
	}
	return n.value, n.version, true
}

// setAlive toggles the node's liveness.
func (n *Node) setAlive(alive bool) {
	n.mu.Lock()
	n.alive = alive
	n.mu.Unlock()
}

// Cluster simulates a fault‑tolerant replicated state machine using quorum.
type Cluster struct {
	mu          sync.Mutex
	nodes       []*Node
	nextVersion uint64
}

// NewCluster creates a cluster with the specified number of nodes.
func NewCluster(size int) *Cluster {
	if size <= 0 {
		panic("cluster size must be positive")
	}
	nodes := make([]*Node, size)
	for i := 0; i < size; i++ {
		nodes[i] = newNode()
	}
	return &Cluster{
		nodes: nodes,
	}
}

// quorumSize returns the minimal number of successful replicas required.
func (c *Cluster) quorumSize() int {
	return len(c.nodes)/2 + 1
}

// Write stores a value across the cluster using a majority quorum.
// It returns an error if the quorum cannot be reached.
func (c *Cluster) Write(val string) error {
	c.mu.Lock()
	c.nextVersion++
	ver := c.nextVersion
	c.mu.Unlock()

	success := 0
	for _, n := range c.nodes {
		if n.write(val, ver) {
			success++
		}
	}
	if success >= c.quorumSize() {
		return nil
	}
	// Not enough replicas responded; the write is considered failed.
	return fmt.Errorf("write failed: only %d/%d replicas responded", success, len(c.nodes))
}

// Read retrieves the most recent value that satisfies a majority quorum.
// It returns an error if the quorum cannot be formed.
func (c *Cluster) Read() (string, error) {
	type entry struct {
		val string
		ver uint64
	}
	entries := make([]entry, 0, len(c.nodes))
	for _, n := range c.nodes {
		val, ver, ok := n.read()
		if ok {
			entries = append(entries, entry{val: val, ver: ver})
		}
	}
	if len(entries) < c.quorumSize() {
		return "", fmt.Errorf("read failed: only %d/%d replicas alive", len(entries), len(c.nodes))
	}
	// Find the entry with the highest version.
	latest := entries[0]
	for _, e := range entries[1:] {
		if e.ver > latest.ver {
			latest = e
		}
	}
	return latest.val, nil
}

// SetNodeAlive forces a node's liveness state (used in tests).
func (c *Cluster) SetNodeAlive(idx int, alive bool) {
	if idx < 0 || idx >= len(c.nodes) {
		panic("node index out of range")
	}
	c.nodes[idx].setAlive(alive)
}

// AliveCount returns the number of currently alive nodes.
func (c *Cluster) AliveCount() int {
	count := 0
	for _, n := range c.nodes {
		n.mu.Lock()
		if n.alive {
			count++
		}
		n.mu.Unlock()
	}
	return count
}
