package main

import (
	"fmt"
	"sync"
	"time"
)

type Message struct {
	Data     string
	IsMarker bool
	From     int
}

type Process struct {
	ID            int
	LocalState    string
	SnapshotTaken bool
	InCh          chan Message
	OutChs        []chan Message
	IncomingFrom  []int
	ChannelStates map[int][]string
	RecordingFrom map[int]bool
	mu            sync.Mutex
}

func (p *Process) Start(wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range p.InCh {
		if msg.IsMarker {
			p.handleMarker(msg)
		} else {
			p.handleMessage(msg)
		}
	}
}

func (p *Process) handleMessage(msg Message) {
	p.mu.Lock()
	defer p.mu.Unlock()

	fmt.Printf("P%d received from P%d: %s\n", p.ID, msg.From, msg.Data)
	if p.SnapshotTaken && p.RecordingFrom[msg.From] {
		p.ChannelStates[msg.From] = append(p.ChannelStates[msg.From], msg.Data)
	}
}

func (p *Process) handleMarker(msg Message) {
	p.mu.Lock()
	if !p.SnapshotTaken {
		p.takeSnapshotLocked()
		p.ChannelStates[msg.From] = []string{}
		p.RecordingFrom[msg.From] = false
		for _, fromID := range p.IncomingFrom {
			if fromID != msg.From {
				p.RecordingFrom[fromID] = true
			}
		}
		out := append([]chan Message(nil), p.OutChs...)
		p.mu.Unlock()
		p.sendMarkers(out)
		return
	}
	p.RecordingFrom[msg.From] = false
	p.mu.Unlock()
}

func (p *Process) InitiateSnapshot() {
	p.mu.Lock()
	if p.SnapshotTaken {
		p.mu.Unlock()
		return
	}
	p.takeSnapshotLocked()
	for _, fromID := range p.IncomingFrom {
		p.RecordingFrom[fromID] = true
	}
	out := append([]chan Message(nil), p.OutChs...)
	p.mu.Unlock()
	p.sendMarkers(out)
}

func (p *Process) sendMarkers(out []chan Message) {
	for _, ch := range out {
		ch <- Message{IsMarker: true, From: p.ID}
	}
}

func (p *Process) takeSnapshotLocked() {
	p.SnapshotTaken = true
	p.LocalState = fmt.Sprintf("P%d state at %d", p.ID, time.Now().UnixNano())
	p.ChannelStates = make(map[int][]string)
	p.RecordingFrom = make(map[int]bool)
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

	p1In <- Message{Data: "application message before snapshot", From: 3}
	time.Sleep(20 * time.Millisecond)
	p1.InitiateSnapshot()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		complete := true
		for _, p := range processes {
			complete = complete && p.IsSnapshotComplete()
		}
		if complete {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	close(p1In)
	close(p2In)
	close(p3In)
	wg.Wait()

	fmt.Println("\nConsistent global snapshot:")
	for _, p := range processes {
		fmt.Printf("P%d local=%q channels=%v complete=%v\n",
			p.ID, p.LocalState, p.ChannelStates, p.IsSnapshotComplete())
	}
}
