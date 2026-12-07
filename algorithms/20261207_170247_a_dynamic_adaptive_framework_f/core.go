package main

const (
	MaxFaulty = 1
	Threshold = 2*MaxFaulty + 1
)

type Message struct {
	typ    string
	view   int
	seq    int
	value  string
	sender int
}

type Node struct {
	id                int
	peers             []*Node
	view              int
	seq               int
	state             string
	value             string
	receivedPrePrepare bool
	receivedPrepares   map[int]bool
	receivedCommits    map[int]bool
	commit             bool
	receiveFunc        func(msg Message)
}

func NewNode(id int) *Node {
	return &Node{
		id:                id,
		view:              0,
		seq:               0,
		state:             "init",
		receivedPrepares:  make(map[int]bool),
		receivedCommits:   make(map[int]bool),
	}
}

func (n *Node) setPeers(peers []*Node) {
	n.peers = peers
}

func (n *Node) sendMessage(msg Message) {
	for _, peer := range n.peers {
		if peer.id != n.id {
			peer.receiveMessage(msg)
		}
	}
}

func (n *Node) receiveMessage(msg Message) {
	if n.receiveFunc != nil {
		n.receiveFunc(msg)
		return
	}
	switch msg.typ {
	case "pre-prepare":
		if n.state == "init" && msg.view == n.view && msg.seq == n.seq {
			n.value = msg.value
			n.receivedPrePrepare = true
			n.state = "pre-prepare"
			prepare := Message{
				typ:    "prepare",
				view:   n.view,
				seq:    n.seq,
				value:  n.value,
				sender: n.id,
			}
			n.sendMessage(prepare)
		}
	case "prepare":
		if n.state == "pre-prepare" && msg.view == n.view && msg.seq == n.seq && msg.value == n.value {
			n.receivedPrepares[msg.sender] = true
			if len(n.receivedPrepares)+1 >= Threshold {
				commit := Message{
					typ:    "commit",
					view:   n.view,
					seq:    n.seq,
					value:  n.value,
					sender: n.id,
				}
				n.sendMessage(commit)
				n.state = "commit"
			}
		}
	case "commit":
		if n.state == "commit" && msg.view == n.view && msg.seq == n.seq && msg.value == n.value {
			n.receivedCommits[msg.sender] = true
			if len(n.receivedCommits)+1 >= Threshold {
				n.commit = true
			}
		}
	}
}

func (n *Node) isCommitted() bool {
	return n.commit
}
