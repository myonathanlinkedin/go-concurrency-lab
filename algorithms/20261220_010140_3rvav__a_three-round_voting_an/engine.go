package main

import "fmt"

// propose is a trivial step in this in‑memory simulation: the proposer selects a block.
// In a real system the proposer would be elected; here we just pass the block in.
func propose(_ Node, blk Block) Block {
	return blk
}

// vote simulates a node casting a vote for a block.
// Honest nodes always vote for the proposed block.
// Byzantine nodes may vote for any block; the caller decides the target.
func vote(node Node, target Block) Vote {
	return Vote{
		Voter:   node.ID,
		BlockID: target.ID,
		Stake:   node.Stake,
	}
}

// tally aggregates votes by block ID and returns the stake totals per block.
func tally(votes []Vote) map[int]uint64 {
	stakeByBlock := make(map[int]uint64)
	for _, v := range votes {
		stakeByBlock[v.BlockID] += v.Stake
	}
	return stakeByBlock
}

// commit decides whether any block has gathered enough stake to be committed.
// It returns the committed block and a boolean flag.
func commit(stakeByBlock map[int]uint64, blocks map[int]Block, totalStake uint64) (bool, Block) {
	threshold := requiredStake(totalStake)
	for blkID, stake := range stakeByBlock {
		if stake >= threshold {
			if blk, ok := blocks[blkID]; ok {
				return true, blk
			}
			// Should never happen; defensive programming.
			panic(fmt.Sprintf("block ID %d not found in block map", blkID))
		}
	}
	return false, Block{}
}

// RunProtocol executes the three‑round 3RVAV protocol on the supplied nodes.
// The proposer is the first node in the slice (if any). The function returns
// whether a block was committed and, if so, which block.
func RunProtocol(nodes []Node, proposal Block) ProtocolResult {
	if len(nodes) == 0 {
		return ProtocolResult{Committed: false}
	}
	// Round 1: proposal (already given).
	proposedBlock := propose(nodes[0], proposal)

	// Prepare a map of block ID to Block for later lookup.
	blockMap := map[int]Block{
		proposedBlock.ID: proposedBlock,
	}
	// In this simulation Byzantine nodes may vote for a conflicting block.
	// We'll create a second conflicting block for testing purposes.
	conflictBlock := Block{ID: proposedBlock.ID + 1, Data: "conflict"}

	// Round 2: voting.
	var votes []Vote
	var totalStake uint64
	for _, n := range nodes {
		totalStake += n.Stake
		if n.Byzantine {
			// Byzantine nodes vote for the conflict block.
			votes = append(votes, vote(n, conflictBlock))
			// Ensure the conflict block is known for commit lookup.
			blockMap[conflictBlock.ID] = conflictBlock
		} else {
			// Honest nodes vote for the proposed block.
			votes = append(votes, vote(n, proposedBlock))
		}
	}
	// Round 3: tally and commit.
	stakeByBlock := tally(votes)
	committed, blk := commit(stakeByBlock, blockMap, totalStake)
	return ProtocolResult{Committed: committed, Block: blk}
}
