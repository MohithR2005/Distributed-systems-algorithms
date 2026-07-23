package main

import (
	"fmt"
	"sync"
	"time"
)

type Color int

const (
	White Color = iota
	Red
)

func (c Color) String() string {
	if c == White {
		return "WHITE"
	}
	return "RED"
}

type Message struct {
	Seq   int
	Data  string
	Color Color
	From  int
}

type Process struct {
	ID            int
	LocalState    string
	SnapshotTaken bool
	Color         Color
	InCh          chan Message
	OutChs        []chan Message
	IncomingFrom  []int
	ChannelStates map[int][]Message
	RecordingFrom map[int]bool
	seq           int
	mu            sync.Mutex
}

func (p *Process) Start(wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range p.InCh {
		p.handleMessage(msg)
	}
}

func (p *Process) SendMessage(data string) {
	p.mu.Lock()
	p.seq++
	msg := Message{Seq: p.seq, Data: data, Color: p.Color, From: p.ID}
	out := append([]chan Message(nil), p.OutChs...)
	p.mu.Unlock()

	for _, ch := range out {
		ch <- msg
	}
	fmt.Printf("P%d sent %q [seq=%d, %s]\n", p.ID, data, msg.Seq, msg.Color)
}

func (p *Process) handleMessage(msg Message) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Color == White && msg.Color == Red {
		p.takeSnapshotLocked()
	}
	if p.SnapshotTaken && p.RecordingFrom[msg.From] {
		if msg.Color == White {
			p.ChannelStates[msg.From] = append(p.ChannelStates[msg.From], msg)
		} else {
			p.RecordingFrom[msg.From] = false
		}
	}
	fmt.Printf("P%d received %q from P%d [%s]\n", p.ID, msg.Data, msg.From, msg.Color)
}

func (p *Process) takeSnapshotLocked() {
	if p.SnapshotTaken {
		return
	}
	p.SnapshotTaken = true
	p.Color = Red
	p.LocalState = fmt.Sprintf("P%d state after sending sequence %d", p.ID, p.seq)
	p.ChannelStates = make(map[int][]Message)
	p.RecordingFrom = make(map[int]bool)
	for _, from := range p.IncomingFrom {
		p.RecordingFrom[from] = true
	}
}

func (p *Process) InitiateSnapshot() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.takeSnapshotLocked()
}

func (p *Process) IsSnapshotComplete() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.SnapshotTaken {
		return false
	}
	for _, recording := range p.RecordingFrom {
		if recording {
			return false
		}
	}
	return true
}

func (p *Process) SnapshotSummary() (string, Color, map[int][]Message, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	channels := make(map[int][]Message, len(p.ChannelStates))
	for id, messages := range p.ChannelStates {
		channels[id] = append([]Message(nil), messages...)
	}
	complete := p.SnapshotTaken
	for _, recording := range p.RecordingFrom {
		complete = complete && !recording
	}
	return p.LocalState, p.Color, channels, complete
}

func (p *Process) WaitForColor(color Color, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		p.mu.Lock()
		current := p.Color
		p.mu.Unlock()
		if current == color {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return false
}

func main() {
	p1In := make(chan Message, 16)
	p2In := make(chan Message, 16)
	p3In := make(chan Message, 16)

	p1 := &Process{ID: 1, InCh: p1In, IncomingFrom: []int{3}}
	p2 := &Process{ID: 2, InCh: p2In, IncomingFrom: []int{1}}
	p3 := &Process{ID: 3, InCh: p3In, IncomingFrom: []int{2}}
	p1.OutChs = []chan Message{p2In}
	p2.OutChs = []chan Message{p3In}
	p3.OutChs = []chan Message{p1In}
	processes := []*Process{p1, p2, p3}

	var wg sync.WaitGroup
	wg.Add(len(processes))
	for _, p := range processes {
		go p.Start(&wg)
	}

	p1.SendMessage("white message")
	p2.SendMessage("white message")
	p3.SendMessage("white message")
	p1.InitiateSnapshot()
	p1.SendMessage("red message propagates snapshot")
	if !p2.WaitForColor(Red, time.Second) {
		panic("P2 did not receive the red message")
	}
	p2.SendMessage("red message closes P3 channel")
	if !p3.WaitForColor(Red, time.Second) {
		panic("P3 did not receive the red message")
	}
	p3.SendMessage("red message closes P1 channel")

	close(p1In)
	close(p2In)
	close(p3In)
	wg.Wait()

	fmt.Println("\nSnapshot results:")
	for _, p := range processes {
		state, color, channels, complete := p.SnapshotSummary()
		fmt.Printf("P%d local=%q color=%s channels=%v complete=%v\n",
			p.ID, state, color, channels, complete)
	}
}
