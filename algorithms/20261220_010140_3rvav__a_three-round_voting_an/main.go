package main

import "fmt"

func main() {
	// Helper to create nodes.
	newNode := func(id NodeID, stake uint64, byzantine bool) Node {
		return Node{ID: id, Stake: stake, Byzantine: byzantine}
	}

	// Scenario 1: All honest nodes, total stake 99, threshold >66 => commit succeeds.
	nodes1 := []Node{
		newNode(1, 30, false),
		newNode(2, 30, false),
		newNode(3, 39, false),
	}
	proposal1 := Block{ID: 100, Data: "block-A"}
	res1 := RunProtocol(nodes1, proposal1)
	if !res1.Committed {
		panic("Scenario 1 failed: expected commit")
	}
	if res1.Block.ID != proposal1.ID {
		panic("Scenario 1 failed: committed wrong block")
	}

	// Scenario 2: Honest stake insufficient (60), Byzantine 40, threshold >66 => no commit.
	nodes2 := []Node{
		newNode(1, 30, false),
		newNode(2, 30, false),
		newNode(3, 40, true), // Byzantine
	}
	proposal2 := Block{ID: 200, Data: "block-B"}
	res2 := RunProtocol(nodes2, proposal2)
	if res2.Committed {
		panic("Scenario 2 failed: expected no commit")
	}

	// Scenario 3: Byzantine nodes vote for a different block, but honest stake > threshold.
	nodes3 := []Node{
		newNode(1, 35, false),
		newNode(2, 35, false),
		newNode(3, 30, true), // Byzantine
	}
	proposal3 := Block{ID: 300, Data: "block-C"}
	res3 := RunProtocol(nodes3, proposal3)
	if !res3.Committed {
		panic("Scenario 3 failed: expected commit")
	}
	if res3.Block.ID != proposal3.ID {
		panic("Scenario 3 failed: committed wrong block")
	}

	// Scenario 4: Edge case where honest stake exactly equals required threshold.
	// Total stake = 99, required = (99*2)/3 +1 = 67.
	// Honest stake = 67, Byzantine = 32.
	nodes4 := []Node{
		newNode(1, 20, false),
		newNode(2, 20, false),
		newNode(3, 27, false), // total honest = 67
		newNode(4, 32, true),  // Byzantine
	}
	proposal4 := Block{ID: 400, Data: "block-D"}
	res4 := RunProtocol(nodes4, proposal4)
	if !res4.Committed {
		panic("Scenario 4 failed: expected commit at exact threshold")
	}
	if res4.Block.ID != proposal4.ID {
		panic("Scenario 4 failed: committed wrong block")
	}

	// All scenarios passed.
	fmt.Println("All 3RVAV protocol tests passed.")
}
