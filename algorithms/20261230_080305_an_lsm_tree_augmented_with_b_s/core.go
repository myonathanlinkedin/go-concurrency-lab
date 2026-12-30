package main

import (
	"sort"
)

// KV represents a key/value pair.
type KV struct {
	Key   string
	Value string
}

// ---------- MemTable ----------
type MemTable map[string]string

// ---------- SSTable ----------
type SSTable struct {
	data []KV // sorted by Key
}

// NewSSTable creates a sorted SSTable from unsorted KV slice.
func NewSSTable(kvs []KV) *SSTable {
	sort.Slice(kvs, func(i, j int) bool { return kvs[i].Key < kvs[j].Key })
	return &SSTable{data: kvs}
}

// Get performs binary search on the SSTable.
func (s *SSTable) Get(key string) (string, bool) {
	i := sort.Search(len(s.data), func(i int) bool { return s.data[i].Key >= key })
	if i < len(s.data) && s.data[i].Key == key {
		return s.data[i].Value, true
	}
	return "", false
}

// Range returns all KV pairs with start <= key < end.
func (s *SSTable) Range(start, end string) []KV {
	var res []KV
	i := sort.Search(len(s.data), func(i int) bool { return s.data[i].Key >= start })
	for ; i < len(s.data); i++ {
		if s.data[i].Key >= end {
			break
		}
		res = append(res, s.data[i])
	}
	return res
}

// ---------- B+ Tree ----------
type bptNode struct {
	leaf     bool
	keys     []string
	children []*bptNode // internal nodes
	values   []string   // leaf nodes
	next     *bptNode   // leaf linked list
}

type BPlusTree struct {
	root  *bptNode
	order int // max keys per node
}

// NewBPlusTree creates an empty B+ tree with given order (>=3).
func NewBPlusTree(order int) *BPlusTree {
	if order < 3 {
		order = 3
	}
	return &BPlusTree{
		root:  &bptNode{leaf: true},
		order: order,
	}
}

// Search returns value for key if present.
func (t *BPlusTree) Search(key string) (string, bool) {
	n := t.root
	for !n.leaf {
		i := sort.Search(len(n.keys), func(i int) bool { return key < n.keys[i] })
		if i < len(n.children) {
			n = n.children[i]
		} else {
			n = n.children[len(n.children)-1]
		}
	}
	i := sort.Search(len(n.keys), func(i int) bool { return n.keys[i] >= key })
	if i < len(n.keys) && n.keys[i] == key {
		return n.values[i], true
	}
	return "", false
}

// Insert adds or updates a key/value pair.
func (t *BPlusTree) Insert(key, value string) {
	leaf := t.findLeaf(key)
	i := sort.Search(len(leaf.keys), func(i int) bool { return leaf.keys[i] >= key })
	if i < len(leaf.keys) && leaf.keys[i] == key {
		leaf.values[i] = value
		return
	}
	leaf.keys = append(leaf.keys, "")
	leaf.values = append(leaf.values, "")
	copy(leaf.keys[i+1:], leaf.keys[i:])
	copy(leaf.values[i+1:], leaf.values[i:])
	leaf.keys[i] = key
	leaf.values[i] = value
	if len(leaf.keys) > t.order-1 {
		t.splitLeaf(leaf)
	}
}

// Range returns all KV pairs with start <= key < end.
func (t *BPlusTree) Range(start, end string) []KV {
	leaf := t.findLeaf(start)
	var res []KV
	for leaf != nil {
		for i, k := range leaf.keys {
			if k >= end {
				return res
			}
			if k >= start {
				res = append(res, KV{k, leaf.values[i]})
			}
		}
		leaf = leaf.next
	}
	return res
}

// findLeaf locates the leaf node that may contain the key.
func (t *BPlusTree) findLeaf(key string) *bptNode {
	n := t.root
	for !n.leaf {
		i := sort.Search(len(n.keys), func(i int) bool { return key < n.keys[i] })
		if i < len(n.children) {
			n = n.children[i]
		} else {
			n = n.children[len(n.children)-1]
		}
	}
	return n
}

// splitLeaf splits an overfull leaf node.
func (t *BPlusTree) splitLeaf(leaf *bptNode) {
	mid := len(leaf.keys) / 2
	newLeaf := &bptNode{
		leaf: true,
		keys: append([]string(nil), leaf.keys[mid:]...),
		values: append([]string(nil), leaf.values[mid:]...),
		next: leaf.next,
	}
	leaf.keys = leaf.keys[:mid]
	leaf.values = leaf.values[:mid]
	leaf.next = newLeaf

	if leaf == t.root {
		newRoot := &bptNode{
			leaf: false,
			keys: []string{newLeaf.keys[0]},
			children: []*bptNode{leaf, newLeaf},
		}
		t.root = newRoot
		return
	}
	t.insertIntoParent(leaf, newLeaf.keys[0], newLeaf)
}

