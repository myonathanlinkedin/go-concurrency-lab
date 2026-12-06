package main

import "fmt"

// Message represents a normal application-level message.
type Message struct {
	ID      int
	From    int
	To      int
	Payload string
}

// markerPayload is a sentinel payload identifying a marker message.
const markerPayload string = "__MARKER__"

// Channel simulates a unidirectional communication link between two processes.
type Channel struct {
	From  int
	To    int
	Queue []interface{} // holds *Message or *Marker
}

// Marker represents a snapshot marker message.
type Marker struct {
	SnapshotID int
}

// Process models a node in the distributed system.
type Process struct {
	ID int

	// Application state (for demonstration we use a simple counter).
	State int

	// Outgoing neighbor IDs.
	Out []int

	// Inbound and outbound channel references (populated by System).
	InChannels  map[int]*Channel // key: source process ID
	OutChannels map[int]*Channel // key: destination process ID

	// Snapshot bookkeeping (single snapshot at a time).
	recorded        bool
	localState      int
	channelState    map[int][]*Message // key: source process ID
	markersReceived map[int]bool       // key: source process ID
}

// Snapshot aggregates the global state captured by the algorithm.
type Snapshot struct {
	ProcessStates map[int]int               // process ID -> local state
	ChannelStates map[string][]*Message // "from->to" -> messages in transit
}

// System ties together processes and channels and drives the simulation.
type System struct {
	Processes map[int]*Process
	Channels  map[string]*Channel // key: "from->to"
	nextMsgID int
}

// NewSystem constructs a System given a topology map where each key is a process ID
// and the value is a slice of neighbor IDs to which the process can send messages.
func NewSystem(topology map[int][]int) *System {
	s := &System{
		Processes: make(map[int]*Process),
		Channels:  make(map[string]*Channel),
		nextMsgID: 1,
	}
	// Create processes.
	for pid, outs := range topology {
		p := &Process{
			ID:            pid,
			State:         0,
			Out:           outs,
			InChannels:    make(map[int]*Channel),
			OutChannels:   make(map[int]*Channel),
			markersReceived: make(map[int]bool),
		}
		s.Processes[pid] = p
	}
	// Create channels.
	for from, outs := range topology {
		for _, to := range outs {
			key := fmt.Sprintf("%d->%d", from, to)
			ch := &Channel{
				From:  from,
				To:    to,
				Queue: []interface{}{},
			}
			s.Channels[key] = ch
			s.Processes[from].OutChannels[to] = ch
			s.Processes[to].InChannels[from] = ch
		}
	}
	return s
}

// SendMessage enqueues a normal message from 'from' to 'to'.
func (s *System) SendMessage(from, to int, payload string) {
	msg := &Message{
		ID:      s.nextMsgID,
		From:    from,
		To:      to,
		Payload: payload,
	}
	s.nextMsgID++
	key := fmt.Sprintf("%d->%d", from, to)
	ch := s.Channels[key]
	ch.Queue = append(ch.Queue, msg)
}

// sendMarker enqueues a marker on the channel from 'from' to 'to'.
func (s *System) sendMarker(from, to, snapshotID int) {
	m := &Marker{SnapshotID: snapshotID}
	key := fmt.Sprintf("%d->%d", from, to)
	ch := s.Channels[key]
	ch.Queue = append(ch.Queue, m)
}

// deliverOneMessage scans channels and delivers the first pending item of any channel.
// Returns true if a message was delivered, false if all queues are empty.
func (s *System) deliverOneMessage() bool {
	for _, ch := range s.Channels {
		if len(ch.Queue) == 0 {
			continue
		}
		item := ch.Queue[0]
		ch.Queue = ch.Queue[1:]

		switch v := item.(type) {
		case *Message:
			destProc := s.Processes[ch.To]
			destProc.handleApplicationMessage(v)
		case *Marker:
			destProc := s.Processes[ch.To]
			destProc.handleMarker(ch.From, v.SnapshotID, s)
		default:
			// Should never happen.
			panic("unknown queue item type")
		}
		return true
	}
	return false
}

// handleApplicationMessage processes a normal message at the process.
func (p *Process) handleApplicationMessage(msg *Message) {
	// For demonstration, each received message increments the process state.
	p.State++
}

// handleMarker processes a marker message arriving on channel 'from'.
func (p *Process) handleMarker(from int, snapshotID int, sys *System) {
	if !p.recorded {
		// First marker receipt: record local state and inbound channel states.
		p.recorded = true
		p.localState = p.State
		p.channelState = make(map[int][]*Message)
		// Capture current queues of all inbound channels as in‑transit messages.
		for src, ch := range p.InChannels {
			var pending []*Message
			for _, itm := range ch.Queue {
				if m, ok := itm.(*Message); ok {
					pending = append(pending, m)
				}
			}
			p.channelState[src] = pending
		}
		// Send markers on all outgoing channels.
		for dst := range p.OutChannels {
			sys.sendMarker(p.ID, dst, snapshotID)
		}
	}
	// Record that marker from this source has been received.
	p.markersReceived[from] = true
}

// snapshotComplete checks whether every process has received markers on all inbound channels.
func (s *System) snapshotComplete() bool {
	for _, p := range s.Processes {
		if !p.recorded {
			return false
		}
		// All inbound channels must have received a marker.
		for src := range p.InChannels {
			if !p.markersReceived[src] {
				return false
			}
		}
	}
	return true
}

// CollectSnapshot assembles the global snapshot after completion.
func (s *System) CollectSnapshot() *Snapshot {
	snap := &Snapshot{
		ProcessStates: make(map[int]int),
		ChannelStates: make(map[string][]*Message),
	}
	for pid, p := range s.Processes {
		snap.ProcessStates[pid] = p.localState
		for src, msgs := range p.channelState {
			key := fmt.Sprintf("%d->%d", src, pid)
			snap.ChannelStates[key] = msgs
		}
	}
	return snap
}

// InitiateSnapshot starts the Chandy‑Lamport snapshot from the given initiator.
func (s *System) InitiateSnapshot(initiatorID int, snapshotID int) {
	initiator := s.Processes[initiatorID]
	// Record initiator's local state.
	initiator.recorded = true
	initiator.localState = initiator.State
	initiator.channelState = make(map[int][]*Message)
	// Capture inbound channel queues (may be empty).
	for src, ch := range initiator.InChannels {
		var pending []*Message
		for _, itm := range ch.Queue {
			if m, ok := itm.(*Message); ok {
				pending = append(pending, m)
			}
		}
		initiator.channelState[src] = pending
	}
	// Send markers on all outgoing channels.
	for dst := range initiator.OutChannels {
		s.sendMarker(initiatorID, dst, snapshotID)
	}
	// Mark that initiator has logically received a marker from itself on all inbound channels.
	for src := range initiator.InChannels {
		initiator.markersReceived[src] = true
	}
}
