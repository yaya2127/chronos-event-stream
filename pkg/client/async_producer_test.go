package client

import (
	"testing"
	"time"
)

func TestAsyncProducer_BatchFlush(t *testing.T) {
	p := NewAsyncProducer(ProducerConfig{
		BatchSize: 10,
		LingerMs:  50 * time.Millisecond,
	})
	defer p.Close()

	for i := 0; i < 9; i++ {
		p.Send([]byte("msg"))
	}

	// 9 msgs shouldn't flush immediately before linger
	if len(p.buffer) != 9 {
		t.Fatalf("expected 9 buffered msgs")
	}

	p.Send([]byte("msg-10"))
	time.Sleep(10 * time.Millisecond)

	batch := p.Flush()
	if len(batch) > 10 {
		t.Fatalf("batch exceeded size: %d", len(batch))
	}
}
