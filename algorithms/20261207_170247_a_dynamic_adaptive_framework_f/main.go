package main

import (
	"fmt"
)

func main() {
	// Create 4 nodes
	nodes := make([]*Node, 4)
	for i := 0; i < 4; i++ {
		nodes[i] = NewNode(i)
	}
	// Set peers
	for _, n := range nodes {
		n.setPeers(nodes)
	}

	// Normal case: all nodes commit
	primary := nodes[0]
	value := "X"
	prePrepare := Message{
		typ:    "pre-prepare",
		view:   primary.view,
		seq:    primary.seq,
		value:  value,
		sender: primary.id,
	}
	primary.sendMessage(prePrepare)

	for _, n := range nodes {
		if !n.isCommitted() {
			panic(fmt.Sprintf("node %d failed to commit in normal case", n.id))
		}
	}

	// Reset nodes
	for _, n := range nodes {
		n.state = "init"
		n.value = ""
		n.receivedPrePrepare = false
		n.receivedPrepares = make(map[int]bool)
		n.receivedCommits = make(map[int]bool)
		n.commit = false
	}

	// Faulty node that does not send prepare
	faulty := nodes[3]
	originalReceive := faulty.receiveFunc
	faulty.receiveFunc = func(msg Message) {
		// ignore all messages
	}

	primary.sendMessage(prePrepare)

	for _, n := range nodes {
		if n.id == faulty.id {
			continue
		}
		if !n.isCommitted() {
			panic(fmt.Sprintf("node %d failed to commit with faulty node", n.id))
		}
	}

	// Restore faulty node
	faulty.receiveFunc = originalReceive

	// Reset nodes
	for _, n := range nodes {
		n.state = "init"
		n.value = ""
		n.receivedPrePrepare = false
		n.receivedPrepares = make(map[int]bool)
		n.receivedCommits = make(map[int]bool)
		n.commit = false
	}

	// Faulty node that ignores pre-prepare
	faulty = nodes[2]
	originalReceive = faulty.receiveFunc
	faulty.receiveFunc = func(msg Message) {
		if msg.typ == "pre-prepare" {
			return
		}
		originalReceive(msg)
	}

	primary.sendMessage(prePrepare)

	for _, n := range nodes {
		if n.id == faulty.id {
			if n.isCommitted() {
				panic(fmt.Sprintf("faulty node %d incorrectly committed", n.id))
			}
		} else {
			if !n.isCommitted() {
				panic(fmt.Sprintf("node %d failed to commit with faulty node sending wrong value", n.id))
			}
		}
	}

	fmt.Println("All tests passed")
}
