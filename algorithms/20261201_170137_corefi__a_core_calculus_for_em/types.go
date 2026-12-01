package main

import (
	"errors"
	"fmt"
)

// Message represents a payload transmitted over a channel.
// It is defined as an empty interface to allow any Go value.
type Message = interface{}

// ErrBlock is returned by actions that cannot proceed because of
// channel capacity or emptiness constraints.
var ErrBlock = errors.New("action blocked")

// Action defines the interface for process actions.
type Action interface {
	Execute(e *Engine, p *Process) error
}

// SendAction represents sending a message on a bounded channel.
type SendAction struct {
	ChanID int
	Msg    Message
}

// Execute attempts to enqueue the message onto the channel.
// If the channel is full, ErrBlock is returned.
func (s SendAction) Execute(e *Engine, p *Process) error {
	ch, ok := e.channels[s.ChanID]
	if !ok {
		return fmt.Errorf("channel %d not found", s.ChanID)
	}
	if len(ch.Buffer) >= ch.Capacity {
		return ErrBlock
	}
	ch.Buffer = append(ch.Buffer, s.Msg)
	return nil
}

// RecvAction represents receiving a message from a bounded channel.
type RecvAction struct {
	ChanID int
	Dest   *Message // pointer where the received message will be stored
}

// Execute attempts to dequeue a message from the channel.
// If the channel is empty, ErrBlock is returned.
func (r RecvAction) Execute(e *Engine, p *Process) error {
	ch, ok := e.channels[r.ChanID]
	if !ok {
		return fmt.Errorf("channel %d not found", r.ChanID)
	}
	if len(ch.Buffer) == 0 {
		return ErrBlock
	}
	msg := ch.Buffer[0]
	ch.Buffer = ch.Buffer[1:]
	if r.Dest != nil {
		*(r.Dest) = msg
	}
	return nil
}

// ComputeAction represents a pure computation step.
type ComputeAction struct {
	Fn func()
}

// Execute runs the computation function.
func (c ComputeAction) Execute(e *Engine, p *Process) error {
	if c.Fn != nil {
		c.Fn()
	}
	return nil
}

// Process models a sequential thread of actions.
type Process struct {
	ID      int
	Actions []Action
	PC      int  // program counter
	Blocked bool // true if the current action could not proceed
}

// Channel models a bounded shared‑memory FIFO queue.
type Channel struct {
	ID       int
	Capacity int
	Buffer   []Message
}
