package main

type Entry struct {
	Key     string
	Value   string
	Deleted bool
}

type Stratum struct {
	data     map[string]Entry
	capacity int
	next     *Stratum
}
