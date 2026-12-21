package main

import "testing"

// packetWith returns a packet holding the given number of messages
func packetWith(messages int) *Packet {
	p := NewPacket()
	for i := 0; i < messages; i++ {
		p.Messages = append(p.Messages, Message{Columns: make([][11]byte, 1)})
	}
	return p
}

// The limits are written out, so that changing a constant makes a test fail
func TestMarshalBinaryMessageLimit(t *testing.T) {
	if _, err := packetWith(8).MarshalBinary(); err != nil {
		t.Fatalf("8 messages: unexpected error: %s", err)
	}
	if _, err := packetWith(9).MarshalBinary(); err == nil {
		t.Fatal("9 messages: expected an error")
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
	for _, speed := range []int{0, 7} {
		if err := checkSpeed(speed); err != nil {
			t.Errorf("speed %d: unexpected error: %s", speed, err)
		}
	}
	for _, speed := range []int{-1, 8, 21} {
		if err := checkSpeed(speed); err == nil {
			t.Errorf("speed %d: expected an error", speed)
		}
	}
}

func TestCheckSettings(t *testing.T) {
	if err := checkSettings("left", 5); err != nil {
		t.Fatalf("valid settings: unexpected error: %s", err)
	}
	if err := checkSettings("lazer", 5); err == nil {
		t.Fatal("bad mode: expected an error")
	}
	if err := checkSettings("left", 8); err == nil {
		t.Fatal("bad speed: expected an error")
	}
}
