package main

import "testing"

func TestInitiatorRecordsAllIncomingChannels(t *testing.T) {
	p := &Process{
		ID:           1,
		IncomingFrom: []int{2, 3},
		OutChs:       []chan Message{make(chan Message, 1)},
	}

	p.InitiateSnapshot()

	if !p.SnapshotTaken {
		t.Fatal("initiator did not record its local state")
	}
	if !p.RecordingFrom[2] || !p.RecordingFrom[3] {
		t.Fatalf("initiator should record all incoming channels: %v", p.RecordingFrom)
	}
}

func TestRecordsOnlyMessagesOnOpenChannel(t *testing.T) {
	p := &Process{
		ID:            2,
		SnapshotTaken: true,
		ChannelStates: map[int][]string{1: {}},
		RecordingFrom: map[int]bool{1: true},
	}

	p.handleMessage(Message{From: 1, Data: "in transit"})
	p.handleMarker(Message{From: 1, IsMarker: true})
	p.handleMessage(Message{From: 1, Data: "after marker"})

	got := p.ChannelStates[1]
	if len(got) != 1 || got[0] != "in transit" {
		t.Fatalf("unexpected recorded channel state: %v", got)
	}
	if !p.IsSnapshotComplete() {
		t.Fatal("snapshot should be complete after the marker closes the channel")
	}
}