// splitInternal splits an overfull internal node.
func (t *BPlusTree) splitInternal(node *bptNode) {
	mid := len(node.keys) / 2
	promote := node.keys[mid]

	newNode := &bptNode{
		leaf: false,
		keys: append([]string(nil), node.keys[mid+1:]...),
		children: append([]*bptNode(nil), node.children[mid+1:]...),
	}
	node.keys = node.keys[:mid]
	node.children = node.children[:mid+1]

	if node == t.root {
		newRoot := &bptNode{
			leaf: false,
			keys: []string{promote},
			children: []*bptNode{node, newNode},
		}
		t.root = newRoot
		return
	}
	t.insertIntoParent(node, promote, newNode)
}

// insertIntoParent inserts a key and right child into parent of left.
func (t *BPlusTree) insertIntoParent(left *bptNode, key string, right *bptNode) {
	parent, _ := t.findParent(t.root, left)
	i := sort.Search(len(parent.keys), func(i int) bool { return key < parent.keys[i] })
	parent.keys = append(parent.keys, "")
	copy(parent.keys[i+1:], parent.keys[i:])
	parent.keys[i] = key

	parent.children = append(parent.children, nil)
	copy(parent.children[i+2:], parent.children[i+1:])
	parent.children[i+1] = right

	if len(parent.keys) > t.order-1 {
		t.splitInternal(parent)
	}
}

// findParent returns the parent of child node, searching from current.
func (t *BPlusTree) findParent(current, child *bptNode) (*bptNode, bool) {
	if current.leaf {
		return nil, false
	}
	for _, c := range current.children {
		if c == child {
			return current, true
		}
		if !c.leaf {
			if p, ok := t.findParent(c, child); ok {
				return p, true
			}
		}
	}
	return nil, false
}

// ---------- LSM Tree ----------
type LSMTree struct {
	mem          MemTable
	sstables     []*SSTable // newest first
	bpt          *BPlusTree
	memThreshold int // flush when size >= threshold
}

// NewLSMTree creates an LSM tree with given memtable flush threshold and B+ tree order.
func NewLSMTree(threshold int, order int) *LSMTree {
	if threshold <= 0 {
		threshold = 4
	}
	return &LSMTree{
		mem:          make(MemTable),
		sstables:     []*SSTable{},
		bpt:          NewBPlusTree(order),
		memThreshold: threshold,
	}
}

// Put inserts or updates a key/value pair.
func (l *LSMTree) Put(key, value string) {
	l.mem[key] = value
	if len(l.mem) >= l.memThreshold {
		l.Flush()
	}
}

// Get retrieves the value for a key, searching memtable, B+ tree, then SSTables.
func (l *LSMTree) Get(key string) (string, bool) {
	if v, ok := l.mem[key]; ok {
		return v, true
	}
	if v, ok := l.bpt.Search(key); ok {
		return v, true
	}
	for _, s := range l.sstables {
		if v, ok := s.Get(key); ok {
			return v, true
		}
	}
	return "", false
}

// Flush moves the memtable to a new SSTable and inserts its entries into the B+ tree.
func (l *LSMTree) Flush() {
	if len(l.mem) == 0 {
		return
	}
	kvs := make([]KV, 0, len(l.mem))
	for k, v := range l.mem {
		kvs = append(kvs, KV{k, v})
	}
	sst := NewSSTable(kvs)
	// prepend to keep newest first
	l.sstables = append([]*SSTable{sst}, l.sstables...)
	for _, kv := range kvs {
		l.bpt.Insert(kv.Key, kv.Value)
	}
	l.mem = make(MemTable)
}

// Range returns merged, sorted KV pairs for start <= key < end.
func (l *LSMTree) Range(start, end string) []KV {
	// Collect from memtable
	var memKVs []KV
	for k, v := range l.mem {
		if k >= start && k < end {
			memKVs = append(memKVs, KV{k, v})
		}
	}
	// Collect from B+ tree
	bptKVs := l.bpt.Range(start, end)

	// Collect from SSTables (oldest to newest to respect overwrites)
	var sstKVs []KV
	for i := len(l.sstables) - 1; i >= 0; i-- {
		sstKVs = append(sstKVs, l.sstables[i].Range(start, end)...)
	}

	// Merge with precedence: SSTables < B+ tree < MemTable
	latest := make(map[string]string)
	for _, kv := range sstKVs {
		if _, ok := latest[kv.Key]; !ok {
			latest[kv.Key] = kv.Value
		}
	}
	for _, kv := range bptKVs {
		latest[kv.Key] = kv.Value
	}
	for _, kv := range memKVs {
		latest[kv.Key] = kv.Value
	}
	// Sort keys
	keys := make([]string, 0, len(latest))
	for k := range latest {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	res := make([]KV, 0, len(keys))
	for _, k := range keys {
		res = append(res, KV{k, latest[k]})
	}
	return res
}
