package server

import (
	"context"
	"testing"
)

func TestDuplexTunnel(t *testing.T) {
	tunnel := NewDuplexTunnel()
	payload := []byte("event-bidirectional-message")

	ok := tunnel.Produce(payload)
	if !ok {
		t.Fatal("expected message to be accepted into buffer")
	}

	go func() {
		tunnel.outCh <- payload
	}()

	received, ok := tunnel.Consume(context.Background())
	if !ok || string(received) != string(payload) {
		t.Fatalf("consumed message mismatch: %s != %s", string(received), string(payload))
	}
}
