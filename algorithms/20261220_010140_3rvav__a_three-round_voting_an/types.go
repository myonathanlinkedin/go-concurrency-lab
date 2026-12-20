package main

type NodeID int

type Block struct {
	ID   int
	Data string
}

type Node struct {
	ID        NodeID
	Stake     uint64
	Byzantine bool // if true, node may vote arbitrarily
}

// Vote represents a weighted vote from a node for a specific block.
type Vote struct {
	Voter   NodeID
	BlockID int
	Stake   uint64
}

// ProtocolResult holds the outcome of a protocol execution.
type ProtocolResult struct {
	Committed bool
	Block     Block
}

// requiredStake returns the minimal stake strictly greater than 2/3 of totalStake.
func requiredStake(totalStake uint64) uint64 {
	// Compute floor(2*total/3) + 1 to get > 2/3.
	return (totalStake*2)/3 + 1
}
