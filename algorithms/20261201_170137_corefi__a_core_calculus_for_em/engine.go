package main

import (
	"fmt"
)

// Engine orchestrates the execution of processes and channels.
type Engine struct {
	channels  map[int]*Channel
	processes map[int]*Process
}

// NewEngine creates a fresh engine instance.
func NewEngine() *Engine {
	return &Engine{
		channels:  make(map[int]*Channel),
		processes: make(map[int]*Process),
	}
}

// AddChannel registers a new bounded channel.
func (e *Engine) AddChannel(id int, capacity int) {
	if capacity <= 0 {
		panic(fmt.Sprintf("channel capacity must be positive, got %d", capacity))
	}
	if _, exists := e.channels[id]; exists {
		panic(fmt.Sprintf("channel %d already exists", id))
	}
	e.channels[id] = &Channel{
		ID:       id,
		Capacity: capacity,
		Buffer:   make([]Message, 0, capacity),
	}
}

// AddProcess registers a new process.
func (e *Engine) AddProcess(p *Process) {
	if _, exists := e.processes[p.ID]; exists {
		panic(fmt.Sprintf("process %d already exists", p.ID))
	}
	e.processes[p.ID] = p
}

// Run executes all processes until termination or deadlock.
// It panics with "deadlock detected" if no progress can be made.
func (e *Engine) Run() {
	for {
		anyProgress := false

		for _, p := range e.processes {
			if p.PC >= len(p.Actions) {
				// Process has finished all actions.
				continue
			}
			act := p.Actions[p.PC]
			err := act.Execute(e, p)
			if err == nil {
				// Action succeeded; advance.
				p.PC++
				p.Blocked = false
				anyProgress = true
			} else if err == ErrBlock {
				// Action could not proceed; keep blocked.
				p.Blocked = true
			} else {
				panic(fmt.Sprintf("process %d execution error: %v", p.ID, err))
			}
		}

		if anyProgress {
			// At least one action made progress; continue loop.
			continue
		}

		// No progress made in this round.
		allDone := true
		for _, p := range e.processes {
			if p.PC < len(p.Actions) {
				allDone = false
				break
			}
		}
		if allDone {
			// All processes terminated successfully.
			return
		}
		// Deadlock: some processes are still active but cannot move.
		panic("deadlock detected")
	}
}
