package main

import "testing"

func TestRedMessageTurnsWhiteProcessRed(t *testing.T) {
	p := &Process{ID: 2, Color: White, IncomingFrom: []int{1}}

	p.handleMessage(Message{From: 1, Color: Red, Data: "trigger"})

	if !p.SnapshotTaken || p.Color != Red {
		t.Fatalf("expected snapshot and red process, got taken=%v color=%v", p.SnapshotTaken, p.Color)
	}
	if p.RecordingFrom[1] {
		t.Fatal("the triggering red message should close its incoming channel")
	}
}

func TestWhiteMessageIsRecordedAfterSnapshot(t *testing.T) {
	p := &Process{ID: 1, Color: White, IncomingFrom: []int{3}}
	p.InitiateSnapshot()

	p.handleMessage(Message{From: 3, Color: White, Data: "in transit"})

	got := p.ChannelStates[3]
	if len(got) != 1 || got[0].Data != "in transit" {
		t.Fatalf("unexpected channel state: %v", got)
	}
	if p.IsSnapshotComplete() {
		t.Fatal("snapshot should remain open until a red message arrives")
	}
}

func TestRedMessageClosesRecordedChannel(t *testing.T) {
	p := &Process{ID: 1, Color: White, IncomingFrom: []int{3}}
	p.InitiateSnapshot()
	p.handleMessage(Message{From: 3, Color: Red, Data: "close"})

	if !p.IsSnapshotComplete() {
		t.Fatal("snapshot should be complete after the channel receives red")
	}
}
