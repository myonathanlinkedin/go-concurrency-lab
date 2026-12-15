package main

import (
	"fmt"
)

func main() {
	// Test 1: All honest nodes should reach consensus on the proposed block.
	cons1 := NewConsensus(4, 1, 42, nil)
	block1 := Block{Data: "tx1"}
	block1.Hash = hashBlock(block1.Data)
	decided1, err1 := cons1.Run(block1)
	if err1 != nil {
		panic(fmt.Sprintf("test1 failed: %v", err1))
	}
	if decided1.Hash != block1.Hash {
		panic("test1 failed: decided block does not match proposal")
	}

	// Test 2: One Byzantine node corrupts its pre‑prepare message.
	faulty := []NodeID{2}
	cons2 := NewConsensus(4, 1, 99, faulty)
	block2 := Block{Data: "tx2"}
	block2.Hash = hashBlock(block2.Data)
	decided2, err2 := cons2.Run(block2)
	if err2 != nil {
		panic(fmt.Sprintf("test2 failed: %v", err2))
	}
	if decided2.Hash != block2.Hash {
		panic("test2 failed: decided block does not match honest proposal")
	}

	fmt.Println("All tests passed")
}
