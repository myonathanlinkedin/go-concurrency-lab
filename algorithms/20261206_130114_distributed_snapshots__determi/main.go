package main

import "fmt"

func main() {
	// Define a simple 3‑process cycle topology: 0→1, 1→2, 2→0.
	topology := map[int][]int{
		0: {1},
		1: {2},
		2: {0},
	}
	sys := NewSystem(topology)

	// Pre‑snapshot messages (these will be in‑transit when snapshot starts).
	// IDs will be assigned sequentially starting from 1.
	sys.SendMessage(0, 1, "msg0-1")
	sys.SendMessage(1, 2, "msg1-2")
	sys.SendMessage(2, 0, "msg2-0")

	// Initiate snapshot from process 0 with snapshot ID 42.
	const snapshotID = 42
	sys.InitiateSnapshot(0, snapshotID)

	// Continue the simulation until snapshot finishes.
	snap := RunSimulation(sys, snapshotID)

	// Expected in‑transit messages are exactly the three we enqueued before the snapshot.
	expectedChannelMsgs := map[string][]int{
		"0->1": {1},
		"1->2": {2},
		"2->0": {3},
	}
	VerifySnapshot(snap, expectedChannelMsgs)

	// Additional sanity checks: local states should reflect that each process
	// has processed zero application messages before the snapshot (they only
	// recorded their initial state).
	if snap.ProcessStates[0] != 0 {
		panic("process 0 local state mismatch")
	}
	if snap.ProcessStates[1] != 0 {
		panic("process 1 local state mismatch")
	}
	if snap.ProcessStates[2] != 0 {
		panic("process 2 local state mismatch")
	}
	// If we reach this point, all assertions passed.
	// (No output is required; successful execution implies correctness.)
	_ = fmt.Sprintf // silence unused import warning if fmt is not otherwise used
}
