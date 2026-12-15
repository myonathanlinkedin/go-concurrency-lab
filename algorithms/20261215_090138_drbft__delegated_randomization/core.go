package main

import (
	"fmt"
	"math/rand"
)

type NodeID int

type Block struct {
	Data string
	Hash uint64
}

type Message struct {
	From  NodeID
	Phase string // "preprepare", "prepare", "commit"
	Block Block
}

type Consensus struct {
	N                int
	F                int
	nodes            []NodeID
	leader           NodeID
	rand             *rand.Rand
	preprepareVotes  map[uint64]int
	prepareVotes     map[uint64]int
	commitVotes      map[uint64]int
	decided          bool
	decidedBlock     Block
	faulty           map[NodeID]bool
}

// NewConsensus creates a consensus instance with N nodes, tolerating F Byzantine faults.
// seed is used for deterministic leader selection. faulty lists node IDs that behave maliciously.
func NewConsensus(N, F int, seed int64, faulty []NodeID) *Consensus {
	nodes := make([]NodeID, N)
	for i := 0; i < N; i++ {
		nodes[i] = NodeID(i)
	}
	faultMap := make(map[NodeID]bool)
	for _, id := range faulty {
		faultMap[id] = true
	}
	return &Consensus{
		N:               N,
		F:               F,
		nodes:           nodes,
		rand:            rand.New(rand.NewSource(seed)),
		preprepareVotes: make(map[uint64]int),
		prepareVotes:    make(map[uint64]int),
		commitVotes:     make(map[uint64]int),
		faulty:          faultMap,
	}
}

// selectLeader deterministically picks a leader for a given round.
func (c *Consensus) selectLeader(round int) NodeID {
	_ = round // round currently unused but kept for extensibility
	return NodeID(c.rand.Intn(c.N))
}

// Run executes a single consensus instance on the provided block.
// Returns the decided block or an error if consensus fails.
func (c *Consensus) Run(block Block) (Block, error) {
	c.leader = c.selectLeader(0)
	c.propose(block)
	if c.decided {
		return c.decidedBlock, nil
	}
	return Block{}, fmt.Errorf("consensus did not reach a decision")
}

// propose initiates the pre-prepare phase from the leader.
func (c *Consensus) propose(block Block) {
	for _, nid := range c.nodes {
		c.handleMessage(Message{From: c.leader, Phase: "preprepare", Block: block})
		_ = nid // silence unused variable warning (loop variable used only for iteration)
	}
}

// handleMessage processes a message according to its phase.
func (c *Consensus) handleMessage(msg Message) {
	// Faulty nodes may corrupt the block during pre-prepare.
	if c.faulty[msg.From] && msg.Phase == "preprepare" {
		msg.Block.Hash ^= uint64(0xFFFFFFFFFFFFFFFF)
	}
	switch msg.Phase {
	case "preprepare":
		h := msg.Block.Hash
		c.preprepareVotes[h]++
		// Once all nodes have seen the leader's pre-prepare, broadcast prepare.
		if c.preprepareVotes[h] == c.N && msg.From == c.leader {
			for _, nid := range c.nodes {
				c.handleMessage(Message{From: nid, Phase: "prepare", Block: msg.Block})
				_ = nid
			}
		}
	case "prepare":
		h := msg.Block.Hash
		c.prepareVotes[h]++
		if c.prepareVotes[h] >= 2*c.F+1 {
			// Broadcast commit once enough prepares are collected.
			for _, nid := range c.nodes {
				c.handleMessage(Message{From: nid, Phase: "commit", Block: msg.Block})
				_ = nid
			}
		}
	case "commit":
		h := msg.Block.Hash
		c.commitVotes[h]++
		if !c.decided && c.commitVotes[h] >= 2*c.F+1 {
			c.decided = true
			c.decidedBlock = msg.Block
		}
	}
}

// hashBlock computes a 64‑bit FNV‑1a hash of the block's data.
func hashBlock(s string) uint64 {
	const (
		offset64 = uint64(14695981039346656037)
		prime64  = uint64(1099511628211)
	)
	var h uint64 = offset64
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}
