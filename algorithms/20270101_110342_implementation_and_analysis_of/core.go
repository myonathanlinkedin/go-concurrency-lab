package main

import (
	"sync"
)

const (
	fnvOffsetBasis uint64 = 14695981039346656037
	fnvPrime       uint64 = 1099511628211
)

func fnv1a64(key string) uint64 {
	var hash uint64 = fnvOffsetBasis
	for i := 0; i < len(key); i++ {
		hash ^= uint64(key[i])
		hash *= fnvPrime
	}
	return hash
}

type CacheNode struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCacheNode() *CacheNode {
	return &CacheNode{
		data: make(map[string]string),
	}
}

func (n *CacheNode) Set(key, value string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.data[key] = value
}

func (n *CacheNode) Get(key string) (string, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	val, ok := n.data[key]
	return val, ok
}

func (n *CacheNode) Delete(key string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.data, key)
}

type DistributedCache struct {
	nodes    []*CacheNode
	replicas int
}

func NewDistributedCache(nodeCount int, replicas int) *DistributedCache {
	nodes := make([]*CacheNode, nodeCount)
	for i := 0; i < nodeCount; i++ {
		nodes[i] = NewCacheNode()
	}
	return &DistributedCache{
		nodes:    nodes,
		replicas: replicas,
	}
}

func (dc *DistributedCache) getNodeIndices(key string) []int {
	primary := int(fnv1a64(key) % uint64(len(dc.nodes)))
	indices := []int{primary}
	for i := 1; i < dc.replicas; i++ {
		idx := (primary + i) % len(dc.nodes)
		indices = append(indices, idx)
	}
	return indices
}

func (dc *DistributedCache) Set(key, value string) {
	indices := dc.getNodeIndices(key)
	for _, idx := range indices {
		dc.nodes[idx].Set(key, value)
	}
}

func (dc *DistributedCache) Get(key string) (string, bool) {
	indices := dc.getNodeIndices(key)
	for _, idx := range indices {
		if val, ok := dc.nodes[idx].Get(key); ok {
			return val, true
		}
	}
	return "", false
}

func (dc *DistributedCache) Delete(key string) {
	indices := dc.getNodeIndices(key)
	for _, idx := range indices {
		dc.nodes[idx].Delete(key)
	}
}

func (dc *DistributedCache) NodeSize(index int) int {
	if index < 0 || index >= len(dc.nodes) {
		return 0
	}
	dc.nodes[index].mu.RLock()
	defer dc.nodes[index].mu.RUnlock()
	return len(dc.nodes[index].data)
}
