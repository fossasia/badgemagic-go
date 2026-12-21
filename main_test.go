package main

import "testing"

func TestMarshalBinaryMessageLimit(t *testing.T) {
	p := NewPacket()
	for i := 0; i < maxMessages; i++ {
		p.Messages = append(p.Messages, Message{Columns: make([][11]byte, 1)})
	}
	if _, err := p.MarshalBinary(); err != nil {
		t.Fatalf("%d messages: unexpected error: %s", maxMessages, err)
	}

	p.Messages = append(p.Messages, Message{Columns: make([][11]byte, 1)})
	if _, err := p.MarshalBinary(); err == nil {
		t.Fatalf("%d messages: expected an error", maxMessages+1)
	}
}

func TestParseMode(t *testing.T) {
	if mode, err := parseMode("laser"); err != nil || mode != ModeLaser {
		t.Fatalf("laser: got %v, %v", mode, err)
	}
	if _, err := parseMode("lazer"); err == nil {
		t.Fatal("lazer: expected an error")
	}
}

func TestCheckSpeed(t *testing.T) {
	for _, speed := range []int{0, maxSpeed} {
		if err := checkSpeed(speed); err != nil {
			t.Errorf("speed %d: unexpected error: %s", speed, err)
		}
	}
	for _, speed := range []int{-1, maxSpeed + 1, 21} {
		if err := checkSpeed(speed); err == nil {
			t.Errorf("speed %d: expected an error", speed)
		}
	}
}
