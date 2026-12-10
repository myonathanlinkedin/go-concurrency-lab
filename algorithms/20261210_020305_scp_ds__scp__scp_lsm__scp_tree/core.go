package main

import (
	"sort"
)

type KV struct {
	key     string
	value   string
	deleted bool
}

type SSTable struct {
	data []KV
}

type LSMTree struct {
	memtable   map[string]KV
	memSize    int
	maxMemSize int
	tables     []SSTable
}

func NewLSMTree(maxMemSize int) *LSMTree {
	return &LSMTree{
		memtable:   make(map[string]KV),
		maxMemSize: maxMemSize,
	}
}

func (t *LSMTree) Put(key, value string) {
	t.memtable[key] = KV{key: key, value: value, deleted: false}
	t.memSize++
	if t.memSize >= t.maxMemSize {
		t.flush()
	}
}

func (t *LSMTree) Delete(key string) {
	t.memtable[key] = KV{key: key, value: "", deleted: true}
	t.memSize++
	if t.memSize >= t.maxMemSize {
		t.flush()
	}
}

func (t *LSMTree) Get(key string) (string, bool) {
	if kv, ok := t.memtable[key]; ok {
		if kv.deleted {
			return "", false
		}
		return kv.value, true
	}
	for i := len(t.tables) - 1; i >= 0; i-- {
		tbl := t.tables[i]
		idx := sort.Search(len(tbl.data), func(i int) bool {
			return tbl.data[i].key >= key
		})
		if idx < len(tbl.data) && tbl.data[idx].key == key {
			if tbl.data[idx].deleted {
				return "", false
			}
			return tbl.data[idx].value, true
		}
	}
	return "", false
}

func (t *LSMTree) flush() {
	if len(t.memtable) == 0 {
		return
	}
	kvs := make([]KV, 0, len(t.memtable))
	for _, kv := range t.memtable {
		kvs = append(kvs, kv)
	}
	sort.Slice(kvs, func(i, j int) bool {
		return kvs[i].key < kvs[j].key
	})
	t.tables = append(t.tables, SSTable{data: kvs})
	t.memtable = make(map[string]KV)
	t.memSize = 0
}

func (t *LSMTree) FlushAll() {
	t.flush()
}
