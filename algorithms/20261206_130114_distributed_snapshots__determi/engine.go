package main

import "fmt"

// RunSimulation drives the system until the snapshot is complete.
// It returns the captured Snapshot.
func RunSimulation(sys *System, snapshotID int) *Snapshot {
	// Continue delivering messages until snapshot is complete and no pending messages.
	for {
		delivered := sys.deliverOneMessage()
		if sys.snapshotComplete() && !delivered {
			break
		}
	}
	return sys.CollectSnapshot()
}

// VerifySnapshot checks that the snapshot matches the expected in‑transit messages.
func VerifySnapshot(snap *Snapshot, expected map[string][]int) {
	// expected maps channel key to slice of expected message IDs.
	for chKey, expIDs := range expected {
		msgs, ok := snap.ChannelStates[chKey]
		if !ok {
			panic(fmt.Sprintf("channel %s missing in snapshot", chKey))
		}
		if len(msgs) != len(expIDs) {
			panic(fmt.Sprintf("channel %s: expected %d messages, got %d", chKey, len(expIDs), len(msgs)))
		}
		for i, msg := range msgs {
			if msg.ID != expIDs[i] {
				panic(fmt.Sprintf("channel %s: message %d expected ID %d, got %d", chKey, i, expIDs[i], msg.ID))
			}
		}
	}
}
